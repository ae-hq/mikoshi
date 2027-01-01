-- name: CreateUser :one
insert into users (username) values ($1) returning *;

-- name: CreateTeam :one
insert into teams (name) values ($1) returning *;

-- name: AddTeamMember :exec
insert into team_members (team_id, user_id, role) values ($1, $2, $3);

-- name: IsTeamMember :one
select exists (select from team_members where team_id = $1 and user_id = $2);

-- name: ListTeams :many
select teams.id, teams.name from teams
join team_members on team_members.team_id = teams.id
where team_members.user_id = $1
order by lower(teams.name), teams.id;

-- name: FindMember :one
select users.id, users.username from users
join team_members on team_members.user_id = users.id
where team_members.team_id = $1 and users.id = $2;

-- name: FindMemberByName :one
select users.id, users.username from users
join team_members on team_members.user_id = users.id
where team_members.team_id = $1 and lower(users.username) = lower(@username);

-- ListTeammates returns the other members of a team.
-- name: ListTeammates :many
select users.id, users.username from users
join team_members on team_members.user_id = users.id
where team_members.team_id = @team_id and users.id <> @person_id
order by lower(users.username);
