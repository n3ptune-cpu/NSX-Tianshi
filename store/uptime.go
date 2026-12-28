package store

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type uptimeSummary struct {
	Up       int      `json:"up"`
	Down     int      `json:"down"`
	Degraded int      `json:"degraded"`
	Unknown  int      `json:"unknown"`
	Uptime   *float64 `json:"uptime24h"`
	Outages  []string `json:"outages"`
}

// Uptime is a Home-only projection. No identifiers, probe addresses or diagnostics.
func (s *Store) Uptime(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	summary, err := s.homeUptime(ctx, time.Now().UTC())
	if err != nil {
		http.Error(w, "Unavailable", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

func (s *Store) homeUptime(ctx context.Context, now time.Time) (uptimeSummary, error) {
	out := uptimeSummary{Outages: []string{}}
	cfg, _, err := s.Load(ctx)
	if err != nil {
		return out, err
	}
	visible := map[string]bool{}
	for _, g := range cfg.HomeGroups {
		visible[g.ID] = !g.Hidden
	}
	ids := []string{}
	names := map[string]string{}
	for _, svc := range cfg.Services {
		if svc.ShowHome && svc.HomeUptime && visible[svc.HomeGroup] && !svc.Paused {
			ids = append(ids, svc.ID)
			names[svc.ID] = svc.Name
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT service,
 (array_agg(state ORDER BY sampled DESC))[1],max(sampled),
 count(*) FILTER(WHERE state='up'),count(*) FILTER(WHERE state <> 'unknown')
 FROM tianshi.observations WHERE service=ANY($1::text[]) AND sampled>$2 AND sampled<=$3
 GROUP BY service ORDER BY service`, ids, now.Add(-24*time.Hour), now)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	out.Unknown = len(ids)
	var good, total int64
	for rows.Next() {
		var id, state string
		var sampled time.Time
		var up, known int64
		if err := rows.Scan(&id, &state, &sampled, &up, &known); err != nil {
			return out, err
		}
		good += up
		total += known
		if now.Sub(sampled) >= 90*time.Second {
			continue
		}
		switch state {
		case "up":
			out.Up++
		case "degraded":
			out.Degraded++
		case "down":
			out.Down++
			out.Outages = append(out.Outages, names[id])
		default:
			continue
		}
		out.Unknown--
	}
	if total > 0 {
		pct := float64(good) * 100 / float64(total)
		out.Uptime = &pct
	}
	return out, rows.Err()
}
