package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Five exponential waits followed by 95 fifteen-minute waits span about a day.
const deliveryAttempts = 101

type Alert struct {
	PrivateName string    `json:"-"`
	Service     string    `json:"service"`
	Checked     time.Time `json:"checked"`
	Down        bool      `json:"down"`
}

type RateLimit struct {
	Delay  time.Duration
	Global bool
}

func (*RateLimit) Error() string { return "notification rate limited" }

type deliveryLimits struct {
	mu     sync.Mutex
	global time.Time
	routes map[string]time.Time
}

// The separate notifier uses the outbox and a restricted public mapping view. Claim before network IO.
// Keep a single sender. Receivers should deduplicate by service and timestamp.
func (s *Store) Deliver(ctx context.Context, send func(context.Context, Alert) error) (bool, error) {
	return s.DeliverRouted(ctx, send, nil)
}

func (s *Store) DeliverRouted(ctx context.Context, send func(context.Context, Alert) error, pages map[string]func(context.Context, Alert) error) (bool, error) {
	s.limits.mu.Lock()
	defer s.limits.mu.Unlock()
	now := time.Now()
	if now.Before(s.limits.global) {
		return false, nil
	}
	blocked := []string{}
	for id, until := range s.limits.routes {
		if now.Before(until) {
			blocked = append(blocked, id)
		} else {
			delete(s.limits.routes, id)
		}
	}
	var a Alert
	var route, label string
	// Retain expired rows for review, including old five-attempt failures on upgrade.
	if _, err := s.pool.Exec(ctx, `UPDATE tianshi.outbox SET attempts=$1
 WHERE attempts<$1 AND sampled<=now()-interval '24 hours'`, deliveryAttempts); err != nil {
		return false, err
	}
	err := s.pool.QueryRow(ctx, `UPDATE tianshi.outbox SET attempts=attempts+1,
 retry_at=now()+least(interval '15 minutes',interval '30 seconds'*(1 << least(attempts,5)))
 WHERE (route,service,sampled)=(SELECT q.route,q.service,q.sampled FROM tianshi.outbox q
 WHERE q.route<>ALL($2::text[]) AND (q.route='' OR $1) AND q.retry_at<=now() AND q.attempts<$3 AND NOT EXISTS
 (SELECT 1 FROM tianshi.outbox p WHERE p.route=q.route AND p.service=q.service AND p.sampled<q.sampled AND p.attempts<$3)
 ORDER BY q.retry_at,q.sampled LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING service,sampled,down,route,label`, pages != nil, blocked, deliveryAttempts).Scan(&a.Service, &a.Checked, &a.Down, &route, &label)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	internal := a.Service
	active := true
	if route == "" {
		a.PrivateName = label
	} else {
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
			var limit *RateLimit
			if errors.As(err, &limit) && limit.Delay > 0 {
				until := time.Now().Add(limit.Delay)
				if limit.Global {
					s.limits.global = until
				} else {
					if s.limits.routes == nil {
						s.limits.routes = map[string]time.Time{}
					}
					s.limits.routes[route] = until
				}
				// Release this claim and persist the cooldown for already queued messages.
				_, err = s.pool.Exec(ctx, `UPDATE tianshi.outbox SET
 attempts=CASE WHEN route=$1 AND service=$2 AND sampled=$3 THEN attempts-1 ELSE attempts END,
 retry_at=CASE WHEN route=$1 AND service=$2 AND sampled=$3 THEN $4::timestamptz ELSE greatest(retry_at,$4) END
 WHERE (route=$1 OR $5) AND (attempts<$6 OR (route=$1 AND service=$2 AND sampled=$3))`, route, internal, a.Checked, until, limit.Global, deliveryAttempts)
				return true, err
			}
			return true, err
		}
	}
	_, err = s.pool.Exec(ctx, "DELETE FROM tianshi.outbox WHERE service=$1 AND sampled=$2 AND route=$3", internal, a.Checked, route)
	return true, err
}
