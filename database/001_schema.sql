-- =============================================================================
-- MONIQ · Esquema de base de datos (Supabase / PostgreSQL 15+)
-- Ejecutar completo en: Supabase Dashboard → SQL Editor → New query → Run.
-- Es IDEMPOTENTE: puede ejecutarse más de una vez sin romper nada.
-- La API (Go) se conecta con el rol `postgres` y es la única puerta de acceso;
-- RLS queda ACTIVADO sin políticas para que la clave `anon` no acceda a nada.
-- =============================================================================

create extension if not exists pgcrypto;   -- gen_random_uuid()

-- ----------------------------------------------------------------------------
-- Tipos enumerados
-- ----------------------------------------------------------------------------
do $$ begin
  create type public.movement_type as enum ('INGRESO', 'EGRESO');
exception when duplicate_object then null; end $$;

do $$ begin
  create type public.entity_status as enum ('ACTIVO', 'INACTIVO');
exception when duplicate_object then null; end $$;

do $$ begin
  create type public.theme_mode as enum ('light', 'dark', 'system');
exception when duplicate_object then null; end $$;

do $$ begin
  create type public.accent_key as enum ('azul', 'bosque', 'violeta', 'cobre');
exception when duplicate_object then null; end $$;

do $$ begin
  create type public.currency_code as enum ('PEN', 'USD', 'EUR');
exception when duplicate_object then null; end $$;

do $$ begin
  create type public.period_key as enum ('month', 'quarter', 'semester', 'year');
exception when duplicate_object then null; end $$;

-- ----------------------------------------------------------------------------
-- Utilidad: updated_at automático
-- ----------------------------------------------------------------------------
create or replace function public.set_updated_at()
returns trigger language plpgsql as $$
begin
  new.updated_at := now();
  return new;
end $$;

-- ----------------------------------------------------------------------------
-- users
-- ----------------------------------------------------------------------------
create table if not exists public.users (
  id             uuid primary key default gen_random_uuid(),
  name           text        not null check (char_length(btrim(name)) between 2 and 60),
  email          text        not null check (email = lower(btrim(email)) and char_length(email) between 5 and 254),
  password_hash  text        not null,
  token_version  integer     not null default 0,      -- se incrementa al cambiar/restablecer contraseña
  is_demo        boolean     not null default false,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);
create unique index if not exists users_email_key on public.users (email);

-- Acceso con Google: la contraseña pasa a ser opcional y se guarda el identificador estable de Google (sub).
alter table public.users alter column password_hash drop not null;
alter table public.users add column if not exists google_sub text;
alter table public.users add column if not exists avatar_url text;
create unique index if not exists users_google_sub_key on public.users (google_sub) where google_sub is not null;
drop trigger if exists trg_users_updated on public.users;
create trigger trg_users_updated before update on public.users
  for each row execute function public.set_updated_at();

-- ----------------------------------------------------------------------------
-- password_resets · códigos de recuperación (se guarda solo el hash)
-- ----------------------------------------------------------------------------
create table if not exists public.password_resets (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid        not null references public.users (id) on delete cascade,
  code_hash   text        not null,
  attempts    smallint    not null default 0,
  expires_at  timestamptz not null,
  used_at     timestamptz,
  created_at  timestamptz not null default now()
);
create index if not exists password_resets_user_idx on public.password_resets (user_id, created_at desc);

-- ----------------------------------------------------------------------------
-- user_settings · 1 fila por usuario
-- ----------------------------------------------------------------------------
create table if not exists public.user_settings (
  user_id            uuid primary key references public.users (id) on delete cascade,
  theme              public.theme_mode    not null default 'light',
  accent             public.accent_key    not null default 'azul',
  currency           public.currency_code not null default 'PEN',
  compact_numbers    boolean              not null default false,
  default_period     public.period_key    not null default 'month',
  sidebar_collapsed  boolean              not null default false,
  updated_at         timestamptz          not null default now()
);
-- Actualiza instalaciones previas que ya tenían la tabla sin la columna de acento
alter table public.user_settings add column if not exists accent public.accent_key not null default 'azul';
drop trigger if exists trg_settings_updated on public.user_settings;
create trigger trg_settings_updated before update on public.user_settings
  for each row execute function public.set_updated_at();

-- ----------------------------------------------------------------------------
-- categories
-- ----------------------------------------------------------------------------
create table if not exists public.categories (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid                 not null references public.users (id) on delete cascade,
  name        text                 not null check (char_length(btrim(name)) between 1 and 60),
  type        public.movement_type not null,
  color       text                 not null check (color ~* '^#[0-9a-f]{6}$'),
  icon        text                 not null check (char_length(icon) between 1 and 40),
  status      public.entity_status not null default 'ACTIVO',
  deleted_at  timestamptz,
  created_at  timestamptz          not null default now(),
  updated_at  timestamptz          not null default now(),
  unique (id, user_id)                                   -- destino de FKs compuestas
);
-- Nombre único por usuario entre categorías vigentes (sin distinguir mayúsculas/espacios)
create unique index if not exists categories_user_name_live_key
  on public.categories (user_id, lower(btrim(name))) where deleted_at is null;
create index if not exists categories_user_idx on public.categories (user_id);
drop trigger if exists trg_categories_updated on public.categories;
create trigger trg_categories_updated before update on public.categories
  for each row execute function public.set_updated_at();

-- ----------------------------------------------------------------------------
-- concepts
-- ----------------------------------------------------------------------------
create table if not exists public.concepts (
  id           uuid primary key default gen_random_uuid(),
  user_id      uuid                 not null references public.users (id) on delete cascade,
  category_id  uuid                 not null,
  name         text                 not null check (char_length(btrim(name)) between 1 and 80),
  base_amount  numeric(14,2)        not null default 0 check (base_amount >= 0),
  status       public.entity_status not null default 'ACTIVO',
  deleted_at   timestamptz,
  created_at   timestamptz          not null default now(),
  updated_at   timestamptz          not null default now(),
  unique (id, user_id),
  foreign key (category_id, user_id) references public.categories (id, user_id) on delete cascade
);
create unique index if not exists concepts_cat_name_live_key
  on public.concepts (category_id, lower(btrim(name))) where deleted_at is null;
create index if not exists concepts_user_idx     on public.concepts (user_id);
create index if not exists concepts_category_idx on public.concepts (category_id);
drop trigger if exists trg_concepts_updated on public.concepts;
create trigger trg_concepts_updated before update on public.concepts
  for each row execute function public.set_updated_at();

-- ----------------------------------------------------------------------------
-- transactions (movimientos)
-- ----------------------------------------------------------------------------
create table if not exists public.transactions (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid          not null references public.users (id) on delete cascade,
  concept_id  uuid          not null,
  amount      numeric(14,2) not null check (amount > 0),
  date        date          not null,
  note        text          not null default '' check (char_length(note) <= 500),
  deleted_at  timestamptz,
  created_at  timestamptz   not null default now(),
  updated_at  timestamptz   not null default now(),
  unique (id, user_id),
  foreign key (concept_id, user_id) references public.concepts (id, user_id) on delete cascade
);
create index if not exists transactions_user_date_idx on public.transactions (user_id, date desc, created_at desc);
create index if not exists transactions_concept_idx   on public.transactions (concept_id);
create index if not exists transactions_user_live_idx on public.transactions (user_id, date desc) where deleted_at is null;
drop trigger if exists trg_transactions_updated on public.transactions;
create trigger trg_transactions_updated before update on public.transactions
  for each row execute function public.set_updated_at();

-- ----------------------------------------------------------------------------
-- budgets (límite mensual por categoría de EGRESO)
-- ----------------------------------------------------------------------------
create table if not exists public.budgets (
  id           uuid primary key default gen_random_uuid(),
  user_id      uuid          not null references public.users (id) on delete cascade,
  category_id  uuid          not null,
  monthly_limit numeric(14,2) not null check (monthly_limit > 0),
  deleted_at   timestamptz,
  created_at   timestamptz   not null default now(),
  updated_at   timestamptz   not null default now(),
  unique (id, user_id),
  foreign key (category_id, user_id) references public.categories (id, user_id) on delete cascade
);
create unique index if not exists budgets_category_live_key
  on public.budgets (category_id) where deleted_at is null;
create index if not exists budgets_user_idx on public.budgets (user_id);
drop trigger if exists trg_budgets_updated on public.budgets;
create trigger trg_budgets_updated before update on public.budgets
  for each row execute function public.set_updated_at();

-- Regla: solo categorías de EGRESO pueden tener presupuesto
create or replace function public.budgets_require_expense_category()
returns trigger language plpgsql as $$
declare t public.movement_type;
begin
  select type into t from public.categories where id = new.category_id and user_id = new.user_id;
  if t is distinct from 'EGRESO' then
    raise exception 'Solo las categorías de egresos admiten presupuesto' using errcode = '23514';
  end if;
  return new;
end $$;
drop trigger if exists trg_budgets_expense_only on public.budgets;
create trigger trg_budgets_expense_only before insert or update of category_id on public.budgets
  for each row execute function public.budgets_require_expense_category();

-- Regla: no cambiar el tipo de una categoría que tiene conceptos vigentes
create or replace function public.categories_lock_type()
returns trigger language plpgsql as $$
begin
  if new.type is distinct from old.type
     and exists (select 1 from public.concepts where category_id = old.id and deleted_at is null) then
    raise exception 'No puedes cambiar el tipo de una categoría que ya tiene conceptos' using errcode = '23514';
  end if;
  return new;
end $$;
drop trigger if exists trg_categories_lock_type on public.categories;
create trigger trg_categories_lock_type before update of type on public.categories
  for each row execute function public.categories_lock_type();

-- ----------------------------------------------------------------------------
-- Seguridad: RLS activado SIN políticas (deniega a anon/authenticated).
-- El rol `postgres` usado por la API ignora RLS.
-- ----------------------------------------------------------------------------
alter table public.users           enable row level security;
alter table public.password_resets enable row level security;
alter table public.user_settings   enable row level security;
alter table public.categories      enable row level security;
alter table public.concepts        enable row level security;
alter table public.transactions    enable row level security;
alter table public.budgets         enable row level security;

do $$
declare r text;
begin
  foreach r in array array['anon', 'authenticated'] loop
    if exists (select 1 from pg_roles where rolname = r) then
      execute format('revoke all on all tables    in schema public from %I', r);
      execute format('revoke all on all sequences in schema public from %I', r);
      execute format('revoke all on all functions in schema public from %I', r);
      execute format('alter default privileges in schema public revoke all on tables    from %I', r);
      execute format('alter default privileges in schema public revoke all on functions from %I', r);
    end if;
  end loop;
end $$;

-- ----------------------------------------------------------------------------
-- Verificación rápida (debe devolver 7 filas con rowsecurity = true)
-- ----------------------------------------------------------------------------
-- select tablename, rowsecurity from pg_tables where schemaname = 'public' order by 1;
