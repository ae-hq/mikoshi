-- +goose Up
create table users (
  id uuid primary key default uuidv7(),
  username text not null check (btrim(username) <> ''),
  created_at timestamptz not null default now()
);

-- A question names a teammate, so two people can never share a name.
create unique index users_username_key on users (lower(username));

create table teams (
  id uuid primary key default uuidv7(),
  name text not null check (btrim(name) <> '' and char_length(name) <= 80),
  created_at timestamptz not null default now()
);

create table team_members (
  team_id uuid not null references teams,
  user_id uuid not null references users,
  role text not null check (role in ('owner', 'member')),
  joined_at timestamptz not null default now(),
  primary key (team_id, user_id)
);

create index team_members_user_id_idx on team_members (user_id);

-- A machine belongs to a member of a team, and disappears with the membership.
create table machines (
  id uuid primary key default uuidv7(),
  team_id uuid not null,
  user_id uuid not null,
  name text not null check (btrim(name) <> ''),
  -- SHA-256 of the token. The token itself is never stored.
  token_hash bytea not null unique check (octet_length(token_hash) = 32),
  created_at timestamptz not null default now(),
  revoked_at timestamptz,
  foreign key (team_id, user_id) references team_members on delete cascade
);

create index machines_team_id_user_id_idx on machines (team_id, user_id);

-- People stay in their threads after they leave the team, so that the others can
-- still read them. The ID comes from the machine that asks.
create table threads (
  id uuid primary key,
  team_id uuid not null references teams,
  asker_id uuid not null references users,
  answerer_id uuid not null references users,
  created_at timestamptz not null default now(),
  closed_at timestamptz
);

create index threads_team_id_created_at_idx on threads (team_id, created_at desc, id desc);
create index threads_asker_id_idx on threads (asker_id);
create index threads_answerer_id_idx on threads (answerer_id);

-- A message without reply_to is a question, and the others are answers. The ID
-- comes from the sender, so a message that arrives twice is stored once.
create table messages (
  id uuid primary key,
  thread_id uuid not null references threads,
  sender_id uuid not null references users,
  -- Unique, so that a question never gets two answers.
  reply_to uuid unique check (reply_to <> id),
  body text not null check (btrim(body) <> ''),
  created_at timestamptz not null default now(),
  unique (thread_id, id),
  -- An answer stays in the thread of its question.
  foreign key (thread_id, reply_to) references messages (thread_id, id)
);

create index messages_thread_id_created_at_idx on messages (thread_id, created_at, id);
create index messages_sender_id_idx on messages (sender_id);

-- +goose Down
drop table messages;
drop table threads;
drop table machines;
drop table team_members;
drop table teams;
drop table users;
