// Package snapshot projects private monitor results into a public status feed.
package snapshot

import (
	"encoding/json"
	"strings"
	"time"
)

type Monitor struct {
	Public             bool
	PublicLabel        string
	Target, Diagnostic string
	Checked            time.Time
	State              string
}

type service struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// Publish never derives a public label from the target. Labels must be reviewed
// before publication. A stale measurement cannot be advertised as healthy.
func Publish(monitors []Monitor, now time.Time, ttl time.Duration) ([]byte, error) {
	services := make([]service, 0)
	for _, m := range monitors {
		name := strings.TrimSpace(m.PublicLabel)
		if !m.Public || name == "" {
			continue
		}
		state := "unknown"
		age := now.Sub(m.Checked)
		if !m.Checked.IsZero() && age >= 0 && age < ttl {
			switch m.State {
			case "up", "down", "degraded":
				state = m.State
			}
		}
		services = append(services, service{name, state})
	}
	return json.Marshal(struct {
		Generated time.Time `json:"generated_at"`
		Services  []service `json:"services"`
	}{now.UTC(), services})
}
