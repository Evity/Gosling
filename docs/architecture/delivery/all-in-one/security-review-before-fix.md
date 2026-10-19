# Security review before credential correction

- Verdict: FAIL, SEC-01 privileged Supabase credentials were forwarded without a class restriction.
- Reviewer: /root/final_security_audit, independent architect, 2026-10-03.
- Git HEAD: a16e4fee52cf44cf6a974e605e68f47c8f98249b.
- Reviewed 51-file manifest SHA-256: ab4a6fbc7a1aa45567ef7db71732cb2f0adcee8809ce43a0c572807a974d4acf. This is the pre-fix snapshot, not the final source binding.
- Evidence: internal/infrastructure/client/supabaselearning/client.go selected environment/context access tokens and forwarded them; actions.go relied on owner RLS. docs/setup/supabase.md excludes privileged keys.
- Required correction: reject legacy service_role JWT and sb_secret credentials in both apikey and Authorization before any outbound call.
- Regression failure captured in evidence/supabase-privileged-red.txt. Current regression success will be independently reviewed under a fresh source binding.
- Other inspected admin/origin/file/payment/projection boundaries had no additional blockers for the local learning scope.

Supabase documents service_role and secret keys bypass RLS: [API key guide](https://supabase.com/docs/guides/getting-started/api-keys).
