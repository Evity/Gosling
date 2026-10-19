# Independent final QA plan — 2026-10-04

Written before this lane executes requests or opens its browser. Frozen source: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`; manifest `241ed7224a4e45c36ccd55bc2f20324bf0ad735cf9afd78f44588850dd6d2f94` (173 source files). Scope: local public API 19084 and protected Live-disabled API 19085. Only browser session `gosling-independent-qa-oct4` is owned. No games/products/orders, real services, cloud writes, root browser, or root temporary files will be mutated. One protected Demo integration run is authorized for visible-result verification.

## Initial 15 scenarios

| ID | Surface | Expected result |
|---|---|---|
| P0-01 | HTTP | Public health returns 200 and healthy learning runtime |
| P0-02 | HTTP | Public metadata returns 200 without fixture auth; no credential disclosure |
| P0-03 | HTTP | Protected catalog without authorization returns 401 |
| P0-04 | HTTP | Protected catalog with fixture bearer returns 200 |
| P0-05 | HTTP | Protected metadata reports allow_live=false and admin requirement |
| P0-06 | HTTP | Protected live GitHub releases request returns 403 live_disabled |
| P1-01 | HTTP | Public integrations catalog contains 19 providers |
| P1-02 | HTTP | Protected overview with fixture bearer returns schema-valid summary |
| P1-03 | HTTP | Protected files with fixture bearer returns valid list |
| P1-04 | HTTP | Current static entry returns 200, no-store, and matches built index bytes |
| P1-05 | HTTP | Future If-Modified-Since still returns current entry as 200 |
| P1-06 | Browser 375px | Protected overview shows readable unauthorized state without token |
| P1-07 | Browser 375px | Save fixture Admin token and refresh displays overview metrics |
| P1-08 | Browser 375px | Integrations Releases dialog disables Live; Demo action displays result items |
| P1-09 | Browser 375px | Escape closes Demo result dialog |

## Five additional boundary scenarios

| ID | Surface | Expected result |
|---|---|---|
| A-01 | HTTP/auth boundary | Wrong bearer returns 401 without protected data |
| A-02 | HTTP/provider boundary | Unknown provider yields structured 4xx |
| A-03 | HTTP/JSON boundary | Malformed JSON yields structured 400 |
| A-04 | HTTP/action boundary | Unknown known-provider action yields structured 4xx |
| A-05 | Browser/credential boundary | Clear token removes field and stored value, returns unauthorized; no uncaught page errors or mobile page overflow |
