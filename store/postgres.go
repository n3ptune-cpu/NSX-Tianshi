package store

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrConflict = errors.New("configuration was changed by another editor")

type Store struct {
	PageRules []PageRule
	pool      *pgxpool.Pool
	limits    deliveryLimits
}

func Open(ctx context.Context, socket, role, database string) (*Store, error) {
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket || strings.ContainsAny(socket, ", \t\n'\\") || !identifier.MatchString(role) || !identifier.MatchString(database) {
		return nil, ErrInvalid
	}
	cfg, err := pgxpool.ParseConfig("host=" + socket + " port=5432 sslmode=disable user=" + role + " dbname=" + database + " connect_timeout=3")
	if err != nil {
		return nil, err
	}
	cc := cfg.ConnConfig
	cc.Host = socket
	cc.User = role
	cc.Database = database
	cc.Password = ""
	cc.Fallbacks = nil
	cc.TLSConfig = nil
	cc.RuntimeParams = map[string]string{"search_path": "pg_catalog", "timezone": "UTC", "statement_timeout": "5000", "lock_timeout": "2000"}
	path := filepath.Join(socket, ".s.PGSQL.5432")
	cc.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "unix" || addr != path {
			return nil, ErrInvalid
		}
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", path)
	}
	cfg.MaxConns = 4
	cfg.MinConns = 0
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}
func (s *Store) Close() { s.pool.Close() }

// Migrate runs under a separate owner role, never the web service account.
func (s *Store) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(19471218)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS tianshi;
 REVOKE ALL ON SCHEMA tianshi FROM PUBLIC;
 CREATE TABLE IF NOT EXISTS tianshi.migrations(version integer PRIMARY KEY, applied timestamptz NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		var v int
		if err := tx.QueryRow(ctx, "SELECT coalesce(max(version),0) FROM tianshi.migrations").Scan(&v); err != nil {
			return err
		}
		if v == 4 {
			return nil
		}
		if v >= 1 && v <= 3 {
			if v == 1 {
				if _, err := tx.Exec(ctx, historySchema); err != nil {
					return err
				}
			}
			if v <= 2 {
				if _, err := tx.Exec(ctx, routeSchema); err != nil {
					return err
				}
			}
			_, err := tx.Exec(ctx, auditSchema)
			return err
		}
		if v != 0 {
			return errors.New("unsupported schema version")
		}
		_, err := tx.Exec(ctx, `CREATE TABLE tianshi.config (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 revision bigint NOT NULL CHECK (revision>=0),
 document jsonb NOT NULL CHECK(jsonb_typeof(document)='object'));
 INSERT INTO tianshi.config(revision,document) VALUES(0,'{}');
 CREATE TABLE tianshi.audit (
 revision bigint PRIMARY KEY, actor text NOT NULL,
 changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 action text NOT NULL CHECK(action='config.save'));
 INSERT INTO tianshi.migrations(version) VALUES(1)`)
		if err == nil {
			_, err = tx.Exec(ctx, historySchema+";"+routeSchema+";"+auditSchema)
		}
		return err
	})
}
func (s *Store) Load(ctx context.Context) (Config, int64, error) {
	var c Config
	var rev int64
	var doc []byte
	err := s.pool.QueryRow(ctx, "SELECT document, revision FROM tianshi.config WHERE singleton").Scan(&doc, &rev)
	if err != nil {
		return Config{}, 0, err
	}
	if json.Unmarshal(doc, &c) != nil || c.Validate() != nil {
		return Config{}, 0, ErrInvalid
	}
	return c, rev, nil
}

const auditSchema = `ALTER TABLE tianshi.audit DROP CONSTRAINT audit_action_check,
 ADD CONSTRAINT audit_action_check CHECK(action='config.save' OR action ~ '^event[.]delete:[A-Za-z0-9_-]{1,64}$');
 INSERT INTO tianshi.migrations(version) VALUES(4)`

// Save is for trusted server code only. Actor comes from the authenticated session.
func (s *Store) Save(ctx context.Context, c Config, expected int64, actor string) error {
	return s.save(ctx, c, expected, actor, "config.save")
}

func (s *Store) save(ctx context.Context, c Config, expected int64, actor, action string) error {
	if !text(actor, 512) || expected < 0 || c.Validate() != nil {
		return ErrInvalid
	}
	if len(c.Grants) > 0 {
		// The revision predicate on UPDATE rejects any concurrent grant change.
		previous, rev, err := s.Load(ctx)
		if err != nil {
			return err
		}
		if rev != expected {
			return ErrConflict
		}
		type principal struct {
			issuer, name string
			group        bool
		}
		generations := map[principal]int64{}
		for _, g := range previous.Grants {
			generations[principal{g.Issuer, g.Subject, g.Group}] = g.Generation
		}
		c.Grants = append([]Grant(nil), c.Grants...)
		for i, g := range c.Grants {
			generation, ok := generations[principal{g.Issuer, g.Subject, g.Group}]
			if !ok {
				generation = expected + 1
			}
			c.Grants[i].Generation = generation
		}
	}
	doc, err := json.Marshal(c)
	if err != nil || len(doc) > 4<<20 {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE tianshi.config SET document=$1,revision=revision+1 WHERE singleton AND revision=$2", doc, expected)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrConflict
		}
		_, err = tx.Exec(ctx, "INSERT INTO tianshi.audit(revision,actor,action) VALUES($1,$2,$3)", expected+1, actor, action)
		return err
	})
}
