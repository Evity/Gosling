# Independent manual QA pre-execution plan

Scope: final Gosling learning workspace runtime on `127.0.0.1:19084` (public,
no admin token) and `127.0.0.1:19085` (protected, fixture token,
`allow_live=false`). No cloud credentials, production endpoints, or product/
order/game mutation are in scope.

## Initial scenario matrix (written before execution)

### P0

| ID | Criterion | Surface / exact invocation | Expected signal |
|---|---|---|---|
| P0-01 | health | HTTP `curl -i http://127.0.0.1:19084/health` | 200, `status=ok`, learning mode |
| P0-02 | public metadata | HTTP `curl -i http://127.0.0.1:19084/api/v1/platform/meta` | 200, `allow_live=false`, no auth required |
| P0-03 | protected unauthenticated | HTTP `curl -i http://127.0.0.1:19085/api/v1/platform/products` | 401 with stable error code |
| P0-04 | protected fixture auth | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' http://127.0.0.1:19085/api/v1/platform/products` | 200 and product JSON |
| P0-05 | live safety gate | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' -H 'Content-Type: application/json' -d '{"action":"releases","mode":"live"}' http://127.0.0.1:19085/api/v1/platform/integrations/github/run` | 403 `live_disabled` |
| P0-06 | demo action | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' -H 'Content-Type: application/json' -d '{"action":"releases","mode":"demo","input":{"repo":"golang/go"}}' http://127.0.0.1:19085/api/v1/platform/integrations/github/run` | 200 succeeded demo result |
| P0-07 | frontend entry | Browser session `gosling-all-in-one-review-qa`: open `http://127.0.0.1:19084/?qa=independent#overview` | full workspace loads |

### P1

| ID | Criterion | Surface / exact invocation | Expected signal |
|---|---|---|---|
| P1-01 | integration catalog | HTTP `curl -i http://127.0.0.1:19084/api/v1/platform/integrations` | 200 and 19 providers |
| P1-02 | overview protected | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' http://127.0.0.1:19085/api/v1/platform/overview` | 200, stable summary shape |
| P1-03 | run history protected | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' http://127.0.0.1:19085/api/v1/platform/runs` | 200, includes demo run after P0-06 |
| P1-04 | invalid provider | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' -H 'Content-Type: application/json' -d '{"action":"x","mode":"demo"}' http://127.0.0.1:19085/api/v1/platform/integrations/no-such/run` | 4xx `not_found` |
| P1-05 | invalid mode | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' -H 'Content-Type: application/json' -d '{"action":"releases","mode":"staging"}' http://127.0.0.1:19085/api/v1/platform/integrations/github/run` | 4xx `invalid_input` |
| P1-06 | malformed JSON | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' -H 'Content-Type: application/json' -d '{"mode":' http://127.0.0.1:19085/api/v1/platform/integrations/github/run` | 400 structured error |
| P1-07 | static cache policy | HTTP `curl -i http://127.0.0.1:19084/` then with future `If-Modified-Since` | 200 body both times, `Cache-Control: no-store` |
| P1-08 | API metadata headers | HTTP `curl -i http://127.0.0.1:19084/api/v1/platform/meta` | JSON content type and no secret/token disclosure |

### P2

| ID | Criterion | Surface / exact invocation | Expected signal |
|---|---|---|---|
| P2-01 | protected empty products | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' http://127.0.0.1:19085/api/v1/platform/products` | valid array, empty state permitted |
| P2-02 | protected empty files | HTTP `curl -i -H 'Authorization: Bearer learning-admin-token' http://127.0.0.1:19085/api/v1/platform/files` | 200 valid list or documented empty state |
| P2-03 | browser admin retry | Browser public session: enter bogus admin token, save/refresh, inspect error and click Retry | visible error with Retry action, no crash |
| P2-04 | browser clear | Browser public session at 375px: enter token, click 清除, inspect field/storage | field and stored token clear |
| P2-05 | protected mode dialog | Browser protected session at 375px: open Integrations and a provider action dialog | Live option disabled while `allow_live=false` |

## Five augmentation scenarios to add after the initial plan

| ID | Criterion | Adversarial class | Expected signal |
|---|---|---|---|
| A-01 | auth boundary | wrong bearer token | 401 and no protected payload |
| A-02 | method/media boundary | POST action without JSON content type | 415 structured error |
| A-03 | mode boundary | live request on public no-token runtime | 403, no external call |
| A-04 | browser console health | independent browser session after forced full load and UI navigation | zero uncaught page errors |
| A-05 | API schema boundary | unknown action on known provider | 4xx `invalid_input` or `not_found`, no success record |
