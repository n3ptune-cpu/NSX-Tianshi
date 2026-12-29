package store

import (
	"testing"
	"tianshi/internal/membership"
)

func TestPageGroups(t *testing.T) {
	c := Config{Grants: []Grant{
		{ID: "first", Group: true, Issuer: "id", Subject: "ops", SiteID: "default", Role: "editor", Generation: 3},
		{ID: "second", Group: true, Issuer: "id", Subject: "team", SiteID: "default", Role: "responder", Generation: 4},
		{ID: "single", Issuer: "id", Subject: "ops", SiteID: "other", Role: "viewer", Generation: 1},
	}}
	groups := membership.Groups{"ops": true}
	roles := c.groupPermissions("id", "actor", groups)
	if len(roles) != 1 || roles["default"] != "editor" {
		t.Fatal(roles)
	}
	if len(c.groupPermissions("other", "actor", groups)) != 0 || c.permissions("id", "ops")["default"] != "" {
		t.Fatal("identity collision")
	}
	if gen, ok := c.groupGeneration("id", "actor", groups); !ok || gen != 3 {
		t.Fatal(gen)
	}
	groups["team"] = true
	if len(c.groupPermissions("id", "actor", groups)) != 0 {
		t.Fatal("conflicting roles")
	}
	delete(groups, "team")
	c.Grants = c.Grants[1:]
	if _, ok := c.groupGeneration("id", "actor", groups); ok {
		t.Fatal("revocation")
	}
}
