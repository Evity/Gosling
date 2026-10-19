# Security review — PASS

## Code Review Summary

**Files Reviewed:** 185-file source manifest, with focused inspection of the auth, Supabase, REST access, payment domain, Stripe gateway, and platform-file persistence paths.
**Total Issues:** 0 blocking security findings

### By Severity

- CRITICAL: 0
- HIGH: 0
- MEDIUM: 0
- LOW: 0

### Recommendation

**APPROVE** for the agreed local learning scope.

## Source binding

- `fullGitHEAD`: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- `worktree_manifest_sha256`: `f94500cb2f2dcc165f13925e051fceb669bb3addd8407ed00c1647882645b4d6`
- Manifest entries: `185`
- Binding evidence: [`evidence/source-binding.json`](evidence/source-binding.json)

The reviewed evidence records the four root Go checks as exit `0` for this exact HEAD and manifest: build, vet, lint, and race/shuffle. The scoped review did not mutate source, start cloud services, open a browser/runtime session, or read environment files.

## Security checks

### Authentication and session handling — PASS

- The REST handler delegates login, session resolution, expiry, bounded storage, ID generation, Demo/Live policy, and remote logout to the application service (`internal/application/platformauth/service.go:70-153`). The transport does not own a session map or provider client (`internal/infrastructure/interfaces/rest/supabase_auth.go:19-46`).
- Session context carries both token and mode through a typed domain context value (`internal/domain/platform/auth.go:17-33`). Middleware injects the resolved mode and token before downstream actions (`internal/infrastructure/interfaces/rest/supabase_auth.go:38-46`), and the Supabase connector rejects a Demo session attempting a Live action before configuration or HTTP (`internal/infrastructure/client/supabaselearning/client.go:89-113`).
- Live `expires_in` values are rejected when non-positive and clamped to 24 hours before conversion to `time.Duration` (`internal/application/platformauth/service.go:81-92`). Exact expiry invalidates a session (`service.go:100-111`). Session storage prunes expired entries and rejects new sessions at 1024 without evicting live entries (`service.go:127-153`). Random ID failure returns a distinct service-unavailable path (`service.go:131-134`, `internal/infrastructure/interfaces/rest/supabase_auth.go:133-142`).
- The response assembler exposes only user metadata, mode, authentication state, and expiry; access and refresh credentials are not serialized (`internal/application/assembler/auth.go:8-14`, `internal/application/dto/auth.go:7-17`). The auth and app-flow evidence covers token-free responses and HttpOnly cookies.
- Logout deletes the local session before calling the remote gateway and always clears the cookie, while a remote failure is surfaced as `502 REMOTE_LOGOUT_FAILED` (`internal/application/platformauth/service.go:114-125`, `internal/infrastructure/interfaces/rest/supabase_auth.go:84-95`).

### Supabase credential and request boundary — PASS

- The shared request path rejects secret keys and JWTs carrying `service_role`, `supabase_admin`, or `postgres` before constructing or sending an upstream request (`internal/infrastructure/client/supabaselearning/client.go:158-171`, `internal/infrastructure/client/supabaselearning/token.go:14-32`). This check covers the configured publishable key, fallback access token, and session token.
- Demo actions return deterministic local results without HTTP; Live actions require a configured safe URL and user/fallback token (`client.go:89-127`, `client.go:131-147`). Public HTTP Supabase URLs are rejected; loopback HTTP is retained for local fixtures.
- Upstream responses are time bounded and capped at 1 MiB, redirects are disabled, and stable error sentinels prevent response-body or credential disclosure (`client.go:63-75`, `client.go:158-196`). Storage paths are constrained under the decoded user subject and traversal is rejected before HTTP (`internal/infrastructure/client/supabaselearning/actions.go:72-157`).

### Access gate and response projection — PASS

The existing `LearningAccess` boundary remains in place and was reviewed as an unchanged security boundary: optional constant-time admin Bearer comparison, Origin validation for writes, and media-type enforcement (`internal/infrastructure/interfaces/rest/learning_access.go:15-40`). The completion evidence covers the gate's rejected-token, rejected-origin, and rejected-media cases. This review does not expand the accepted scope into a new multi-tenant authorization model.

### Payment and webhook handling — PASS

- Stripe checkout is restricted to test keys and validates the checkout URL before returning it (`internal/infrastructure/client/stripelearning/stripe.go:42-66`, `stripe.go:101-112`). Webhook signatures cover the raw body, use HMAC comparison, and require a five-minute timestamp window before event parsing (`stripe.go:115-143`). Live-mode events are rejected (`stripe.go:145-147`).
- Payment event validation occurs before event-ID deduplication and order lookup (`internal/infrastructure/persistence/platformfile/store.go:164-187`). Domain matching then requires Live mode, order, intent, session, amount, and currency agreement (`internal/domain/platform/order.go:59-79`).
- Paid and canceled states are terminal in the domain; canceled or expired orders restore reserved stock once, while paid orders cannot be revived or canceled (`order.go:66-79`, `order.go:48-57`). The store commits order, event receipt, and stock changes under one lock and restores the cloned state if persistence fails (`store.go:168-212`). Idempotent retries avoid a second disk write (`store.go:73-92`, `store.go:133-161`, `internal/infrastructure/persistence/platformfile/payments.go:8-46`).

No injection, token reflection, unsafe credential forwarding, webhook bypass, payment state reactivation, or silent persistence-failure fallback was found in the reviewed delta.

## Limits and watch items

These are explicit scope or proof limits, not blocking findings:

1. Sessions remain single-process in-memory state with a bounded map and a single writer; there is no cross-instance/session-store guarantee.
2. Refresh-token support is intentionally absent. A Live session ends at the upstream access-token expiry or the local 24-hour cap.
3. The measured coverage evidence contains packages below the repository's stated 80% overall and per-layer targets; the root four checks are green, but this review does not convert coverage gaps into a security defect for this narrow refactor.
4. Evidence is local Demo and signed-fixture QA. It does not prove real SaaS/Docker execution, cloud-project policy correctness, production payment behavior, or multi-tenant isolation. ADR 0003 records those boundaries.

## Final status

`PASS / APPROVE / no CRITICAL or HIGH findings`
