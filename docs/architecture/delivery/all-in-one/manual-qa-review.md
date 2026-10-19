# Independent final manual QA review

**Verdict: PASS. No blockers in the assigned final QA scope.**

Executed independently on 2026-10-09 against public `127.0.0.1:19084` and protected, Live-disabled `127.0.0.1:19085`. The existing [scenario plan](evidence/independent-manual-qa-plan-oct4.md) supplied the cases; its older binding is superseded by this final binding.

- HEAD: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- Source manifest SHA-256: `6ecccadf42e60413a2b20a270c0615f05df19baee2f46cb1be1e1f7acdb5cdc1`
- Source files: **173**, personally rehashed; **zero mismatches**. [Binding evidence](evidence/final-independent-qa-binding.json).

## HTTP checks

**14/14 passed**, with local proxies explicitly disabled through `ProxyHandler({})`. [Recorded responses and status assertions](evidence/final-independent-qa-http.json).

| Scenario | Observed |
|---|---|
| Public health and metadata | 200; healthy learning runtime; Live disabled |
| Public catalog | 200; 19 providers |
| GitHub public metadata | configuration=`public`; required_env=[]; missing_env=[] |
| Protected catalog: missing / wrong / valid token | 401 / 401 / 200 |
| Protected metadata and overview | 200; auth required; schema and metrics present |
| Live GitHub release request | 403 |
| Unknown provider / action | 404 / 404; structured errors |
| Malformed JSON | 400; structured error |
| Static index / future If-Modified-Since | 200 / 200; `Cache-Control: no-store` |

## Mobile browser checks

Fresh full navigation to `/?qa=independent#overview` at **375×900** used only the registered session `gosling-final-independent-qa`. All final recorded browser commands succeeded. [Browser evidence](evidence/final-independent-qa-browser.json).

1. Empty credentials displayed the unauthorized state and retry control.
2. Filling Admin token and clicking 保存并刷新 loaded Products, Orders, Runs, and Providers metrics; provider count was 19.
3. Integrations → Releases opened a readable dialog; the Live option was disabled.
4. Running the harmless Demo action displayed `DEMO`, `succeeded`, `demo: github/releases`, and sample result data.
5. Escape closed the dialog.
6. 清除 emptied the token field and local storage and restored the unauthorized catalog state.
7. Document width did not exceed the 375px viewport. Inspected screenshots showed readable Chinese copy, visible sidebar controls, and contained dialog/results.
8. Console and uncaught page-error output were empty.

Screenshots: [unauthorized](evidence/final-independent-qa-unauthorized.png), [authenticated overview](evidence/final-independent-qa-overview.png), [Releases dialog](evidence/final-independent-qa-dialog.png), [Demo result](evidence/final-independent-qa-demo-result.png), [cleared credentials](evidence/final-independent-qa-cleared.png).

## Scope and cleanup

Only the assigned evidence and this review were written. The existing runtime was reused. No products, orders, games, or files were mutated; HTTP negative Demo calls and the successful browser Demo action can add execution history. No Live provider or cloud operation ran. Fixture credentials and authorization headers are absent from artifacts; the token field was blanked in the rendered DOM before screenshots, and the actual stored credential was removed with 清除 before closing the owned browser. [Ownership and closure](evidence/final-independent-qa-ownership.json).

An initial QA attempt used unsupported selectors and a stale reference; that tooling attempt was corrected and the complete final browser sequence rerun. Its intermediate screenshots were replaced by the successful final captures. This is a bounded independent check; broad route coverage is supplied by the leader's separate final browser evidence.
