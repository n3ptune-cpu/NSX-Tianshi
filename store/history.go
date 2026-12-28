package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

const historySchema = `
CREATE TABLE tianshi.observations (
 service text NOT NULL, sampled timestamptz NOT NULL,
 state text NOT NULL CHECK(state IN ('up','degraded','down','unknown')),
 elapsed_ms integer NOT NULL CHECK(elapsed_ms BETWEEN 0 AND 60000),
 PRIMARY KEY(service,sampled));
CREATE INDEX observations_time ON tianshi.observations(sampled);
CREATE TABLE tianshi.alert_state (
 service text PRIMARY KEY, sampled timestamptz NOT NULL, down boolean NOT NULL);
CREATE TABLE tianshi.outbox (
 service text NOT NULL, sampled timestamptz NOT NULL, down boolean NOT NULL,
 attempts integer NOT NULL DEFAULT 0, retry_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(service,sampled));
INSERT INTO tianshi.migrations(version) VALUES(2)`

type Observation struct {
	ID      string
	Checked time.Time
	State   string
	MS      int
}

type History struct {
	Latency []int `json:"latency"`
	Days    []int `json:"days"`
	MS      int   `json:"ms"`
}

// Only the private ingest process has this write path. Old samples may fill
// gaps but cannot rewind an alert. A recovery requires a confirmed up sample.
func (s *Store) Record(ctx context.Context, c Config, samples []Observation, now time.Time) error {
	routes := c.destinations()
	known := map[string]bool{}
	for _, v := range c.Services {
		known[v.ID] = !v.Paused
	}
	if len(samples) > 4096 {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, x := range samples {
			if !known[x.ID] || x.Checked.After(now) || now.Sub(x.Checked) >= 10*time.Minute {
				continue
			}
			tag, err := tx.Exec(ctx, "INSERT INTO tianshi.observations VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", x.ID, x.Checked, x.State, x.MS)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 || (x.State != "down" && x.State != "up") || now.Sub(x.Checked) >= 2*time.Minute {
				continue
			}
			for _, dest := range routes[x.ID] {
				if pageMaintenance(c, x, dest.page) {
					continue
				}
				var last time.Time
				var down bool
				err = tx.QueryRow(ctx, "SELECT sampled,down FROM tianshi.alert_state WHERE service=$1 AND route=$2 FOR UPDATE", x.ID, dest.page).Scan(&last, &down)
				if err != nil && err != pgx.ErrNoRows {
					return err
				}
				if !x.Checked.After(last) {
					continue
				}
				if _, err = tx.Exec(ctx, `INSERT INTO tianshi.alert_state(service,sampled,down,route) VALUES($1,$2,$3,$4)
ON CONFLICT(route,service) DO UPDATE SET sampled=excluded.sampled,down=excluded.down`, x.ID, x.Checked, x.State == "down", dest.page); err != nil {
					return err
				}
				if down != (x.State == "down") {
					if _, err = tx.Exec(ctx, "INSERT INTO tianshi.outbox(service,sampled,down,route,label) VALUES($1,$2,$3,$4,$5)", x.ID, x.Checked, !down, dest.page, dest.label); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func maintenance(c Config, x Observation) bool {
	return pageMaintenance(c, x, "")
}
func pageMaintenance(c Config, x Observation, page string) bool {
	for _, e := range c.Events {
		if (page == "" && e.Page() == "default" && !e.NoticeOnly || e.Page() == page) && e.Kind == "maintenance" && (e.ServiceID == "" || e.ServiceID == x.ID) &&
			e.End != nil && !x.Checked.Before(e.Start) && x.Checked.Before(*e.End) {
			return true
		}
	}
	return false
}

// Daily percentages are successful checks / known checks, not wall-clock SLA.
// -1 marks a day with no usable observations. PostgreSQL sessions use UTC.
func (s *Store) Histories(ctx context.Context, now time.Time) (map[string]History, error) {
	start := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -29)
	rows, err := s.pool.Query(ctx, `SELECT service, date_trunc('day',sampled),
 floor(100.0*count(*) FILTER(WHERE state='up')/count(*))::int, round(avg(elapsed_ms))::int
 FROM tianshi.observations WHERE sampled >= $1 AND sampled <= $2 AND state <> 'unknown'
 GROUP BY 1,2 ORDER BY 1,2`, start, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]History{}
	for rows.Next() {
		var id string
		var day time.Time
		var pct, ms int
		if err := rows.Scan(&id, &day, &pct, &ms); err != nil {
			return nil, err
		}
		h := out[id]
		if h.Days == nil {
			h.Days = make([]int, 30)
			h.Latency = make([]int, 30)
			for i := range h.Days {
				h.Days[i] = -1
				h.Latency[i] = -1
			}
		}
		i := int(day.Sub(start) / (24 * time.Hour))
		if i >= 0 && i < len(h.Days) {
			h.Days[i] = pct
			h.Latency[i] = ms
			if i == 29 {
				h.MS = ms
			}
			out[id] = h
		}
	}
	return out, rows.Err()
}

func (s *Store) Prune(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM tianshi.observations WHERE sampled < now()-interval '31 days'")
	return err
}

// RecentChecks is management-only. Return at most 30 checks per service.
func (s *Store) RecentChecks(ctx context.Context, c Config) (map[string][]Observation, error) {
	ids := make([]string, 0, len(c.Services))
	for _, v := range c.Services {
		ids = append(ids, v.ID)
	}
	rows, err := s.pool.Query(ctx, `SELECT x.service,x.sampled,x.state,x.elapsed_ms
 FROM unnest($1::text[]) AS ids(id) CROSS JOIN LATERAL
 (SELECT service,sampled,state,elapsed_ms FROM tianshi.observations WHERE service=ids.id ORDER BY sampled DESC LIMIT 30) x
 ORDER BY x.service,x.sampled`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string][]Observation{}
	for rows.Next() {
		var x Observation
		if err := rows.Scan(&x.ID, &x.Checked, &x.State, &x.MS); err != nil {
			return nil, err
		}
		result[x.ID] = append(result[x.ID], x)
	}
	return result, rows.Err()
}
