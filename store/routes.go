package store

// Preserve existing private notifications under the empty route.
const routeSchema = `
ALTER TABLE tianshi.outbox ADD COLUMN route text NOT NULL DEFAULT '',
 ADD COLUMN label text NOT NULL DEFAULT '', DROP CONSTRAINT outbox_pkey;
ALTER TABLE tianshi.outbox ADD PRIMARY KEY(route,service,sampled);
ALTER TABLE tianshi.alert_state ADD COLUMN route text NOT NULL DEFAULT '', DROP CONSTRAINT alert_state_pkey;
ALTER TABLE tianshi.alert_state ADD PRIMARY KEY(route,service);
CREATE VIEW tianshi.public_routes WITH (security_barrier=true) AS
 WITH services AS (
 SELECT document, s FROM tianshi.config
 CROSS JOIN LATERAL jsonb_array_elements(NULLIF(document->'Services','null'::jsonb)) s
 WHERE s->>'Paused'='false')
 SELECT 'default'::text AS route,s->>'ID' AS service,s->>'PublicLabel' AS label
 FROM services CROSS JOIN LATERAL jsonb_array_elements(NULLIF(document->'StatusGroups','null'::jsonb)) g
 WHERE document->>'DefaultAlerts'='true' AND s->>'Published'='true'
 AND g->>'ID'=s->>'StatusGroup' AND g->>'Hidden'='false'
 UNION ALL
 SELECT p->>'ID',l->>'ServiceID',l->>'Label'
 FROM services CROSS JOIN LATERAL jsonb_array_elements(NULLIF(document->'Sites','null'::jsonb)) p
 CROSS JOIN LATERAL jsonb_array_elements(NULLIF(p->'Listings','null'::jsonb)) l
 WHERE p->>'Enabled'='true' AND p->>'Alerts'='true' AND l->>'ServiceID'=s->>'ID';
INSERT INTO tianshi.migrations(version) VALUES(3)`

type destination struct{ page, label string }

func (c Config) destinations() map[string][]destination {
	out := map[string][]destination{}
	visible := map[string]bool{}
	for _, g := range c.StatusGroups {
		visible[g.ID] = !g.Hidden
	}
	for _, s := range c.Services {
		if s.Paused {
			continue
		}
		out[s.ID] = []destination{{"", s.Name}}
		if s.PageCheck != nil {
			out[s.ID] = nil
		}
		if c.DefaultAlerts && s.Published && visible[s.StatusGroup] {
			out[s.ID] = append(out[s.ID], destination{"default", s.PublicLabel})
		}
	}
	for _, p := range c.Sites {
		if !p.Enabled || !p.Alerts {
			continue
		}
		for _, l := range p.Listings {
			if _, ok := out[l.ServiceID]; ok {
				out[l.ServiceID] = append(out[l.ServiceID], destination{p.ID, l.Label})
			}
		}
	}
	return out
}
