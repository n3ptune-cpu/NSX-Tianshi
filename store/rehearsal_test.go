package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Only called inside TestPostgres's disposable peer-authenticated cluster.
func rehearseStorage(t *testing.T, ctx context.Context, owner *Store, dir, user string, run func(string, ...string)) {
	exec := func(t *testing.T, db *Store, sql string) {
		t.Helper()
		if _, err := db.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	open := func(t *testing.T, name string) *Store {
		t.Helper()
		exec(t, owner, "CREATE DATABASE "+name)
		db, err := Open(ctx, dir, user, name)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	for _, version := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("upgrade_v%d", version), func(t *testing.T) {
			db := open(t, fmt.Sprintf("upgrade%d", version))
			defer db.Close()
			exec(t, db, `CREATE SCHEMA tianshi;
    CREATE TABLE tianshi.migrations(version integer PRIMARY KEY, applied timestamptz NOT NULL DEFAULT now());
    INSERT INTO tianshi.migrations(version) VALUES(1);
    CREATE TABLE tianshi.config(singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton), revision bigint NOT NULL CHECK(revision>=0), document jsonb NOT NULL CHECK(jsonb_typeof(document)='object'));
    INSERT INTO tianshi.config(revision,document) VALUES(7,'{"Home":{"Background":"#123456"}}');
    CREATE TABLE tianshi.audit(revision bigint PRIMARY KEY,actor text NOT NULL,changed_at timestamptz NOT NULL DEFAULT now(),action text NOT NULL CHECK(action='config.save'));
    INSERT INTO tianshi.audit(revision,actor,action) VALUES(7,'owner','config.save')`)
			if version >= 2 {
				exec(t, db, historySchema)
				exec(t, db, `INSERT INTO tianshi.outbox(service,sampled,down,attempts) VALUES('sample',now(),true,2);
     INSERT INTO tianshi.alert_state VALUES('sample',now(),true);
     INSERT INTO tianshi.observations VALUES('sample',now(),'down',10)`)
			}
			if version == 3 {
				exec(t, db, routeSchema)
			}
			for range 2 {
				if err := db.Migrate(ctx); err != nil {
					t.Fatal(err)
				}
			}
			cfg, rev, err := db.Load(ctx)
			if err != nil || rev != 7 || cfg.Home.Background != "#123456" {
				t.Fatal("lost configuration", err)
			}
			if version >= 2 {
				var ok bool
				err = db.pool.QueryRow(ctx, `SELECT EXISTS(SELECT FROM tianshi.outbox o JOIN tianshi.alert_state a USING(service,route)
    JOIN tianshi.observations USING(service) WHERE o.route='' AND o.label='' AND attempts=2 AND a.down)`).Scan(&ok)
				if err != nil || !ok {
					t.Fatal("lost private delivery", err)
				}
			}
			exec(t, db, "INSERT INTO tianshi.migrations(version) VALUES(99)")
			if err := db.Migrate(ctx); err == nil || err.Error() != "unsupported schema version" {
				t.Fatal("future schema", err)
			}
		})
	}

	archive := filepath.Join(dir, "fixture.dump")
	run("pg_dump", "-h", dir, "-U", user, "-p", "5432", "-Fc", "-f", archive, "postgres")
	db := open(t, "restored")
	defer db.Close()
	run("pg_restore", "-h", dir, "-U", user, "-p", "5432", "--exit-on-error", "-d", "restored", archive)
	t.Run("restore_and_roles", func(t *testing.T) {
		for _, table := range []string{"config", "audit", "observations", "alert_state", "outbox", "migrations"} {
			digest := func(s *Store) string {
				var result string
				err := s.pool.QueryRow(ctx, "SELECT coalesce(string_agg(to_jsonb(t)::text,',' ORDER BY to_jsonb(t)::text),'') FROM tianshi."+table+" t").Scan(&result)
				if err != nil || result == "" {
					t.Fatal(table, err)
				}
				return result
			}
			if digest(owner) != digest(db) {
				t.Fatal("restore mismatch", table)
			}
		}
		exec(t, db, `CREATE ROLE tianshi_app; CREATE ROLE tianshi_publisher; CREATE ROLE tianshi_notify;
   GRANT USAGE ON SCHEMA tianshi TO tianshi_app,tianshi_publisher,tianshi_notify;
   GRANT SELECT ON tianshi.observations TO tianshi_app;
   GRANT SELECT(attempts) ON tianshi.outbox TO tianshi_app;
   GRANT SELECT,UPDATE(revision,document) ON tianshi.config TO tianshi_app;
   GRANT INSERT(revision,actor,action) ON tianshi.audit TO tianshi_app;
   GRANT SELECT ON tianshi.config TO tianshi_publisher;
   GRANT SELECT,INSERT,DELETE ON tianshi.observations TO tianshi_publisher;
   GRANT SELECT,INSERT,UPDATE ON tianshi.alert_state TO tianshi_publisher;
   GRANT INSERT ON tianshi.outbox TO tianshi_publisher;
   GRANT SELECT ON tianshi.public_routes TO tianshi_notify;
   GRANT SELECT,DELETE,UPDATE(attempts,retry_at) ON tianshi.outbox TO tianshi_notify;`)
		role := func(name string) *Store {
			cfg := db.pool.Config()
			cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
				_, err := conn.Exec(ctx, "SET ROLE "+name)
				return err
			}
			pool, err := pgxpool.NewWithConfig(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(pool.Close)
			return &Store{pool: pool}
		}
		app, publisher, notify := role("tianshi_app"), role("tianshi_publisher"), role("tianshi_notify")
		denied := func(s *Store, sql string) {
			t.Helper()
			_, err := s.pool.Exec(ctx, sql)
			var e *pgconn.PgError
			if !errors.As(err, &e) || e.Code != "42501" {
				t.Fatalf("expected permission denial for %s: %v", sql, err)
			}
		}
		for _, s := range []*Store{app, publisher, notify} {
			denied(s, "DELETE FROM tianshi.audit WHERE false")
			denied(s, "CREATE TABLE tianshi.unauthorized(id int)")
		}
		denied(app, "SELECT service FROM tianshi.outbox")
		denied(app, "DELETE FROM tianshi.observations WHERE false")
		denied(publisher, "UPDATE tianshi.config SET revision=0 WHERE false")
		denied(publisher, "SELECT * FROM tianshi.outbox")
		for _, table := range []string{"config", "observations", "audit"} {
			denied(notify, "SELECT * FROM tianshi."+table)
		}
		denied(notify, "UPDATE tianshi.outbox SET label='' WHERE false")
		cfg, rev, err := app.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = app.Save(ctx, cfg, rev, "fixture"); err != nil {
			t.Fatal(err)
		}
		exec(t, app, "SELECT attempts FROM tianshi.outbox")
		exec(t, notify, "SELECT * FROM tianshi.public_routes")
		exec(t, db, "TRUNCATE tianshi.outbox,tianshi.alert_state,tianshi.observations")
		now := time.Now().UTC()
		cfg, _, err = publisher.Load(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = publisher.Record(ctx, cfg, []Observation{{"test", now, "down", 23}}, now); err != nil {
			t.Fatal(err)
		}
		if err = publisher.Prune(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err = app.homeUptime(ctx, now); err != nil {
			t.Fatal(err)
		}
		sent := 0
		send := func(context.Context, Alert) error { sent++; return nil }
		for range 2 {
			claimed, err := notify.DeliverRouted(ctx, send, map[string]func(context.Context, Alert) error{"default": send})
			if err != nil || !claimed {
				t.Fatal("restricted delivery", err)
			}
		}
		if err = app.save(ctx, cfg, rev+1, "fixture", "event.delete:example"); err != nil {
			t.Fatal(err)
		}
		var action string
		if err = db.pool.QueryRow(ctx, "SELECT action FROM tianshi.audit WHERE revision=$1", rev+2).Scan(&action); err != nil || action != "event.delete:example" {
			t.Fatal(action, err)
		}
		if sent != 2 {
			t.Fatal("delivery count", sent)
		}
	})
}
