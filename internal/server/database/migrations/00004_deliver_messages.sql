-- +goose Up

-- Nothing stored a question before this migration. If there is one, it fails instead
-- of guessing, because the new columns have no default value.
alter table questions
  -- Either person of a thread can ask the other.
  add column asker_id uuid not null references users,
  add column answerer_id uuid not null references users,
  -- The machine that receives the answer.
  add column asker_machine_id uuid not null references machines,
  -- The only machine that can answer: the first that took the question.
  add column answerer_machine_id uuid references machines,
  add constraint questions_people_check check (asker_id <> answerer_id);

-- The questions that can still expire.
create index questions_open_idx on questions (created_at)
  where state in ('submitted', 'working', 'input_required');

alter table messages
  add column recipient_id uuid not null references users,
  -- When a machine of the recipient confirmed it.
  add column delivered_at timestamptz;

create index messages_pending_idx on messages (recipient_id, created_at, id)
  where delivered_at is null;

-- +goose Down
alter table messages
  drop column recipient_id,
  drop column delivered_at;

drop index questions_open_idx;

alter table questions
  drop column asker_id,
  drop column answerer_id,
  drop column asker_machine_id,
  drop column answerer_machine_id;
