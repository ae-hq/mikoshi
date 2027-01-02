-- name: CreateUser :one
insert into users (username, email) values ($1, $2) returning *;

-- name: FindUserByEmail :one
select * from users where email = $1;

-- LockAddress makes what concerns an address happen one at a time, until the end of the
-- transaction. To lock both, take the address first, then the network.
-- name: LockAddress :exec
select pg_advisory_xact_lock(1, hashtext(@email));

-- name: LockNetwork :exec
select pg_advisory_xact_lock(2, hashtext(@network));

-- name: CountSignIns :one
select
  count(*) filter (where email = @email and failed_at is null) as to_address,
  count(*) filter (where network = @network) as from_network
from sign_ins
where created_at > now() - make_interval(secs => @seconds)
  and (email = @email or network = @network);

-- name: CreateSignIn :exec
insert into sign_ins (browser_hash, email, network, code_hash, expires_at)
values (@browser_hash, @email, @network, @code_hash, now() + make_interval(secs => @seconds));

-- name: FailSignIn :exec
update sign_ins set failed_at = now() where browser_hash = $1;

-- TryCode counts a try and checks the code in one step, so that tries at the same time
-- cannot go over the limit, nor use a code twice.
-- name: TryCode :one
update sign_ins set
  tries = tries + 1,
  verified_at = case when code_hash = @code_hash then now() end,
  expires_at = case when code_hash = @code_hash then now() + make_interval(secs => @seconds) else expires_at end
where browser_hash = @browser_hash and verified_at is null and expires_at > now() and tries < @max_tries
returning email, (verified_at is not null)::boolean as verified;

-- name: LockVerifiedSignIn :one
select email from sign_ins
where browser_hash = $1 and verified_at is not null and used_at is null and expires_at > now()
for update;

-- name: UseSignIn :exec
update sign_ins set used_at = now() where browser_hash = $1;

-- name: CreateSession :exec
insert into sessions (user_id, token_hash, expires_at)
values (@user_id, @token_hash, now() + make_interval(secs => @seconds));

-- name: FindSession :one
select users.* from users
join sessions on sessions.user_id = users.id
where sessions.token_hash = $1 and sessions.expires_at > now();

-- name: DeleteSession :exec
delete from sessions where token_hash = $1;

-- name: DeleteExpiredSessions :exec
delete from sessions where expires_at <= now();

-- name: DeleteOldSignIns :exec
delete from sign_ins where created_at < now() - interval '1 day';
