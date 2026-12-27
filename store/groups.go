package store

func (c *Config) groupAction(id, kind, action, service string) error {
	items := &c.HomeGroups
	status := kind == "status-action"
	if status {
		items = &c.StatusGroups
	}
	g := *items
	for i, item := range g {
		if item.ID != id {
			continue
		}
		switch action {
		case "up", "down":
			j := i - 1
			if action == "down" {
				j = i + 1
			}
			if j < 0 || j >= len(g) {
				return ErrInvalid
			}
			g[i], g[j] = g[j], g[i]
		case "delete":
			if len(g) <= 1 {
				return ErrInvalid
			}
			for _, s := range c.Services {
				if (status && s.StatusGroup == id) || (!status && s.HomeGroup == id) {
					return ErrInvalid
				}
			}
			*items = append(g[:i], g[i+1:]...)
		case "move":
			for j, s := range c.Services {
				if s.ID == service {
					if status {
						c.Services[j].StatusGroup = id
					} else {
						c.Services[j].HomeGroup = id
					}
					return nil
				}
			}
			return ErrInvalid
		default:
			return ErrInvalid
		}
		return nil
	}
	return ErrInvalid
}
