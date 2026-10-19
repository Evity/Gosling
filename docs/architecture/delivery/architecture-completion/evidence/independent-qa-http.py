import http.cookiejar
import json
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path


BASE = "http://127.0.0.1:19095"
API = BASE + "/api/v1/platform"
TOKEN = sys.stdin.readline().strip()
if not TOKEN:
    raise SystemExit("fixture token must be supplied on stdin")

cookie_jar = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(
    urllib.request.ProxyHandler({}), urllib.request.HTTPCookieProcessor(cookie_jar)
)
admin = {"Authorization": "Bearer " + TOKEN}
checks = []


def safe_body(body):
    try:
        value = json.loads(body)
    except (TypeError, ValueError):
        return {"kind": "non_json", "bytes": len(body)}
    if isinstance(value, list):
        return {"kind": "list", "items_count": len(value)}
    if not isinstance(value, dict):
        return {"kind": type(value).__name__}
    result = {}
    for key in ("id", "code", "message", "allow_live", "auth_required", "persistence", "mode", "status", "accepted", "authenticated", "amount_minor", "currency", "stock", "title", "imported"):
        if key in value:
            result[key] = value[key]
    if isinstance(value.get("user"), dict):
        user = value["user"]
        result["user"] = {key: user[key] for key in ("id", "email") if key in user}
    if isinstance(value.get("items"), list):
        result["items_count"] = len(value["items"])
    if isinstance(value.get("providers"), list):
        result["providers_count"] = len(value["providers"])
    if isinstance(value.get("actions"), list):
        result["actions_count"] = len(value["actions"])
    return result


def call(name, method, path, payload=None, expected=200, headers=None, raw=None):
    request_headers = {"Content-Type": "application/json"}
    request_headers.update(headers or {})
    data = raw if raw is not None else (json.dumps(payload).encode() if payload is not None else None)
    request = urllib.request.Request(BASE + path, data=data, headers=request_headers, method=method)
    try:
        response = opener.open(request, timeout=20)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        body = response.read()
        status = response.status
        content_type = response.headers.get("Content-Type", "")
        set_cookie = [part.split("=", 1)[0] for part in response.headers.get_all("Set-Cookie", [])]
    passed = status == expected
    check = {
        "name": name,
        "method": method,
        "path": path,
        "status": status,
        "expected": expected,
        "pass": passed,
        "content_type": content_type.split(";", 1)[0],
        "response": safe_body(body),
    }
    if set_cookie:
        check["set_cookie_names"] = set_cookie
    checks.append(check)
    return status, safe_body(body)


def verify(name, condition, details=None):
    check = {"name": name, "pass": bool(condition)}
    if details:
        check["details"] = details
    checks.append(check)


try:
    status, health = call("protected health", "GET", "/health")
    verify("learning runtime healthy", status == 200 and health.get("status") == "ok", health)
    status, meta = call("public meta", "GET", "/api/v1/platform/meta")
    verify("Live disabled metadata", status == 200 and meta.get("allow_live") is False and meta.get("auth_required") is True, meta)
    status, _ = call("missing bearer", "GET", "/api/v1/platform/integrations", expected=401)
    status, _ = call("wrong bearer", "GET", "/api/v1/platform/integrations", expected=401, headers={"Authorization": "Bearer wrong-local-token"})
    status, catalog = call("valid bearer catalog", "GET", "/api/v1/platform/integrations", headers=admin)
    verify("catalog available with valid bearer", status == 200 and catalog.get("items_count") == 19, catalog)
    call("Live integration disabled", "POST", "/api/v1/platform/integrations/github/run", {"mode": "live", "action": "releases"}, expected=403, headers=admin)
    call("unknown provider boundary", "POST", "/api/v1/platform/integrations/unknown/run", {"mode": "demo", "action": "unknown"}, expected=404, headers=admin)
    call("unknown action boundary", "POST", "/api/v1/platform/integrations/github/run", {"mode": "demo", "action": "unknown"}, expected=404, headers=admin)
    call("invalid mode boundary", "POST", "/api/v1/platform/integrations/github/run", {"mode": "invalid", "action": "releases"}, expected=400, headers=admin)
    call("malformed JSON boundary", "POST", "/api/v1/platform/import/shopify", expected=400, headers=admin, raw=b'{bad-json')

    status, auth = call("Supabase Demo login", "POST", "/api/v1/platform/auth/login", {"mode": "demo", "email": "learner@example.test", "password": "demo-password"}, headers=admin)
    verify("safe Demo auth projection", status == 200 and auth.get("authenticated") is True and "access_token" not in auth, auth)
    verify("safe session cookie name", any(cookie.name == "gosling_supabase_session" for cookie in cookie_jar), {"cookie_names": [cookie.name for cookie in cookie_jar]})
    status, session = call("Supabase session", "GET", "/api/v1/platform/auth/session", headers=admin)
    verify("session exposes user metadata", status == 200 and session.get("authenticated") is True and session.get("user", {}).get("email") == "learner@example.test", session)
    call("Supabase logout", "POST", "/api/v1/platform/auth/logout", {}, headers=admin)
    cookie_jar.clear()
    status, after_logout = call("session after logout", "GET", "/api/v1/platform/auth/session", headers=admin)
    verify("logout clears session", status == 200 and after_logout.get("authenticated") is False, after_logout)
    call("invalid Demo login boundary", "POST", "/api/v1/platform/auth/login", {"mode": "demo", "email": "bad", "password": "bad"}, expected=401, headers=admin)

    unique = str(time.time_ns())[-8:]
    product_payload = {"title": "Independent QA " + unique, "amount_minor": 1234, "currency": "USD", "stock": 3, "mode": "demo"}
    status, product = call("Demo product create", "POST", "/api/v1/platform/products", product_payload, expected=201, headers=admin)
    verify("product amount integer", status == 201 and product.get("amount_minor") == 1234 and product.get("currency") == "USD", product)
    product_id = product.get("id")
    if not product_id:
        verify("product id returned", False)
    else:
        order_payload = {"mode": "demo", "items": [{"product_id": product_id, "quantity": 2}]}
        status, order = call("Demo order create", "POST", "/api/v1/platform/orders", order_payload, expected=201, headers=admin)
        verify("server order amount", status == 201 and order.get("amount_minor") == 2468 and order.get("status") == "pending", order)
        order_id = order.get("id")
        if order_id:
            call("Demo order pay", "POST", "/api/v1/platform/orders/" + order_id + "/demo-pay", {}, headers=admin)
            status, retry = call("Demo order pay retry", "POST", "/api/v1/platform/orders/" + order_id + "/demo-pay", {}, headers=admin)
            verify("pay retry is idempotent", status == 200 and retry.get("status") == "paid", retry)
            call("Demo checkout unavailable", "POST", "/api/v1/platform/orders/" + order_id + "/checkout", {}, expected=403, headers=admin)
        else:
            verify("order id returned", False)
    call("negative product amount", "POST", "/api/v1/platform/products", {"title": "Invalid", "amount_minor": -1, "currency": "USD", "stock": 1, "mode": "demo"}, expected=400, headers=admin)
    call("oversized order quantity boundary", "POST", "/api/v1/platform/orders", {"mode": "demo", "items": [{"product_id": product_id or "missing", "quantity": 9999}]}, expected=400, headers=admin)
    call("stock unavailable boundary", "POST", "/api/v1/platform/orders", {"mode": "demo", "items": [{"product_id": product_id or "missing", "quantity": 4}]}, expected=409, headers=admin)
finally:
    output = {
        "binding": {
            "head": "a16e4fee52cf44cf6a974e605e68f47c8f98249b",
            "source_manifest_sha256": "03d84d63a47831d7cf5d6902b0d0cf6bf76807fc7e4c702b98b95d6397308a3d",
            "source_files": 185,
        },
        "base": BASE,
        "proxy": "urllib.request.ProxyHandler({})",
        "credential_hygiene": "fixture supplied on stdin; authorization headers, token values, cookie values, passwords and access tokens are not recorded",
        "checks": checks,
        "passed": sum(1 for check in checks if check.get("pass")),
        "total": len(checks),
        "all_passed": all(check.get("pass") for check in checks),
    }
    Path("docs/architecture/delivery/architecture-completion/evidence/independent-qa-http.json").write_text(json.dumps(output, indent=2, ensure_ascii=False) + "\n")
    print(json.dumps({"passed": output["passed"], "total": output["total"], "all_passed": output["all_passed"]}))
