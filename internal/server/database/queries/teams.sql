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
