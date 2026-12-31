package database

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"

	"github.com/madaagain/mikoshi/internal/server/database/databasetest"
	"github.com/madaagain/mikoshi/internal/server/database/store"
)

// migrateTo gives a database with the first migrations only, and the provider that
// applies the next ones.
func migrateTo(t *testing.T, version int64) (*goose.Provider, *pgx.Conn) {
	t.Helper()
	address := databasetest.New(t)
	provider, err := newProvider(address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := provider.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := provider.UpTo(t.Context(), version); err != nil {
		t.Fatal(err)
	}
	return provider, connect(t, address)
}

// The new tables cannot hold a message of the old ones.
func TestTheMigrationNeverLosesAMessage(t *testing.T) {
	provider, conn := migrateTo(t, 1)
	if _, err := conn.Exec(t.Context(), `
		with person as (insert into users (username) values ('alice') returning id),
		team as (insert into teams (name) values ('Payments') returning id),
		thread as (insert into threads (id, team_id, asker_id, answerer_id)
			select uuidv7(), team.id, person.id, person.id from team, person returning id)
		insert into messages (id, thread_id, sender_id, body)
			select uuidv7(), thread.id, person.id, 'Why?' from thread, person`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err == nil {
		t.Error("Up() succeeded, want it to stop")
	}
	var body string
	if err := conn.QueryRow(t.Context(), "select body from messages").Scan(&body); err != nil || body != "Why?" {
		t.Errorf("message = %q, %v, want it untouched", body, err)
	}
}

// lines runs a query that returns one text per row.
func lines(t *testing.T, conn *pgx.Conn, sql string) []string {
	t.Helper()
	rows, err := conn.Query(t.Context(), sql)
	if err != nil {
		t.Fatal(err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// describe lists the columns, the constraints and the indexes, without the order
// of the columns.
func describe(t *testing.T, conn *pgx.Conn) []string {
	t.Helper()
	return lines(t, conn, `
		select format('column %s.%s %s %s %s', table_name, column_name, data_type, is_nullable, column_default)
			from information_schema.columns where table_schema = 'public'
		union all select format('constraint %s %s %s', conrelid::regclass, conname, pg_get_constraintdef(oid))
			from pg_constraint where connamespace = 'public'::regnamespace
		union all select 'index ' || indexdef from pg_indexes where schemaname = 'public'
		order by 1`)
}

func TestTheRollbackRestoresTheSchema(t *testing.T) {
	provider, conn := migrateTo(t, 2)
	before := describe(t, conn)
	var after []string
	for round := range 3 {
		if _, err := provider.UpTo(t.Context(), 3); err != nil {
			t.Fatal(err)
		}
		if got := describe(t, conn); round == 0 {
			after = got
		} else if !reflect.DeepEqual(got, after) {
			t.Errorf("schema after migration %d = %q, want %q", round+1, got, after)
		}
		if _, err := provider.DownTo(t.Context(), 2); err != nil {
			t.Fatal(err)
		}
		if got := describe(t, conn); !reflect.DeepEqual(got, before) {
			t.Errorf("schema after rollback %d = %q, want %q", round+1, got, before)
		}
	}
}

// oddData has two teams joined at the same time, several machines for a person,
// revoked ones, someone in no team, and a thread with a question and its message.
const oddData = `
	insert into users (id, username) values
		('00000000-0000-0000-0000-00000000000a', 'alice'),
		('00000000-0000-0000-0000-00000000000b', 'bob'),
		('00000000-0000-0000-0000-00000000000c', 'carol');
	insert into teams (id, name) values
		('00000000-0000-0000-0000-000000000001', 'Payments'),
		('00000000-0000-0000-0000-000000000002', 'Search'),
		('00000000-0000-0000-0000-000000000003', 'Empty');
	insert into team_members (team_id, user_id, role, joined_at) values
		('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-00000000000a', 'owner', '2026-01-01'),
		('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-00000000000a', 'member', '2026-01-01'),
		('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-00000000000b', 'owner', '2026-03-01'),
		('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-00000000000b', 'member', '2026-02-01');
	insert into machines (team_id, user_id, name, token_hash, revoked_at) values
		('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-00000000000a', 'laptop', sha256('a1'), null),
		('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-00000000000a', 'laptop', sha256('a2'), null),
		('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-00000000000a', 'old', sha256('a3'), '2026-02-01'),
		('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-00000000000b', 'desk', sha256('b1'), '2026-04-01');
	insert into threads (id, team_id, asker_id, answerer_id) values
		('00000000-0000-0000-0000-0000000000f1', '00000000-0000-0000-0000-000000000002',
			'00000000-0000-0000-0000-00000000000c', '00000000-0000-0000-0000-00000000000a');
	insert into questions (id, thread_id) values
		('00000000-0000-0000-0000-0000000000f2', '00000000-0000-0000-0000-0000000000f1');
	insert into messages (id, question_id, sender_id, state, parts) values
		('00000000-0000-0000-0000-0000000000f2', '00000000-0000-0000-0000-0000000000f2',
			'00000000-0000-0000-0000-00000000000c', 'submitted', '[{"text":"Why?"}]');`

// content lists every row, without the team of the machines.
func content(t *testing.T, conn *pgx.Conn) []string {
	t.Helper()
	return lines(t, conn, `
		select 'machine ' || (to_jsonb(machines) - 'team_id')::text from machines
		union all select 'user ' || to_jsonb(users)::text from users
		union all select 'team ' || to_jsonb(teams)::text from teams
		union all select 'member ' || to_jsonb(team_members)::text from team_members
		union all select 'thread ' || to_jsonb(threads)::text from threads
		union all select 'question ' || to_jsonb(questions)::text from questions
		union all select 'message ' || to_jsonb(messages)::text from messages
		order by 1`)
}

func TestTheMoveOfMachinesKeepsOddData(t *testing.T) {
	provider, conn := migrateTo(t, 2)
	if _, err := conn.Exec(t.Context(), oddData); err != nil {
		t.Fatal(err)
	}
	before := content(t, conn)
	if _, err := provider.UpTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	if got := content(t, conn); !reflect.DeepEqual(got, before) {
		t.Errorf("rows after the migration = %q, want %q", got, before)
	}
	queries := store.New(conn)
	for token, active := range map[string]bool{"a1": true, "a2": true, "a3": false, "b1": false} {
		_, err := queries.FindActiveMachine(t.Context(), hash(token))
		if active && err != nil || !active && !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("machine %s: error = %v, want active = %t", token, err, active)
		}
	}

	if _, err := provider.DownTo(t.Context(), 2); err != nil {
		t.Fatal(err)
	}
	if got := content(t, conn); !reflect.DeepEqual(got, before) {
		t.Errorf("rows after the rollback = %q, want %q", got, before)
	}
	// Alice joined both teams at once, and the ID decides. Bob joined Search first.
	want := []string{"desk Search", "laptop Payments", "laptop Payments", "old Payments"}
	if got := lines(t, conn, `select machines.name || ' ' || teams.name from machines
		join teams on teams.id = team_id order by 1`); !reflect.DeepEqual(got, want) {
		t.Errorf("teams of the machines = %q, want %q", got, want)
	}
	// The old rule is back: a machine disappears with the membership.
	if _, err := conn.Exec(t.Context(), `delete from team_members
		where team_id = '00000000-0000-0000-0000-000000000001'`); err != nil {
		t.Fatal(err)
	}
	if got := lines(t, conn, "select name from machines"); !reflect.DeepEqual(got, []string{"desk"}) {
		t.Errorf("machines = %q, want the one of bob in Search", got)
	}
}

// A person who left every team blocks the rollback, even with a revoked machine
// only. The database must stay as it was, and the rollback must work once fixed.
func TestARefusedRollbackChangesNothing(t *testing.T) {
	provider, conn := migrateTo(t, 2)
	if _, err := conn.Exec(t.Context(), oddData); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), `delete from team_members
		where user_id = '00000000-0000-0000-0000-00000000000b'`); err != nil {
		t.Fatal(err)
	}
	schema, rows := describe(t, conn), content(t, conn)
	for range 2 { // A lock left by the first failure would block the second.
		if _, err := provider.DownTo(t.Context(), 2); err == nil {
			t.Fatal("DownTo(2) succeeded, want it to stop")
		}
	}
	if got := describe(t, conn); !reflect.DeepEqual(got, schema) {
		t.Errorf("schema = %q, want %q", got, schema)
	}
	if got := content(t, conn); !reflect.DeepEqual(got, rows) {
		t.Errorf("rows = %q, want %q", got, rows)
	}
	if version, err := provider.GetDBVersion(t.Context()); err != nil || version != 3 {
		t.Errorf("version = %d, %v, want 3", version, err)
	}
	if _, err := conn.Exec(t.Context(), `insert into team_members (team_id, user_id, role) values
		('00000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-00000000000b', 'member')`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 2); err != nil {
		t.Errorf("DownTo(2) once everybody has a team = %v, want nil", err)
	}
}

func TestTheRollbackOfTheDeliveries(t *testing.T) {
	provider, conn := migrateTo(t, 3)
	before := describe(t, conn)
	if _, err := provider.UpTo(t.Context(), 4); err != nil {
		t.Fatal(err)
	}
	after := describe(t, conn)
	if _, err := provider.DownTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	if got := describe(t, conn); !reflect.DeepEqual(got, before) {
		t.Errorf("schema after the rollback = %q, want %q", got, before)
	}
	if _, err := provider.UpTo(t.Context(), 4); err != nil {
		t.Fatal(err)
	}
	if got := describe(t, conn); !reflect.DeepEqual(got, after) {
		t.Errorf("schema after the second migration = %q, want %q", got, after)
	}
	// With a question, the rollback works, and the next migration stops without a loss.
	if _, err := conn.Exec(t.Context(), `
		with person as (insert into users (username) values ('alice'), ('bob') returning id),
		team as (insert into teams (name) values ('Payments') returning id),
		machine as (insert into machines (user_id, name, token_hash) select min(id::text)::uuid, 'laptop', sha256('a') from person returning id),
		thread as (insert into threads (id, team_id, asker_id, answerer_id)
			select uuidv7(), team.id, min(person.id::text)::uuid, max(person.id::text)::uuid from team, person group by team.id returning *),
		question as (insert into questions (id, thread_id, asker_id, answerer_id, asker_machine_id)
			select uuidv7(), thread.id, asker_id, answerer_id, machine.id from thread, machine returning *)
		insert into messages (id, question_id, sender_id, recipient_id, state, parts)
			select id, id, asker_id, answerer_id, 'submitted', '[{"text":"Why?"}]' from question`); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	rows := content(t, conn)
	if _, err := provider.UpTo(t.Context(), 4); err == nil {
		t.Error("UpTo(4) succeeded, want it to stop instead of guessing who asked")
	}
	if got := content(t, conn); !reflect.DeepEqual(got, rows) || len(got) == 0 {
		t.Errorf("rows = %q, want %q", got, rows)
	}
	if got := describe(t, conn); !reflect.DeepEqual(got, before) {
		t.Errorf("schema after a migration that stopped = %q, want %q", got, before)
	}
}
