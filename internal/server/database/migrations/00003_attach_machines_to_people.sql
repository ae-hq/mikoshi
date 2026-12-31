-- +goose Up

-- A machine serves every team of its owner, and keeps working when they leave one.
-- Dropping the column also drops its index and its foreign key.
alter table machines
  drop column team_id,
  add foreign key (user_id) references users;

create index machines_user_id_idx on machines (user_id);

-- +goose Down

-- Each machine goes back to the first team that its owner joined. The rollback
-- fails if they have none, instead of losing the machine.
alter table machines
  drop constraint machines_user_id_fkey,
  add column team_id uuid;

update machines set team_id = (
  select team_id from team_members
  where team_members.user_id = machines.user_id
  order by joined_at, team_id
  limit 1
);

alter table machines
  alter column team_id set not null,
  add foreign key (team_id, user_id) references team_members on delete cascade;

drop index machines_user_id_idx;
create index machines_team_id_user_id_idx on machines (team_id, user_id);
