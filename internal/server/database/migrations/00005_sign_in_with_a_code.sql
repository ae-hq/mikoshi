-- +goose Up

-- Nothing created a person before this migration. If there is one, it fails instead of
-- guessing their address. The server writes every address in lower case.
alter table users
  add column email text not null unique check (email = lower(email) and email <> '');

-- One code sent to an address, for the browser that asked for it. A day later, the
-- server deletes it.
create table sign_ins (
  id uuid primary key default uuidv7(),
  -- SHA-256 of the secret that only this browser has.
  browser_hash bytea not null unique check (octet_length(browser_hash) = 32),
  email text not null,
  -- Where the request came from, to limit how many codes one network asks for.
  network text not null,
  -- SHA-256 of the secret and the code. The secret is not stored, so nobody can find a
  -- code by trying them all on this hash.
  code_hash bytea not null check (octet_length(code_hash) = 32),
  tries integer not null default 0,
  -- The email service refused the email. Only the limit of the network counts this code.
  failed_at timestamptz,
  created_at timestamptz not null default now(),
  expires_at timestamptz not null,
  -- When the right code came, and when it opened a session.
  verified_at timestamptz,
  used_at timestamptz check (used_at is null or verified_at is not null)
);

create index sign_ins_email_created_at_idx on sign_ins (email, created_at);
create index sign_ins_network_created_at_idx on sign_ins (network, created_at);

create table sessions (
  id uuid primary key default uuidv7(),
  user_id uuid not null references users on delete cascade,
  -- SHA-256 of the cookie. The cookie itself is never stored.
  token_hash bytea not null unique check (octet_length(token_hash) = 32),
  created_at timestamptz not null default now(),
  expires_at timestamptz not null
);

create index sessions_user_id_idx on sessions (user_id);

-- +goose Down
drop table sessions;
drop table sign_ins;
alter table users drop column email;
