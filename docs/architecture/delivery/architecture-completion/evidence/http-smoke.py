import hashlib
import hmac
import http.cookiejar
import json
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

base = 'http://127.0.0.1:19094'
api = '/api/v1/platform'
jar = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), urllib.request.HTTPCookieProcessor(jar))
checks = []
run_id = str(time.time_ns())
completed = False

def call(label, method, path, payload=None, expected=200, extra=None, raw=None):
    headers = {'Content-Type': 'application/json'}
    headers.update(extra or {})
    data = raw if raw is not None else (json.dumps(payload).encode() if payload is not None else None)
    req = urllib.request.Request(base + path, data=data, headers=headers, method=method)
    try:
        res = opener.open(req, timeout=25)
    except urllib.error.HTTPError as err:
        res = err
    with res:
        body = res.read()
        status = res.status
        response_headers = dict(res.headers)
    checks.append({'case': label, 'status': status, 'expected': expected, 'pass': status == expected})
    if status != expected:
        raise AssertionError(f'{label}: {status} != {expected}: {body[:250]!r}')
    if 'application/json' in response_headers.get('Content-Type', ''):
        return json.loads(body)
    return body, response_headers

def verify(label, condition):
    checks.append({'case': label, 'pass': bool(condition)})
    if not condition:
        raise AssertionError(label)

def event(label, order, kind, payment_status='', amount=None, expected=200, live=False):
    body = json.dumps({'id': run_id + '_' + label, 'type': kind, 'livemode': live, 'data': {'object': {
        'id': 'cs_' + order['id'], 'amount_total': order['amount_minor'] if amount is None else amount,
        'currency': order['currency'].lower(), 'payment_status': payment_status,
        'metadata': {'order_id': order['id'], 'intent_id': order['intent_id']}}}}, separators=(',', ':')).encode()
    timestamp = str(int(time.time()))
    signature = hmac.new(b'whsec_local_qa_fixture', timestamp.encode() + b'.' + body, hashlib.sha256).hexdigest()
    return call(label, 'POST', api + '/webhooks/stripe', expected=expected, extra={'Stripe-Signature': f't={timestamp},v1={signature}'}, raw=body)

def live_order(label, amount=2599):
    product = call(label + ' product', 'POST', api + '/products', {'title': label, 'amount_minor': amount, 'currency': 'USD', 'stock': 2, 'mode': 'live'}, 201)
    order = call(label + ' order', 'POST', api + '/orders', {'mode': 'live', 'items': [{'product_id': product['id'], 'quantity': 1}]}, 201)
    call(label + ' missing Stripe key', 'POST', api + '/orders/' + order['id'] + '/checkout', {}, 502)
    updated = next(item for item in call(label + ' pending order', 'GET', api + '/orders') if item['id'] == order['id'])
    verify(label + ' intent persisted before upstream call', bool(updated['intent_id']) and updated['status'] == 'pending' and not updated.get('checkout_url'))
    return product, updated

try:
    health = call('health', 'GET', '/health')
    verify('healthy', health['status'] == 'ok')
    meta = call('metadata', 'GET', api + '/meta')
    verify('mode metadata', meta['allow_live'] and not meta['auth_required'] and meta['persistence'] == 'json_file')
    providers = call('catalog', 'GET', api + '/integrations')
    verify('19 providers', len(providers) == 19 and len({p['id'] for p in providers}) == 19)
    for provider in providers:
        for action in provider['actions']:
            inputs = {f['key']: f.get('default') or 'learning' for f in action['fields']}
            inputs.update({'to': 'learner@example.test', 'subject': 'Learning', 'body': 'Demo only', 'message': 'Demo only', 'text': '学习项目中文摘要与 API 实践', 'path': 'lesson.txt', 'title': 'Learning note'})
            result = call(provider['id'] + '/' + action['id'] + ' demo', 'POST', api + '/integrations/' + provider['id'] + '/run', {'action': action['id'], 'mode': 'demo', 'input': inputs})
            verify('result mode/status/items ' + provider['id'] + '/' + action['id'], result['mode'] == 'demo' and result['status'] == 'succeeded' and isinstance(result['items'], list))
    imported = call('Shopify demo import', 'POST', api + '/import/shopify', {'mode': 'demo'})
    verify('Shopify demo imported', imported['imported'] == 1)
    call('negative product price', 'POST', api + '/products', {'title': 'Bad', 'amount_minor': -1, 'currency': 'USD', 'stock': 2}, 400)
    demo_order = call('demo order', 'POST', api + '/orders', {'mode': 'demo', 'items': [{'product_id': 'demo-hades', 'quantity': 2}]}, 201)
    verify('server integer price', demo_order['amount_minor'] == 4998 and demo_order['status'] == 'pending')
    call('demo paid', 'POST', api + '/orders/' + demo_order['id'] + '/demo-pay', {})
    again = call('demo pay idempotent', 'POST', api + '/orders/' + demo_order['id'] + '/demo-pay', {})
    verify('demo paid state', again['status'] == 'paid')
    call('demo cannot Stripe checkout', 'POST', api + '/orders/' + demo_order['id'] + '/checkout', {}, 403)
    call('mixed product mode', 'POST', api + '/orders', {'mode': 'live', 'items': [{'product_id': 'demo-hades', 'quantity': 1}]}, 409)
    call('stock unavailable', 'POST', api + '/orders', {'mode': 'demo', 'items': [{'product_id': 'demo-hades', 'quantity': 99}]}, 409)
    _, paid = live_order('Paid fixture')
    verify('signed paid accepted', event('evt_paid_qa', paid, 'checkout.session.completed', 'paid')['accepted'])
    verify('signed event duplicate', event('evt_paid_qa', paid, 'checkout.session.completed', 'paid')['accepted'] is False)
    event('evt_paid_mismatch', paid, 'checkout.session.completed', 'paid', amount=1, expected=409)
    event('evt_paid_expire', paid, 'checkout.session.expired', expected=409)
    exp_product, exp_order = live_order('Expired fixture')
    event('evt_expired_qa', exp_order, 'checkout.session.expired')
    verify('expired stock restored', next(p for p in call('stock after expiry', 'GET', api + '/products') if p['id'] == exp_product['id'])['stock'] == 2)
    event('evt_expired_paid', exp_order, 'checkout.session.completed', 'paid', expected=409)
    _, failed = live_order('Async failure fixture')
    event('evt_async_failed', failed, 'checkout.session.async_payment_failed')
    _, zero = live_order('Zero amount fixture', 0)
    event('evt_zero_paid', zero, 'checkout.session.completed', 'no_payment_required')
    for provider in ['resend', 'slack', 'discord']:
        call(provider + ' notification demo', 'POST', api + '/notifications', {'provider': provider, 'mode': 'demo', 'to': 'learner@example.test', 'subject': 'Learning', 'body': 'Demo only'})
    call('AI demo', 'POST', api + '/ai/summarize', {'provider': 'openai', 'mode': 'demo', 'text': '学习与实践'})
    call('missing OpenAI credentials', 'POST', api + '/ai/summarize', {'provider': 'openai', 'mode': 'live', 'text': 'Learning'}, 502)
    auth = call('Supabase demo login', 'POST', api + '/auth/login', {'mode': 'demo', 'email': 'learner@example.test', 'password': 'demo-password'})
    verify('safe auth cookie', auth['authenticated'] and 'access_token' not in auth and any(c.name == 'gosling_supabase_session' for c in jar))
    call('Supabase session', 'GET', api + '/auth/session')
    call('Supabase logout', 'POST', api + '/auth/logout', {})
    call('invalid login', 'POST', api + '/auth/login', {'mode': 'demo', 'email': 'bad', 'password': 'bad'}, 401)
    boundary = 'GoslingQAFileBoundary'
    content = b'Gosling learning upload and download\n'
    raw = ('--' + boundary + '\r\nContent-Disposition: form-data; name="file"; filename="lesson.txt"\r\nContent-Type: text/plain\r\n\r\n').encode() + content + ('\r\n--' + boundary + '--\r\n').encode()
    file = call('local upload', 'POST', api + '/files', expected=201, extra={'Content-Type': 'multipart/form-data; boundary=' + boundary}, raw=raw)
    downloaded, headers = call('local download', 'GET', api + '/files/' + file['id'])
    verify('download content and attachment', downloaded == content and 'attachment' in headers.get('Content-Disposition', '') and headers.get('X-Content-Type-Options') == 'nosniff')
    call('invalid file ID', 'GET', api + '/files/not-a-file', expected=404)
    over = raw.replace(content, b'x' * ((8 << 20) + 1))
    call('oversized upload', 'POST', api + '/files', expected=400, extra={'Content-Type': 'multipart/form-data; boundary=' + boundary}, raw=over)
    call('unknown provider', 'POST', api + '/integrations/unknown/run', {'mode': 'demo', 'action': 'unknown'}, 404)
    call('unknown action', 'POST', api + '/integrations/github/run', {'mode': 'demo', 'action': 'unknown'}, 404)
    call('invalid mode', 'POST', api + '/integrations/github/run', {'mode': 'invalid', 'action': 'releases'}, 400)
    call('trailing JSON', 'POST', api + '/import/shopify', expected=400, raw=b'{"mode":"demo"}{}')
    call('bad origin', 'POST', api + '/import/shopify', {'mode': 'demo'}, 403, {'Origin': 'https://evil.example'})
    call('bad media', 'POST', api + '/import/shopify', {'mode': 'demo'}, 415, {'Content-Type': 'text/plain'})
    call('bad webhook signature', 'POST', api + '/webhooks/stripe', {}, 401, {'Stripe-Signature': 't=1,v1=bad'})
    github = call('GitHub demo releases regression', 'POST', api + '/integrations/github/run', {'mode': 'demo', 'action': 'releases', 'input': {'repo': 'microsoft/TypeScript'}})
    verify('GitHub demo result items', github['mode'] == 'demo' and github['status'] == 'succeeded' and len(github['items']) > 0)
    metrics, _ = call('Prometheus metrics', 'GET', '/metrics')
    verify('real request metrics', b'gosling_http_requests_total' in metrics)
    snapshot = {key: call('snapshot ' + key, 'GET', api + '/' + key) for key in ['products', 'orders', 'runs', 'files', 'webhooks']}
    (Path(json.loads(Path('docs/architecture/delivery/architecture-completion/evidence/runtime-ownership.json').read_text())['temporary_root'])/'persistence-before.json').write_text(json.dumps(snapshot))
    completed = True
finally:
    destination = Path('docs/architecture/delivery/architecture-completion/evidence/http-smoke.json')
    destination.write_text(json.dumps({'binding': json.loads(Path('docs/architecture/delivery/architecture-completion/evidence/source-binding.json').read_text()), 'scope': 'local Demo and signed Stripe fixtures; no external SaaS request', 'completed': completed, 'checks': checks, 'passed': sum(c['pass'] for c in checks), 'total': len(checks)}, indent=2))
    print(json.dumps({'passed': sum(c['pass'] for c in checks), 'total': len(checks)}))
