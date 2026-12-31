-- name: CreateMachine :one
insert into machines (user_id, name, token_hash) values ($1, $2, $3) returning *;

-- name: FindActiveMachine :one
select * from machines where token_hash = $1 and revoked_at is null;
