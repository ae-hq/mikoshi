-- name: CreateMachine :one
insert into machines (team_id, user_id, name, token_hash) values ($1, $2, $3, $4) returning *;

-- name: FindActiveMachine :one
select * from machines where token_hash = $1 and revoked_at is null;
