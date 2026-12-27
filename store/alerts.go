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
	var a Alert
	err := s.pool.QueryRow(ctx, `UPDATE tianshi.outbox SET attempts=attempts+1,
 retry_at=now()+interval '30 seconds'*(1 << attempts)
 WHERE (service,sampled)=(SELECT q.service,q.sampled FROM tianshi.outbox q
 WHERE q.retry_at<=now() AND q.attempts<5 AND NOT EXISTS
 (SELECT 1 FROM tianshi.outbox p WHERE p.service=q.service AND p.sampled<q.sampled AND p.attempts<5)
 ORDER BY q.sampled LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING service,sampled,down`).Scan(&a.Service, &a.Checked, &a.Down)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := send(ctx, a); err != nil {
		return true, err
	}
	_, err = s.pool.Exec(ctx, "DELETE FROM tianshi.outbox WHERE service=$1 AND sampled=$2", a.Service, a.Checked)
	return true, err
}
