-- name: CreateThread :one
insert into threads (id, team_id, asker_id, answerer_id) values ($1, $2, $3, $4) returning *;

-- name: IsThreadOfAnotherTeam :one
select exists (select from threads where id = @id and team_id <> @team_id);

-- CreateQuestion returns 0 when a question with this ID is already stored.
-- name: CreateQuestion :execrows
insert into questions (id, thread_id) values ($1, $2)
on conflict (id) do nothing;

-- ChangeQuestionState returns 0 when the question is not in one of the states
-- that it can leave for the new one.
-- name: ChangeQuestionState :execrows
update questions set state = @state, updated_at = now()
where id = @id and state = any(@from_states::text[]);

-- CreateMessage returns 0 when a message with this ID is already stored. Such a
-- message must change nothing, so call it before ChangeQuestionState, in the same
-- transaction. The question refuses the message, and the transaction must be rolled
-- back, when ChangeQuestionState returns 0 or when messages_final_key fails because
-- the question already ended.
-- name: CreateMessage :execrows
insert into messages (id, question_id, sender_id, state, parts) values ($1, $2, $3, $4, $5)
on conflict (id) do nothing;

-- name: ListQuestions :many
select * from questions where thread_id = $1 order by created_at, id;

-- name: ListMessages :many
select messages.* from messages
join questions on questions.id = messages.question_id
where questions.thread_id = $1
order by messages.created_at, messages.id;
