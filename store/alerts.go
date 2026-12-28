package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Alert struct {
	Service string    `json:"service"`
	Checked time.Time `json:"checked"`
	Down    bool      `json:"down"`
}

// A separate notifier role needs only the outbox. Claim before network IO.
// Keep a single sender. Receivers should deduplicate by service and timestamp.
func (s *Store) Deliver(ctx context.Context, send func(context.Context, Alert) error) (bool, error) {
	return s.DeliverRouted(ctx, send, nil)
}

func (s *Store) DeliverRouted(ctx context.Context, send func(context.Context, Alert) error, pages map[string]func(context.Context, Alert) error) (bool, error) {
	var a Alert
	var route, label string
	err := s.pool.QueryRow(ctx, `UPDATE tianshi.outbox SET attempts=attempts+1,
 retry_at=now()+interval '30 seconds'*(1 << attempts)
 WHERE (route,service,sampled)=(SELECT q.route,q.service,q.sampled FROM tianshi.outbox q
 WHERE (q.route='' OR $1) AND q.retry_at<=now() AND q.attempts<5 AND NOT EXISTS
 (SELECT 1 FROM tianshi.outbox p WHERE p.route=q.route AND p.service=q.service AND p.sampled<q.sampled AND p.attempts<5)
 ORDER BY q.sampled LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING service,sampled,down,route,label`, pages != nil).Scan(&a.Service, &a.Checked, &a.Down, &route, &label)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	internal := a.Service
	active := true
	if route != "" {
		if err := s.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM tianshi.public_routes WHERE route=$1 AND service=$2 AND label=$3)", route, internal, label).Scan(&active); err != nil {
			return true, err
		}
		send = pages[route]
		a.Service = label
	}
	if active {
		if send == nil {
			return true, ErrInvalid
		}
		if err := send(ctx, a); err != nil {
			return true, err
		}
	}
	_, err = s.pool.Exec(ctx, "DELETE FROM tianshi.outbox WHERE service=$1 AND sampled=$2 AND route=$3", internal, a.Checked, route)
	return true, err
}
