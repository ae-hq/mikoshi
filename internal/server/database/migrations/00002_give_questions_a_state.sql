-- +goose Up

-- What A2A calls a task. The ID is the one of the message that asks.
create table questions (
  id uuid primary key,
  thread_id uuid not null references threads,
  -- The rules between the states are in internal/protocol.
  state text not null default 'submitted' check (
    state in ('submitted', 'working', 'input_required', 'completed', 'failed', 'rejected', 'canceled')
  ),
  created_at timestamptz not null default now(),
  -- When the state was set.
  updated_at timestamptz not null default now()
);

create index questions_thread_id_created_at_idx on questions (thread_id, created_at, id);

-- Nothing stored a message before this migration. If there is one, it fails
-- instead of losing it, because the new columns have no default value.
alter table messages
  drop column thread_id,
  drop column reply_to,
  drop column body,
  add column question_id uuid not null references questions,
  -- The state that the question entered with this message.
  add column state text not null check (
    state in ('submitted', 'working', 'input_required', 'completed', 'failed', 'rejected', 'canceled')
  ),
  -- The parts of internal/protocol. These two states can come without any.
  add column parts jsonb not null check (
    jsonb_typeof(parts) = 'array' and (parts <> '[]' or state in ('working', 'canceled'))
  ),
  -- Null when the server itself ends a question that nobody answers.
  alter column sender_id drop not null,
  add constraint messages_sender_id_check check (sender_id is not null or state = 'failed');

create index messages_question_id_created_at_idx on messages (question_id, created_at, id);

-- A question never gets two answers.
create unique index messages_final_key on messages (question_id)
  where state in ('completed', 'failed', 'rejected', 'canceled');

-- +goose Down
alter table messages
  drop column question_id,
  drop column state,
  drop column parts,
  alter column sender_id set not null,
  add column thread_id uuid not null references threads,
  add column reply_to uuid unique check (reply_to <> id),
  add column body text not null check (btrim(body) <> ''),
  add unique (thread_id, id),
  add foreign key (thread_id, reply_to) references messages (thread_id, id);

create index messages_thread_id_created_at_idx on messages (thread_id, created_at, id);

drop table questions;
