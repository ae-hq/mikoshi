-- name: CreateThread :one
insert into threads (id, team_id, asker_id, answerer_id) values ($1, $2, $3, $4) returning *;

-- CreateMessage returns 0 when a message with this ID is already stored.
-- name: CreateMessage :execrows
insert into messages (id, thread_id, sender_id, reply_to, body) values ($1, $2, $3, $4, $5)
on conflict (id) do nothing;

-- name: ListMessages :many
select * from messages where thread_id = $1 order by created_at, id;
