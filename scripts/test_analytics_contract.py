#!/usr/bin/env python3
"""V1-28 contract checks only. No collector, app, database or network is started."""
import copy
import json
from pathlib import Path
import unittest
from datetime import datetime, timedelta, timezone
from zoneinfo import ZoneInfo

try:
    from jsonschema import Draft202012Validator, FormatChecker, ValidationError
    from referencing import Registry, Resource
except ImportError as exc:
    raise SystemExit('Install test-only dependencies: python3 -m pip install -r docs/v1.0/analytics/requirements.txt') from exc

ROOT = Path(__file__).resolve().parents[1]
CONTRACT = ROOT / 'docs/v1.0/analytics'
SCHEMAS = {p.name: json.loads(p.read_text()) for p in CONTRACT.glob('*.schema.json')}
REGISTRY = Registry().with_resources((s['$id'], Resource.from_contents(s)) for s in SCHEMAS.values())
FORMATS = FormatChecker()


@FORMATS.checks('date-time', raises=(ValueError, TypeError))
def valid_utc(value):
    return isinstance(value, str) and value.endswith('Z') and datetime.fromisoformat(value).utcoffset() == timedelta(0)


def validator(name):
    return Draft202012Validator(SCHEMAS[name], registry=REGISTRY, format_checker=FORMATS)


def utc(value):
    return datetime.fromisoformat(value).astimezone(timezone.utc)


# Fixed synthetic examples, not user/session data or operational identifiers.
UUID = 'c3e5ac85-69bb-4ca0-ae39-5b8c964abf2a'
NOW = utc('2026-10-17T12:00:00Z')
BROWSER = dict(schema_version=1, event_id=UUID, navigation_id=UUID,
               occurred_at='2026-10-17T11:59:00Z', route_name='booking',
               event_name='quote_viewed', journey_id=UUID, properties={})
TOUCH = dict(registry_version=1, source='instagram', medium='organic_social',
             campaign_id='tehran_pilot_01', content='profile_demo',
             occurred_at='2026-10-17T11:00:00Z')
GRANTED = dict(schema_version=1, policy_version='analytics-v1', optional_analytics='granted',
               analytics_id=UUID, attribution=TOUCH, events=[BROWSER])


def validate_wire(raw, received_at=NOW):
    """Reference wire limits; future V1-29 must enforce these independently."""
    if len(raw.encode('utf-8')) > 16384:
        raise ValueError('batch body exceeds 16384 UTF-8 bytes')

    def unique_pairs(pairs):
        result = {}
        for key, value in pairs:
            if key in result:
                raise ValueError('duplicate JSON field')
            result[key] = value
        return result

    batch = json.loads(raw, object_pairs_hook=unique_pairs)
    validator('browser-batch.schema.json').validate(batch)
    unique = {}
    for event in batch['events']:
        age = received_at - utc(event['occurred_at'])
        if age > timedelta(hours=24) or age < -timedelta(minutes=5):
            raise ValueError('client clock outside accepted bounds')
        old = unique.setdefault(event['event_id'], event)
        if old != event:
            raise ValueError('same event ID with different payload')
    batch['events'] = list(unique.values())
    return batch


def eligible_touch(touch, consent, registry, now=NOW):
    """Reference eligibility only; this does not persist an attribution."""
    if consent != 'granted' or registry['activation_status'] != 'approved_active':
        return False
    if not validator('attribution-touch.schema.json').is_valid(touch):
        return False
    occurred = utc(touch['occurred_at'])
    if not now - timedelta(days=30) <= occurred <= now:
        return False
    return any(c['state'] == 'active' and c['starts_at'] and c['ends_at']
               and utc(c['starts_at']) <= occurred < utc(c['ends_at'])
               and (touch['campaign_id'], touch['source'], touch['medium']) ==
                   (c['campaign_id'], c['source'], c['medium'])
               and touch['content'] in c['contents']
               for c in registry['campaigns'])


def selected_touches(touches, consent, registry, now=NOW):
    eligible = sorted((t for t in touches if eligible_touch(t, consent, registry, now)),
                      key=lambda t: utc(t['occurred_at']))
    # A direct visit supplies no registered touch and cannot erase an eligible one.
    return {'first_touch': eligible[0] if eligible else None,
            'last_non_direct': eligible[-1] if eligible else None}


def activation_reference(signup, publication, completion, as_of):
    rules = json.loads((CONTRACT / 'measurement-policy.json').read_text())['cohort_rules']
    end = signup + timedelta(seconds=rules['activation_window_seconds'])
    return {'mature': end <= as_of,
            'activated': signup <= publication < end and signup <= completion < end}


class AnalyticsContractTests(unittest.TestCase):
    def test_all_schemas_are_valid_and_all_refs_resolve_offline(self):
        for name, schema in SCHEMAS.items():
            with self.subTest(schema=name):
                Draft202012Validator.check_schema(schema)
        validator('browser-batch.schema.json').validate(GRANTED)

    def test_catalogue_matches_exact_event_schemas(self):
        catalogue = json.loads((CONTRACT / 'event-catalogue.json').read_text())
        for source, filename in [('browser', 'browser-event.schema.json'), ('domain', 'domain-transition.schema.json')]:
            schema = SCHEMAS[filename]
            names = schema['properties']['event_name']['enum']
            self.assertEqual(set(names), set(catalogue[source]))
            self.assertEqual(len(names), len(set(names)))
            for option in schema['oneOf']:
                name = option['properties']['event_name']['const']
                sample = copy.deepcopy(BROWSER) if source == 'browser' else dict(
                    schema_version=1, event_id=UUID, source='domain', environment='test',
                    is_test=True, is_internal=False, occurred_at='2026-10-17T12:00:00Z',
                    event_name=name, resource_key=UUID, transition_version=1, properties={})
                sample['event_name'] = name
                if source == 'browser':
                    sample['route_name'] = option['properties']['route_name']['enum'][0]
                props = option['properties']['properties']['properties']
                sample['properties'] = {k: v['enum'][0] if 'enum' in v else True for k, v in props.items()}
                with self.subTest(event=name):
                    validator(filename).validate(sample)

    def test_unknown_denied_withdrawn_have_no_identifier_attribution_or_events(self):
        for state in ('unknown', 'denied', 'withdrawn'):
            session = dict(schema_version=1, policy_version='analytics-v1', optional_analytics=state,
                           attribution=None, events=[])
            with self.subTest(state=state):
                validator('consent-session.schema.json').validate(session)
                self.assertFalse(validator('browser-batch.schema.json').is_valid(session))
                for field, value in [('analytics_id', UUID), ('attribution', TOUCH), ('events', [BROWSER])]:
                    invalid = copy.deepcopy(session)
                    invalid[field] = value
                    self.assertFalse(validator('consent-session.schema.json').is_valid(invalid), field)
                # Optional consent is not a replacement for either necessary or
                # business/phone-scoped promotional consent records.
                for unrelated in ('promotional_sms_consent', 'phone_key', 'necessary_product_record'):
                    self.assertFalse(validator('consent-session.schema.json').is_valid({**session, unrelated: True}))

    def test_pii_secrets_urls_and_free_text_are_rejected(self):
        prohibited = {
            'phone': '+989121234567', 'phone_hash': 'a' * 64, 'name': 'مشتری خصوصی',
            'otp': '123456', 'iban': 'IR123456789012345678901234', 'national_code': '0123456789',
            'kyc': 'private-identity', 'auth': 'Bearer fixture', 'cookie': 'session=fixture',
            'csrf': 'fixture', 'token': 'unsubscribe-fixture', 'referrer': 'https://example.test/?phone=0912',
            'page_location': '/payment/?id=secret', 'page_title': 'Private Customer',
            'search': 'private name', 'address': 'private address', 'notes': 'private note',
            'message': 'private campaign text', 'actor_id': 'customer-real', 'business_id': 'business-real',
            'environment': 'production', 'is_test': False, 'is_internal': False, 'source': 'domain',
        }
        for field, value in prohibited.items():
            for place in ('envelope', 'properties'):
                event = copy.deepcopy(BROWSER)
                (event if place == 'envelope' else event['properties'])[field] = value
                with self.subTest(field=field, place=place):
                    self.assertFalse(validator('browser-event.schema.json').is_valid(event))
        for field, value in [('event_name', 'payment_captured'), ('route_name', '/business/@private'),
                             ('event_id', '+989121234567'), ('journey_id', 'a' * 64)]:
            self.assertFalse(validator('browser-event.schema.json').is_valid({**BROWSER, field: value}))
        self.assertFalse(validator('consent-session.schema.json').is_valid({**GRANTED, 'analytics_id': 'a' * 64}))
        domain = dict(schema_version=1, event_id=UUID, source='domain', environment='test', is_test=True,
                      is_internal=False, occurred_at='2026-10-17T12:00:00Z', event_name='payment_captured',
                      resource_key=UUID, transition_version=1, properties={'purpose': 'topup'})
        validator('domain-transition.schema.json').validate(domain)
        for field, value in prohibited.items():
            invalid = copy.deepcopy(domain)
            invalid['properties'][field] = value
            self.assertFalse(validator('domain-transition.schema.json').is_valid(invalid))
        self.assertFalse(validator('browser-event.schema.json').is_valid(domain))
        mock = {**domain, 'event_name': 'booking_confirmed', 'is_test': False,
                'properties': {'origin': 'online', 'funding': 'mock'}}
        self.assertFalse(validator('domain-transition.schema.json').is_valid(mock))
        validator('domain-transition.schema.json').validate({**mock, 'is_test': True})

    def test_event_specific_properties_and_time_batch_limits(self):
        valid = copy.deepcopy(GRANTED)
        validate_wire(json.dumps(valid))
        for occurred in ('2026-02-30T12:00:00Z', '2026-10-17T15:30:00+03:30', 'not-a-date'):
            self.assertFalse(validator('browser-event.schema.json').is_valid({**BROWSER, 'occurred_at': occurred}))
        for occurred in ('2026-10-16T11:59:59Z', '2026-10-17T12:05:01Z'):
            invalid = copy.deepcopy(valid)
            invalid['events'][0]['occurred_at'] = occurred
            with self.assertRaises(ValueError):
                validate_wire(json.dumps(invalid))
        self.assertFalse(validator('browser-batch.schema.json').is_valid({**valid, 'events': valid['events'] * 21}))
        self.assertFalse(validator('browser-batch.schema.json').is_valid({**valid, 'events': []}))
        with self.assertRaises(ValueError):
            validate_wire(json.dumps(valid) + ' ' * 16384)
        with self.assertRaises(ValueError):
            validate_wire('{"optional_analytics":"denied","optional_analytics":"granted"}')
        for props in ({'result_count': '09121234567'}, {'result_count': 'zero', 'text': 'private'}):
            event = {**BROWSER, 'event_name': 'availability_viewed', 'properties': props}
            self.assertFalse(validator('browser-event.schema.json').is_valid(event))

    def test_reference_dedupe_and_policy_limits_are_explicit(self):
        policy = json.loads((CONTRACT / 'measurement-policy.json').read_text())
        limits = policy['ingestion_limits']
        self.assertEqual(limits['maximum_events'], SCHEMAS['consent-session.schema.json']['properties']['events']['maxItems'])
        self.assertEqual(limits['exact_event_id_retry'], 'count_once')
        self.assertEqual(limits['same_event_id_different_payload'], 'conflict')
        retry = {**GRANTED, 'events': [BROWSER, BROWSER]}
        self.assertEqual(len(validate_wire(json.dumps(retry))['events']), 1)
        changed = {**BROWSER, 'occurred_at': '2026-10-17T11:59:01Z'}
        with self.assertRaises(ValueError):
            validate_wire(json.dumps({**GRANTED, 'events': [BROWSER, changed]}))
        denied = policy['denied_or_withdrawn']
        for field in ('create_or_read_identifier', 'transmit_events', 'persist_attribution', 'replay_buffer', 'cookieless_ping'):
            self.assertFalse(denied[field])
        self.assertIsNone(policy['retention_proposals']['financial_audit_ledger_consent_days'])

    def test_reference_tehran_and_cohort_boundaries(self):
        rules = json.loads((CONTRACT / 'measurement-policy.json').read_text())['cohort_rules']
        tehran = ZoneInfo(rules['timezone'])
        # UTC October 16 is already Saturday October 17 in Tehran.
        instant = utc('2026-10-16T20:30:00Z').astimezone(tehran)
        self.assertEqual(instant.isoformat(), '2026-10-17T00:00:00+03:30')
        week_start = instant.replace(hour=0, minute=0, second=0, microsecond=0) - timedelta(days=(instant.weekday() - 5) % 7)
        week4 = week_start + timedelta(days=rules['retention_week4_offset_days'])
        self.assertEqual(week4.isoformat(), '2026-11-14T00:00:00+03:30')
        self.assertEqual((week4 + timedelta(days=rules['retention_week_days'])).isoformat(), '2026-11-21T00:00:00+03:30')
        signup = utc('2026-10-10T12:00:00Z')
        deadline = signup + timedelta(days=7)
        self.assertEqual(activation_reference(signup, signup, deadline - timedelta(microseconds=1), NOW),
                         {'mature': True, 'activated': True})
        self.assertEqual(activation_reference(signup, signup, deadline, NOW),
                         {'mature': True, 'activated': False})
        self.assertFalse(activation_reference(signup, signup, signup, NOW - timedelta(microseconds=1))['mature'])

    def test_attribution_exact_tuple_active_registry_window_and_consent(self):
        registry = json.loads((CONTRACT / 'campaign-registry.json').read_text())
        self.assertFalse(eligible_touch(TOUCH, 'granted', registry))
        registry['activation_status'] = 'approved_active'
        registry['campaigns'][0].update(state='active', starts_at='2026-10-01T00:00:00Z', ends_at='2026-11-01T00:00:00Z')
        self.assertTrue(eligible_touch(TOUCH, 'granted', registry))
        for state in ('unknown', 'denied', 'withdrawn'):
            self.assertEqual(selected_touches([TOUCH], state, registry), {'first_touch': None, 'last_non_direct': None})
        for field, value in [('source', '09121234567'), ('medium', 'paid_private_note'),
                             ('campaign_id', 'customer-alice'), ('content', 'private-service'),
                             ('utm_term', 'phone'), ('url', '/?token=secret')]:
            self.assertFalse(eligible_touch({**TOUCH, field: value}, 'granted', registry))
        newer = {**TOUCH, 'occurred_at': '2026-10-17T11:30:00Z'}
        selected = selected_touches([TOUCH, newer], 'granted', registry)
        self.assertEqual(selected['first_touch'], TOUCH)
        self.assertEqual(selected['last_non_direct'], newer)
        self.assertEqual(selected_touches([TOUCH, newer, {**TOUCH, 'source': 'direct'}], 'granted', registry), selected)
        self.assertFalse(eligible_touch(TOUCH, 'granted', registry, NOW + timedelta(days=31)))
        self.assertFalse(eligible_touch({**TOUCH, 'occurred_at': '2026-11-01T00:00:00Z'}, 'granted', registry, utc('2026-11-01T00:00:00Z')))

    def test_each_kpi_has_source_denominator_purpose_dedupe_window_and_owner(self):
        kpis = json.loads((CONTRACT / 'kpi-map.json').read_text())
        catalogue = json.loads((CONTRACT / 'event-catalogue.json').read_text())
        events = set(catalogue['browser']) | set(catalogue['domain'])
        self.assertEqual(kpis['timezone'], 'Asia/Tehran')
        self.assertEqual(kpis['week_starts'], 'Saturday')
        self.assertEqual(kpis['zero_denominator'], 'N/A')
        self.assertTrue(kpis['metrics'])
        self.assertEqual(len({m['id'] for m in kpis['metrics']}), len(kpis['metrics']))
        for metric in kpis['metrics']:
            with self.subTest(metric=metric['id']):
                for field in ('id', 'purpose', 'owner_role', 'grain', 'numerator', 'denominator', 'sources', 'dedupe_key', 'window', 'status'):
                    self.assertTrue(metric[field], field)
                self.assertTrue(set(metric['events']) <= events)
                for source in metric['sources']:
                    self.assertTrue((ROOT / source['path']).is_file(), source['path'])
                    self.assertIn(source['coverage'], ('existing', 'new_required', 'policy_required', 'external_required'))
        self.assertIn('N/A', next(m for m in kpis['metrics'] if m['id'] == 'attendance_no_show_rate')['window'])
        unknown_age = next(m for m in kpis['metrics'] if m['id'] == 'unknown_money_max_age')
        self.assertTrue(any(s['coverage'] == 'new_required' for s in unknown_age['sources']))
        self.assertIn('N/A', unknown_age['window'])

    def test_draft_cannot_be_mistaken_for_implemented_openapi(self):
        draft = json.loads((CONTRACT / 'openapi.draft.json').read_text())
        implemented = json.loads((ROOT / 'api/openapi.json').read_text())
        self.assertEqual(draft['servers'], [])
        self.assertEqual(draft['x-implementation-status'], 'draft-unimplemented')
        for path, methods in draft['paths'].items():
            self.assertNotIn(path, implemented['paths'])
            for operation in methods.values():
                self.assertFalse(operation['x-implemented'])


if __name__ == '__main__':
    unittest.main(verbosity=2)
