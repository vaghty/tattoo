#!/usr/bin/env python3
"""Check selected Android-planning anchors in a local browser OpenAPI document.

This never generates a client or makes a network request. A passed baseline is
not a passed native readiness gate. See evidence/A01-api-compatibility.md.
"""

import argparse
import json
from pathlib import Path
import sys
from typing import NamedTuple


MAX_SPEC_BYTES = 2 * 1024 * 1024
COMPONENT_REF = '#/components/'
ORIGIN = ('Origin',)
MUTATION = (*ORIGIN, 'X-CSRF-Token')
COMMAND = ('Idempotency-Key',)
VERSIONED = (*MUTATION, *COMMAND, 'If-Match')


def ref(name):
    return {'$ref': COMPONENT_REF + 'schemas/' + name}


def reply(name):
    return {'application/json': ref(name)}


class Anchor(NamedTuple):
    method: str
    path: str
    success: str
    security: str | None  # None: omitted in schema; '': explicit []
    content: dict | None = None  # None: no content schema in baseline, not a wire assertion
    headers: tuple = ()
    request: str | None = None
    extra_status: tuple = ()
    required_query: tuple = ()


def browser_anchors():
    for realm in ('customer', 'provider'):
        prefix = '/v1/' + realm
        session, refresh = realm + 'Session', realm + 'Refresh'
        yield Anchor('post', prefix + '/auth/otp/request', '201', '', reply('OTPChallenge'), ORIGIN, 'OTPRequest', ('429',))
        yield Anchor('post', prefix + '/auth/otp/verify', '200', '', reply('AuthProfile'), ORIGIN, 'OTPVerify', ('429',))
        yield Anchor('post', prefix + '/auth/refresh', '200', refresh, reply('AuthProfile'), MUTATION, extra_status=('401', '403', '409'))
        yield Anchor('post', prefix + '/auth/logout', '204', refresh, headers=MUTATION)
        yield Anchor('get', prefix + '/profile', '200', session, reply('AuthProfile'))
        yield Anchor('patch', prefix + '/profile', '200', session, reply('AuthProfile'), (*MUTATION, 'If-Match'), 'ProfileUpdate')
        yield Anchor('get', prefix + '/notifications', '200', session, reply('ProviderNotifications'))
        yield Anchor('get', prefix + '/notifications/stream', '200', session, {'text/event-stream': {'type': 'string'}}, extra_status=('101',))
        yield Anchor('get', prefix + '/notification-devices', '200', session, reply('NotificationDeviceList'))
        yield Anchor('post', prefix + '/notification-devices', '200', session, reply('NotificationDeviceResult'), MUTATION, 'NotificationDeviceRegistration')
        yield Anchor('delete', prefix + '/notification-devices', '200', session, reply('NotificationDeviceResult'), MUTATION, 'NotificationDeviceDelete')
        yield Anchor('get', prefix + '/bookings/{id}/details', '200', session, reply('BookingDetails'))
        yield Anchor('get', prefix + '/payments/{id}', '200', None, reply('MoneyPayment'), extra_status=('401',))
    directory = '/v1/public/businesses'
    yield Anchor('get', directory, '200', None, {'application/json': {'type': 'array', 'items': ref('Workspace')}})
    yield Anchor('get', directory + '/{username}', '200', None, reply('Workspace'))
    yield Anchor('get', directory + '/{username}/availability', '200', None, reply('BookingAvailability'), required_query=('date', 'services'))
    yield Anchor('post', directory + '/{username}/quote', '200', None, reply('BookingQuote'), request='QuoteInput')
    yield Anchor('get', '/v1/provider/workspace', '200', None, reply('Workspace'))
    yield Anchor('post', '/v1/provider/workspace', '200', None, reply('Workspace'), VERSIONED, 'ShopSave')
    yield Anchor('patch', '/v1/provider/appointments/{id}/time', '200', None, reply('ResourceID'), VERSIONED, 'AppointmentMove')
    bookings = '/v1/customer/bookings'
    yield Anchor('get', bookings, '200', None, extra_status=('401',))
    yield Anchor('post', bookings, '200', None, reply('CustomerBooking'), COMMAND, 'CheckoutInput')
    yield Anchor('get', bookings + '/{id}', '200', None, reply('CustomerBooking'))
    yield Anchor('get', bookings + '/{id}/money', '200', None, reply('BookingMoney'), extra_status=('401',))
    yield Anchor('post', bookings + '/{id}/fund', '200', None, reply('BookingFunding'), (*COMMAND, 'X-CSRF-Token'), 'BookingFundInput')
    yield Anchor('post', bookings + '/{id}/cancel', '200', None, headers=COMMAND, extra_status=('401',))
    yield Anchor('get', '/v1/payments/return', '303', None)


ANCHORS = tuple(browser_anchors())
COOKIE_NAMES = {
    'customerSession': 'customer_session', 'providerSession': 'provider_session',
    'customerRefresh': 'customer_refresh', 'providerRefresh': 'provider_refresh',
}
DTO_FIELDS = {
    'BookingDetails': {'realm': 'string', 'version': 'integer'},
    'AuthProfile': {'realm': 'string', 'csrf_token': 'string', 'version': 'integer', 'memberships': 'array'},
    'OTPChallenge': {'challenge_id': 'string', 'expires_at': 'string', 'resend_at': 'string'},
    'ShopSave': {'published': 'boolean'},
    'Workspace': {'version': 'integer', 'published': 'boolean'},
    'BookingQuote': {name: 'string' for name in ('total_rial', 'deposit_rial', 'prepayment_rial', 'remaining_rial')},
    'BookingMoney': {name: 'string' for name in ('total_rial', 'online_rial', 'offline_rial', 'available_rial')},
    'BookingFundInput': {'wallet_rial': 'string', 'topup_rial': 'string', 'settlement': 'boolean'},
    'MoneyPayment': {'amount_rial': 'string', 'state': 'string'},
}
BROWSER_PROFILE_FIELDS = frozenset(('id', 'realm', 'name', 'phone', 'version', 'csrf_token', 'memberships', 'test_mode'))


def obj(value):
    return value if isinstance(value, dict) else {}


def unique_object(items):
    result = {}
    for name, value in items:
        if name in result:
            raise ValueError('duplicate JSON key')
        result[name] = value
    return result


def parse_spec(path):
    with Path(path).open('rb') as stream:
        data = stream.read(MAX_SPEC_BYTES + 1)
    if len(data) > MAX_SPEC_BYTES:
        raise ValueError('spec above size bound')
    return json.loads(data, object_pairs_hook=unique_object, parse_constant=reject_constant)


def reject_constant(_):
    raise ValueError('invalid JSON constant')


def parameters(path_item, operation, components):
    """Apply path defaults, overridden by an operation parameter of the same kind/name."""
    found = {}
    for raw in (path_item.get('parameters', []), operation.get('parameters', [])):
        if not isinstance(raw, list):
            return None
        here = {}
        for entry in raw:
            item = obj(entry)
            if '$ref' in item:
                key = item['$ref']
                prefix = COMPONENT_REF + 'parameters/'
                if not isinstance(key, str) or not key.startswith(prefix):
                    return None
                item = obj(obj(components.get('parameters')).get(key[len(prefix):]))
            kind, name = item.get('in'), item.get('name')
            if not isinstance(kind, str) or not isinstance(name, str):
                return None
            key = (kind, name.lower() if kind == 'header' else name)
            if key in here:
                return None
            here[key] = item.get('required') is True
        found.update(here)
    return found


def schema_refs(node):
    if isinstance(node, dict):
        local = node.get('$ref')
        if isinstance(local, str) and local.startswith(COMPONENT_REF + 'schemas/'):
            yield local[len(COMPONENT_REF + 'schemas/'):]
        for child in node.values():
            yield from schema_refs(child)
    elif isinstance(node, list):
        for child in node:
            yield from schema_refs(child)


def inspect(spec):
    """Return safe fixed diagnostics; never echo any input path, value, or schema text."""
    findings = []
    if not isinstance(spec, dict) or not isinstance(spec.get('paths'), dict):
        return ['input: missing an OpenAPI paths object']
    if not isinstance(spec.get('openapi'), str) or not spec['openapi'].startswith('3.1.'):
        findings.append('input: expected OpenAPI 3.1')
    if 'security' in spec:
        findings.append('security: browser baseline has no global default; independently review policy drift')
    paths, components = spec['paths'], obj(spec.get('components'))
    schemes, schemas = obj(components.get('securitySchemes')), obj(components.get('schemas'))
    for name, cookie in COOKIE_NAMES.items():
        props = obj(schemes.get(name))
        if (props.get('type'), props.get('in'), props.get('name')) != ('apiKey', 'cookie', cookie):
            findings.append(f'security: changed expected cookie scheme {name}')
    if any(path == '/v1/mobile' or path.startswith('/v1/mobile/') for path in paths):
        findings.append('native: mobile paths now declared; stop and review the implementation and gates')
    for candidate in schemes.values():
        scheme = obj(candidate)
        if scheme.get('type') in ('oauth2', 'openIdConnect') or (
            scheme.get('type') == 'http' and str(scheme.get('scheme', '')).lower() == 'bearer'
        ):
            findings.append('native: unexpected bearer/OAuth/OIDC scheme; review before claiming support')
            break
    requested_refs = set(DTO_FIELDS)
    for anchor in ANCHORS:
        label = f'{anchor.method.upper()} {anchor.path}'
        path_item = obj(paths.get(anchor.path))
        operation = obj(path_item.get(anchor.method))
        if not operation:
            findings.append(f'{label}: required method/path missing')
            continue
        security = None if anchor.security is None else [] if anchor.security == '' else [{anchor.security: []}]
        if (('security' in operation) != (security is not None)) or operation.get('security') != security:
            findings.append(f'{label}: changed documented security declaration')
        parsed = parameters(path_item, operation, components)
        if parsed is None:
            findings.append(f'{label}: unsupported or duplicate parameter declaration')
        else:
            for header in anchor.headers:
                if not parsed.get(('header', header.lower())):
                    findings.append(f'{label}: required {header} header no longer documented')
            for segment in anchor.path.split('/'):
                if segment.startswith('{') and segment.endswith('}') and not parsed.get(('path', segment[1:-1])):
                    findings.append(f'{label}: required placeholder {segment} no longer documented')
            for name in anchor.required_query:
                if not parsed.get(('query', name)):
                    findings.append(f'{label}: required {name} query parameter no longer documented')
        responses = obj(operation.get('responses'))
        for status in (anchor.success, *anchor.extra_status):
            if not isinstance(responses.get(status), dict):
                findings.append(f'{label}: documented HTTP {status} response unavailable')
        content = obj(obj(responses.get(anchor.success)).get('content'))
        if anchor.content is None and content:
            findings.append(f'{label}: formerly unmodeled response now has content; review explicitly')
        for mime, shape in (anchor.content or {}).items():
            if obj(content.get(mime)).get('schema') != shape:
                findings.append(f'{label}: changed documented success media/schema {mime}')
            requested_refs.update(schema_refs(shape))
        if anchor.request:
            body = obj(operation.get('requestBody'))
            if body.get('required') is not True or obj(obj(body.get('content')).get('application/json')).get('schema') != ref(anchor.request):
                findings.append(f'{label}: changed required JSON request schema')
            requested_refs.add(anchor.request)
    for name in sorted(requested_refs):
        if not obj(schemas.get(name)):
            findings.append(f'schema: missing selected local reference {name}')
    for name, fields in DTO_FIELDS.items():
        schema = obj(schemas.get(name))
        required, properties = schema.get('required'), obj(schema.get('properties'))
        for prop, kind in fields.items():
            if obj(properties.get(prop)).get('type') != kind or not isinstance(required, list) or prop not in required:
                findings.append(f'schema: {name}.{prop} no longer documented as required {kind}')
    for name in ('AuthProfile', 'BookingDetails'):
        realm = obj(obj(obj(schemas.get(name)).get('properties')).get('realm')).get('enum')
        if not isinstance(realm, list) or sorted(realm, key=str) != ['customer', 'provider']:
            findings.append(f'schema: {name}.realm no longer encodes exactly customer/provider')
    if set(obj(obj(schemas.get('AuthProfile')).get('properties'))) != BROWSER_PROFILE_FIELDS:
        findings.append('schema: AuthProfile fields changed; re-audit credential and metadata boundaries')
    return findings


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('openapi_file', help='existing local api/openapi.json from the verified baseline checkout')
    args = parser.parse_args(argv)
    try:
        findings = inspect(parse_spec(args.openapi_file))
    except (OSError, ValueError, RecursionError):
        print('ERROR: cannot read a bounded, valid local OpenAPI JSON document', file=sys.stderr)
        return 2
    if findings:
        print('DRIFT: selected browser OpenAPI baseline needs review', file=sys.stderr)
        for item in findings:
            print(f'- {item}', file=sys.stderr)
        return 1
    print(f'PASS: {len(ANCHORS)} selected documented browser operations match the pinned expectations.')
    print('NATIVE READINESS: BLOCKED (no declared /v1/mobile routes or bearer/OAuth/OIDC scheme in this schema; A01/G0 not accepted).')
    print('Contract-only: no wire, authorization, Android, tenant, provider, or deployment behavior was tested.')
    return 0


if __name__ == '__main__':
    sys.exit(main())
