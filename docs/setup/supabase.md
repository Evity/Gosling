# Supabase learning setup

This setup is intentionally local documentation. It does not connect to or modify a remote project. Run `supabase.sql` in the SQL editor of a project you explicitly choose, after reviewing its policies.

The server reads `SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY`, optional `SUPABASE_ACCESS_TOKEN`, and `SUPABASE_BUCKET` (default `learning-assets`). The publishable key is sent as `apikey`; only a real user JWT is sent as `Authorization: Bearer`. A service role key is not supported.

Storage list paths are always scoped below the authenticated user's folder. An empty path lists `<user-id>/`; a relative path such as `lessons/week1` lists `<user-id>/lessons/week1`. Upload filenames are required and are stored at `<user-id>/<filename>`.

`public.gosling_learning_notes` is exposed through PostgREST with explicit `authenticated` grants and owner-only RLS. Storage is a private bucket. Every object must be under `<user-id>/<filename>` and the storage policies enforce that first path segment.

The connector supports demo actions (`profile`, `list_records`, `create_record`, `list_files`, `upload_text`) with deterministic results. Live record and storage actions require a user JWT from the request session or `SUPABASE_ACCESS_TOKEN`; missing configuration returns a not-configured error. Auth live login uses the password grant and keeps access tokens only in a bounded in-memory server session. Responses never contain access or refresh tokens.

For a first smoke test, use the demo login `learner@example.test` / `demo-password`. Use live mode only after setting the server variables and choosing the remote project yourself.

Auth policy and bounded in-memory sessions live in the application layer; the REST layer owns only JSON/cookies and safe response projection. Live local sessions expire after the smaller of the upstream access-token lifetime (`expires_in`, seconds) and 24 hours. Nonpositive/missing expiry is rejected; refresh is not implemented. A full 1024-session store rejects new login without evicting a valid session.

Logout always invalidates the local session and clears its cookie. `502 REMOTE_LOGOUT_FAILED` means remote revocation was not confirmed, even though local logout completed. Successful Supabase logout also does not invalidate already issued access JWTs before their expiry. See the [official sign-out documentation](https://supabase.com/docs/guides/auth/signout) and [ADR 0003](../architecture/adr/0003-auth-application-and-payment-domain.md).
