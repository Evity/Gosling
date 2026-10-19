create table if not exists public.gosling_learning_notes (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null default auth.uid(),
  title text not null,
  body text not null default '',
  created_at timestamptz not null default now()
);

alter table public.gosling_learning_notes enable row level security;
grant select, insert, update, delete on public.gosling_learning_notes to authenticated;

drop policy if exists "learning notes owner select" on public.gosling_learning_notes;
drop policy if exists "learning notes owner insert" on public.gosling_learning_notes;
drop policy if exists "learning notes owner update" on public.gosling_learning_notes;
drop policy if exists "learning notes owner delete" on public.gosling_learning_notes;
create policy "learning notes owner select" on public.gosling_learning_notes for select to authenticated using ((select auth.uid()) = user_id);
create policy "learning notes owner insert" on public.gosling_learning_notes for insert to authenticated with check ((select auth.uid()) = user_id);
create policy "learning notes owner update" on public.gosling_learning_notes for update to authenticated using ((select auth.uid()) = user_id) with check ((select auth.uid()) = user_id);
create policy "learning notes owner delete" on public.gosling_learning_notes for delete to authenticated using ((select auth.uid()) = user_id);

insert into storage.buckets (id, name, public)
values ('learning-assets', 'learning-assets', false)
on conflict (id) do update set public = false;

drop policy if exists "learning assets owner select" on storage.objects;
drop policy if exists "learning assets owner insert" on storage.objects;
drop policy if exists "learning assets owner update" on storage.objects;
drop policy if exists "learning assets owner delete" on storage.objects;
create policy "learning assets owner select" on storage.objects for select to authenticated using (bucket_id = 'learning-assets' and (storage.foldername(name))[1] = (select auth.uid()::text));
create policy "learning assets owner insert" on storage.objects for insert to authenticated with check (bucket_id = 'learning-assets' and (storage.foldername(name))[1] = (select auth.uid()::text));
create policy "learning assets owner update" on storage.objects for update to authenticated using (bucket_id = 'learning-assets' and (storage.foldername(name))[1] = (select auth.uid()::text)) with check (bucket_id = 'learning-assets' and (storage.foldername(name))[1] = (select auth.uid()::text));
create policy "learning assets owner delete" on storage.objects for delete to authenticated using (bucket_id = 'learning-assets' and (storage.foldername(name))[1] = (select auth.uid()::text));
