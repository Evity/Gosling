# Security review — PASS

- Verdict: **PASS** for the agreed local learning scope.
- Blockers: **EMPTY**.
- Reviewer: `/root/completion_review`, independent continuation review, 2026-10-08 (Asia/Shanghai).

## SEC-01 correction

This verdict supersedes the pre-fix **FAIL** in [`security-review-before-fix.md`](security-review-before-fix.md) for SEC-01. The common Supabase request function rejects `sb_secret_` credentials and legacy JWT claims with `service_role`, `supabase_admin` or `postgres` roles before constructing/sending HTTP. It checks both the apikey and selected Authorization credential, including server fallback and session tokens.

Fresh `GOTOOLCHAIN=go1.26.4 go test -count=1 -v ./internal/infrastructure/client/supabaselearning` passed nine top-level tests. Its five privileged credential fixtures verify `ErrUnauthorized` and fail if any upstream HTTP request occurs: legacy apikey, secret apikey, legacy fallback token, secret fallback token and privileged session token. The same run covers user JWT headers, record representation, traversal, owner prefix, nullable folders, Demo isolation and rejection of public HTTP Supabase URLs.

## Inspected boundaries

- **Access and live mode:** shared Admin Bearer checks use constant-time hashed comparison; writes check Origin and media type; bodyless DELETE retains access/origin checks. Non-loopback live startup requires an Admin token of at least 16 characters. Product creation, order creation, import, action execution, Checkout and live login enforce live restrictions.
- **Sessions:** random server-side session identifiers, expiry and bounded storage; HttpOnly/SameSite cookies; access tokens and passwords excluded from response DTOs. Fresh four-case REST auth tests passed token-free Demo response, unauthenticated nullable session, failed ID generation and surfaced remote logout failure. Targeted LearningAccess cases also passed.
- **Payments:** only Stripe test keys; HMAC over raw webhook body, constant-time signature comparison and ±5-minute window; reject live events. Store checks order/intent/session/amount/currency, deduplicates event IDs and rolls back in-memory state after persistence failure.
- **Files and results:** local uploads have an 8 MiB limit, constrained filenames, random IDs, private directory/file permissions and attachment/nosniff downloads. Supabase Storage paths remain under the JWT subject and return no fake public links. Frontend execution links allow HTTP(S), use safe external-link attributes, and render provider text through React. Checkout URLs are validated by the Stripe adapter.
- **Upstream output:** bounded response reads, timeouts, redirect controls and stable error projection avoid returning credentials or upstream response bodies. S3/R2 signing and OpenAI message/output-text fixes are present in current source and have retained fixture evidence.

## Limits and watch items

This is a source/fixture verdict for a shared local learning workspace. User JWT authority and ownership enforcement rely on Supabase and the supplied owner-RLS setup. It does not prove real project policies or production deployment security. No real credentials, cloud mutations, remote payments, source edits, dependency changes or runtime interference occurred in this lane. Docker validation remains a separate explicit gap.

Architecture WATCH: concrete Supabase Auth/session orchestration lives in the REST handler; payment transition rules span application and JSON store. Neither is presented as strict DDD compliance, and neither is a security blocker for the accepted scope.

## Source binding

- `fullGitHEAD`: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- `worktree_manifest_sha256`: `241ed7224a4e45c36ccd55bc2f20324bf0ad735cf9afd78f44588850dd6d2f94`
- Binding source: [`evidence/source-binding.json`](evidence/source-binding.json), `head` and `worktree_manifest_sha256` fields; 173 files.
- Fresh verification: all 173 source-manifest file hashes match current files; the manifest hash equals the binding, with zero mismatches. This report does not reuse the pre-fix 51-file approval stamp.
