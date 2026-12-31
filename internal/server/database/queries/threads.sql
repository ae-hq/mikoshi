-- CreateThread does nothing when a thread already has this ID. FindThread then says
-- whose it is.
-- name: CreateThread :exec
insert into threads (id, team_id, asker_id, answerer_id) values ($1, $2, $3, $4)
on conflict (id) do nothing;

-- FindThread also keeps the thread from being closed until the end of the transaction.
-- name: FindThread :one
select * from threads where id = $1 for share;

-- CreateQuestion returns 0 when a question with this ID is already stored.
-- name: CreateQuestion :execrows
insert into questions (id, thread_id, asker_id, answerer_id, asker_machine_id) values ($1, $2, $3, $4, $5)
on conflict (id) do nothing;

-- LockQuestion makes the other changes of this question wait for the end of the
-- transaction.
-- name: LockQuestion :one
select sqlc.embed(questions), threads.team_id from questions
join threads on threads.id = questions.thread_id
where questions.id = $1
for update of questions;

-- ChangeQuestionState returns 0 when the question is not in one of the states
-- that it can leave for the new one.
-- name: ChangeQuestionState :execrows
update questions set state = @state, updated_at = now()
where id = @id and state = any(@from_states::text[]);

-- ClaimQuestion gives a question to the first machine that takes it. It changes
-- nothing when another one has it.
-- name: ClaimQuestion :exec
update questions set answerer_machine_id = @machine_id::uuid
where id = @id and answerer_id = @answerer_id and answerer_machine_id is null;

-- CreateMessage returns 0 when a message with this ID is already stored. Such a
-- message must change nothing. The date is the one of the clock and not of the start
-- of the transaction, so that the messages of a locked question stay in order.
-- name: CreateMessage :execrows
insert into messages (id, question_id, sender_id, recipient_id, state, parts, created_at)
values ($1, $2, $3, $4, $5, $6, clock_timestamp())
on conflict (id) do nothing;

-- IsKnownMessage tells whether the same detail or update is already stored.
-- name: IsKnownMessage :one
select exists (
  select from messages
  where id = $1 and sender_id = $2 and question_id = $3 and state = $4 and id <> question_id
);

-- NextMessage returns the oldest message that a machine still has to receive. Its
-- owner must be in the team at this moment. A question goes to a machine that takes
-- new ones, then all that follows goes to the same machine. What the one who asks
-- receives goes to the machine that asked. When a question is over, its content is
-- useless, and its cancellation only matters to a machine that took it.
-- name: NextMessage :one
select messages.id, messages.question_id, messages.state, messages.parts,
  questions.thread_id, threads.team_id, asker.username as asker
from messages
join questions on questions.id = messages.question_id
join threads on threads.id = questions.thread_id
join users asker on asker.id = questions.asker_id
join team_members on team_members.team_id = threads.team_id and team_members.user_id = messages.recipient_id
where messages.recipient_id = @person_id and messages.delivered_at is null and (
  (questions.asker_id = @person_id and questions.asker_machine_id = @machine_id)
  or (
    questions.answerer_id = @person_id
    and (questions.answerer_machine_id = @machine_id::uuid or (questions.answerer_machine_id is null and @takes_questions::boolean))
    and case messages.state
      when 'canceled' then questions.answerer_machine_id is not null
      else questions.state in ('submitted', 'working', 'input_required')
    end
  )
)
order by messages.created_at, messages.id
limit 1;

-- SetDelivered only accepts the machine that NextMessage gives the message to.
-- name: SetDelivered :exec
update messages set delivered_at = now() from questions
where messages.id = @id and messages.recipient_id = @person_id and messages.delivered_at is null
  and questions.id = messages.question_id
  and @machine_id::uuid = case messages.recipient_id
    when questions.asker_id then questions.asker_machine_id
    else questions.answerer_machine_id
  end;

-- ExpireQuestions ends some of the questions that were asked before a date, and
-- returns who asked them. Two servers can call it at the same time.
-- name: ExpireQuestions :many
with late as materialized (
  select open.id from questions open
  where open.state in ('submitted', 'working', 'input_required') and open.created_at < @before
  order by open.created_at
  limit 100
  for update skip locked
), expired as (
  update questions set state = 'failed', updated_at = now()
  where id in (select late.id from late)
  returning id, asker_id
)
insert into messages (id, question_id, recipient_id, state, parts, created_at)
select uuidv7(), id, asker_id, 'failed', @reason, clock_timestamp() from expired
returning recipient_id;

-- name: ListQuestions :many
select * from questions where thread_id = $1 order by created_at, id;

-- name: ListMessages :many
select messages.* from messages
join questions on questions.id = messages.question_id
where questions.thread_id = $1
order by messages.created_at, messages.id;

-- FindThreadOf returns a thread of a team to one of its two people, as long as they
-- are in the team, with the state of its last question.
-- name: FindThreadOf :one
select threads.id, teammate.username as teammate, threads.closed_at, (
  select questions.state from questions where questions.thread_id = threads.id
  order by questions.created_at desc, questions.id desc limit 1
)::text as state
from threads
join team_members on team_members.team_id = threads.team_id and team_members.user_id = @person_id
join users teammate on teammate.id = case threads.asker_id
  when @person_id then threads.answerer_id else threads.asker_id
end
where threads.id = @id and threads.team_id = @team_id and @person_id in (threads.asker_id, threads.answerer_id);

-- name: IsInThread :one
select exists (
  select from messages join questions on questions.id = messages.question_id
  where messages.id = @id and questions.thread_id = @thread_id
);

-- ListLastMessages returns the last messages of a thread, the newest first, or the
-- ones before a message. The start of the work on a question says nothing to a reader.
-- name: ListLastMessages :many
select messages.id, messages.question_id, sender.username as sender, messages.state, messages.parts, messages.created_at
from messages
join questions on questions.id = messages.question_id
left join users sender on sender.id = messages.sender_id
where questions.thread_id = @thread_id and messages.state <> 'working' and (
  sqlc.narg(before)::uuid is null or (messages.created_at, messages.id) < (
    select older.created_at, older.id from messages older where older.id = sqlc.narg(before)
  )
)
order by messages.created_at desc, messages.id desc
limit @count;

-- CloseThread returns 0 when FindThreadOf would return nothing. Closing a thread twice
-- changes nothing.
-- name: CloseThread :execrows
update threads set closed_at = coalesce(closed_at, now())
where threads.id = @id and threads.team_id = @team_id and @person_id in (asker_id, answerer_id)
  and exists (select from team_members where team_members.team_id = threads.team_id and team_members.user_id = @person_id);
