"""Synthetic, offline tests for the Android-planning browser schema gate."""

from contextlib import redirect_stderr, redirect_stdout
from copy import deepcopy
from io import StringIO
import json
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest.mock import patch

checker = runpy.run_path(Path(__file__).with_name('check-api-baseline.py'))
parse_spec = checker['parse_spec']
inspect = checker['inspect']
main = checker['main']


def fixture():
    """Minimal hand-authored document skeleton; seed selected declarative rows."""
    components = {'securitySchemes': {
        'customerSession': {'type': 'apiKey', 'in': 'cookie', 'name': 'customer_session'},
        'providerSession': {'type': 'apiKey', 'in': 'cookie', 'name': 'provider_session'},
        'customerRefresh': {'type': 'apiKey', 'in': 'cookie', 'name': 'customer_refresh'},
        'providerRefresh': {'type': 'apiKey', 'in': 'cookie', 'name': 'provider_refresh'},
    }, 'schemas': {}}
    spec = {'openapi': '3.1.0', 'paths': {}, 'components': components}
    for anchor in checker['ANCHORS']:
        item = spec['paths'].setdefault(anchor.path, {})
        operation = item[anchor.method] = {'responses': {
            key: {'description': 'fixture'} for key in (anchor.success, *anchor.extra_status)
        }}
        if anchor.security is not None:
            operation['security'] = [] if not anchor.security else [{anchor.security: []}]
        params = [{'in': 'header', 'name': h, 'required': True} for h in anchor.headers]
        params += [{'in': 'path', 'name': s[1:-1], 'required': True} for s in anchor.path.split('/') if s.startswith('{') and s.endswith('}')]
        params += [{'in': 'query', 'name': name, 'required': True} for name in anchor.required_query]
        if params:
            operation['parameters'] = params
        if anchor.content:
            operation['responses'][anchor.success]['content'] = {
                mime: {'schema': deepcopy(shape)} for mime, shape in anchor.content.items()
            }
            for name in checker['schema_refs'](anchor.content):
                components['schemas'].setdefault(name, {'type': 'object'})
        if anchor.request:
            operation['requestBody'] = {'required': True, 'content': {'application/json': {
                'schema': {'$ref': '#/components/schemas/' + anchor.request},
            }}}
            components['schemas'].setdefault(anchor.request, {'type': 'object'})
    for name, fields in checker['DTO_FIELDS'].items():
        components['schemas'][name] = {'type': 'object', 'required': list(fields), 'properties': {
            key: {'type': kind} for key, kind in fields.items()
        }}
    for name in ('AuthProfile', 'BookingDetails'):
        components['schemas'][name]['properties']['realm']['enum'] = ['customer', 'provider']
    props = components['schemas']['AuthProfile']['properties']
    for key in ('id', 'name', 'phone', 'test_mode'):
        props[key] = {'type': 'boolean' if key == 'test_mode' else 'string'}
    return spec


class ApiBaselineTests(unittest.TestCase):
    def setUp(self):
        self.spec = fixture()
        self.paths = self.spec['paths']

    def test_selected_browser_contract_can_pass_without_native_readiness(self):
        self.assertEqual(inspect(self.spec), [])
        with patch.dict(main.__globals__, {'parse_spec': lambda _: self.spec}), redirect_stdout(StringIO()) as out:
            self.assertEqual(main(['local.json']), 0)
        self.assertIn('NATIVE READINESS: BLOCKED', out.getvalue())
        self.assertIn('no wire, authorization, Android', out.getvalue())

    def test_required_method_and_realm_cannot_be_substituted(self):
        verify = self.paths['/v1/customer/auth/otp/verify']
        verify['get'] = verify.pop('post')
        self.paths['/v1/customer/profile']['get']['security'] = [{'providerSession': []}]
        found = inspect(self.spec)
        self.assertIn('POST /v1/customer/auth/otp/verify: required method/path missing', found)
        self.assertIn('GET /v1/customer/profile: changed documented security declaration', found)

    def test_missing_security_is_distinct_from_explicit_unauthenticated(self):
        self.paths['/v1/provider/workspace']['get']['security'] = []
        self.paths['/v1/provider/auth/otp/request']['post'].pop('security')
        found = inspect(self.spec)
        self.assertIn('GET /v1/provider/workspace: changed documented security declaration', found)
        self.assertIn('POST /v1/provider/auth/otp/request: changed documented security declaration', found)

    def test_security_global_defaults_and_refresh_cookie_changes_are_reported(self):
        self.spec['security'] = [{'providerSession': []}]
        self.spec['components']['securitySchemes']['customerRefresh']['in'] = 'header'
        self.assertTrue(any('global default' in item for item in inspect(self.spec)))
        self.assertIn('security: changed expected cookie scheme customerRefresh', inspect(self.spec))

    def test_path_level_required_header_reference_and_case_are_supported(self):
        path = self.paths['/v1/provider/workspace']
        operation = path['post']
        self.spec['components']['parameters'] = {'WorkspaceVersion': {'in': 'header', 'name': 'if-match', 'required': True}}
        path['parameters'] = [{'$ref': '#/components/parameters/WorkspaceVersion'}]
        operation['parameters'] = [p for p in operation['parameters'] if p['name'] != 'If-Match']
        self.assertEqual(inspect(self.spec), [])
        operation['parameters'].append({'in': 'header', 'name': 'IF-MATCH', 'required': False})
        self.assertIn('POST /v1/provider/workspace: required If-Match header no longer documented', inspect(self.spec))
        operation['parameters'].append({'in': 'header', 'name': 'if-match', 'required': True})
        self.assertIn('POST /v1/provider/workspace: unsupported or duplicate parameter declaration', inspect(self.spec))

    def test_commands_require_documented_idempotency_and_typed_payload(self):
        fund = self.paths['/v1/customer/bookings/{id}/fund']['post']
        fund['parameters'] = [p for p in fund['parameters'] if p['name'] != 'Idempotency-Key']
        fund['requestBody']['required'] = False
        self.assertIn('POST /v1/customer/bookings/{id}/fund: required Idempotency-Key header no longer documented', inspect(self.spec))
        self.assertIn('POST /v1/customer/bookings/{id}/fund: changed required JSON request schema', inspect(self.spec))

    def test_required_path_query_and_realm_enums_are_checked(self):
        path = self.paths['/v1/public/businesses/{username}/availability']['get']
        path.pop('parameters')
        schemas = self.spec['components']['schemas']
        schemas['AuthProfile']['properties']['realm']['enum'].append('admin')
        findings = inspect(self.spec)
        self.assertIn('GET /v1/public/businesses/{username}/availability: required placeholder {username} no longer documented', findings)
        self.assertIn('GET /v1/public/businesses/{username}/availability: required services query parameter no longer documented', findings)
        self.assertIn('schema: AuthProfile.realm no longer encodes exactly customer/provider', findings)

    def test_sse_status_and_media_are_not_substitutable(self):
        responses = self.paths['/v1/provider/notifications/stream']['get']['responses']
        del responses['101']
        responses['200']['content'] = {'application/json': {'schema': {'type': 'string'}}}
        self.assertIn('GET /v1/provider/notifications/stream: documented HTTP 101 response unavailable', inspect(self.spec))
        self.assertIn('GET /v1/provider/notifications/stream: changed documented success media/schema text/event-stream', inspect(self.spec))

    def test_exact_rial_and_schema_references_do_not_silently_change(self):
        schemas = self.spec['components']['schemas']
        schemas['MoneyPayment']['properties']['amount_rial']['type'] = 'number'
        del schemas['BookingDetails']
        self.assertIn('schema: MoneyPayment.amount_rial no longer documented as required string', inspect(self.spec))
        self.assertIn('schema: missing selected local reference BookingDetails', inspect(self.spec))

    def test_unknown_non_mobile_paths_remain_out_of_scope(self):
        self.paths['/v1/provider/a-new-unreviewed-feature'] = {'get': {'responses': {'200': {}}}}
        self.assertEqual(inspect(self.spec), [])
        self.paths['/v1/customer/bookings']['get']['responses']['200']['content'] = {
            'application/json': {'schema': {'type': 'array'}}
        }
        self.assertIn('GET /v1/customer/bookings: formerly unmodeled response now has content; review explicitly', inspect(self.spec))

    def test_candidate_native_signals_and_profile_drift_stop_without_echo(self):
        sentinel = 'sentinel-private-input-not-for-output'
        self.paths['/v1/mobile/' + sentinel] = {'get': {}}
        self.spec['components']['securitySchemes'][sentinel] = {'type': 'http', 'scheme': 'Bearer'}
        self.spec['components']['schemas']['AuthProfile']['properties'][sentinel] = {'type': 'string'}
        with patch.dict(main.__globals__, {'parse_spec': lambda _: self.spec}), redirect_stderr(StringIO()) as err:
            self.assertEqual(main(['local.json']), 1)
        report = err.getvalue()
        self.assertIn('mobile paths now declared', report)
        self.assertIn('bearer/OAuth/OIDC scheme', report)
        self.assertIn('AuthProfile fields changed', report)
        self.assertNotIn(sentinel, report)

    def test_malformed_duplicate_and_missing_inputs_return_redacted_error(self):
        sentinel = 'sentinel-private-input-not-for-output'
        samples = (b'\xff', b'{"paths": {}, "paths": {}}', b'{"openapi":NaN}')
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / (sentinel + '.json')
            for content in samples:
                with self.subTest(content=content):
                    file.write_bytes(content)
                    with redirect_stderr(StringIO()) as err:
                        self.assertEqual(main([str(file)]), 2)
                    self.assertNotIn(sentinel, err.getvalue())
            file.unlink()
            with redirect_stderr(StringIO()) as err:
                self.assertEqual(main([str(file)]), 2)
            self.assertNotIn(sentinel, err.getvalue())

    def test_file_bound_and_malformed_nested_shapes_fail_cleanly(self):
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / 'fixture.json'
            file.write_text(json.dumps(self.spec))
            with patch.dict(parse_spec.__globals__, {'MAX_SPEC_BYTES': 8}):
                with self.assertRaises(ValueError):
                    parse_spec(file)
        self.spec['components']['securitySchemes'] = ['not an object']
        self.paths['/v1/customer/auth/otp/request']['post']['parameters'] = {'not': 'an array'}
        self.assertIn('POST /v1/customer/auth/otp/request: unsupported or duplicate parameter declaration', inspect(self.spec))
        self.assertIn('security: changed expected cookie scheme customerSession', inspect(self.spec))


if __name__ == '__main__':
    unittest.main()
