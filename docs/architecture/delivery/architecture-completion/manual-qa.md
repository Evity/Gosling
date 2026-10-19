# Independent manual QA — architecture completion

## Verdict

**PASS — 43/43 recorded checks passed** against the protected local learning runtime.

This lane used `http://127.0.0.1:19095` only. The public runtime on `19094` and the root agent's browser/processes were not used. The source binding at final report time was HEAD `a16e4fee52cf44cf6a974e605e68f47c8f98249b`, manifest SHA-256 `03d84d63a47831d7cf5d6902b0d0cf6bf76807fc7e4c702b98b95d6397308a3d`, 185 files. The browser session registered before opening initially referenced the prior `f94500...` manifest; a documentation-only ADR correction changed the manifest to `03d84d...` before this final report. The final HTTP and browser evidence is bound to `03d84d...`.

## Evidence

- [HTTP evidence](evidence/independent-qa-http.json) — **33/33 PASS** using `urllib.request.ProxyHandler({})` with proxy bypass. It records fresh health/meta, missing/wrong/valid bearer checks, `allow_live=false` and Live `403`, unknown provider/action and malformed JSON boundaries, Demo Supabase login/session/logout with safe user metadata and named cookie only, Demo product/order amount calculation, pay and idempotent retry, checkout Live-disabled response, negative amount, oversized quantity, and stock-unavailable boundaries.
- [Browser evidence](evidence/independent-qa-browser.json) — **10/10 PASS** at 375×900 in the separately named session `gosling-architecture-completion-manual-qa-20261012`. It records the unauthorized retry state, Admin token save, overview metrics, Releases Demo with disabled Live, Supabase Demo login/Profile/logout, token clear, storage clear, diagnostics, and owned-session closure.
- Screenshots: [unauthorized](evidence/independent-qa-unauthorized.png), [authenticated](evidence/independent-qa-authenticated.png), [Demo result](evidence/independent-qa-demo.png), [cleared](evidence/independent-qa-cleared.png).
- [Ownership receipt](evidence/independent-qa-ownership.json) — registration preceded browser open; only the owned session was closed; credential and local/session storage were cleared; final browser state was inactive.

## Observations and limits

- Console errors: **none observed**. Uncaught page errors: **none observed**. Browser `document.documentElement.scrollWidth` stayed at **375px**, so no horizontal overflow was observed at the tested viewport.
- No cloud/live SaaS request, real payment gateway key, external credential, or public runtime mutation was used. The product/order flow ran through the isolated protected JSON store. Local Demo login and Demo order/payment mutations were authorized by the task and are reflected only in that protected store.
- This is a bounded mobile interaction and HTTP smoke check. It does not claim full visual fresh approval, production SaaS acceptance, Docker execution, or multi-instance behavior.
- Source, frontend, dependencies, git history, and runtime processes were unchanged by this QA lane. Only this report and `independent-qa*` evidence files were written by this lane.
