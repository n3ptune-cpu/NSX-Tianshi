package store

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPrivateViews(t *testing.T) {
	c := fixture()
	c.Services = append(c.Services, Service{ID: "hidden", Name: "Hidden", HomeGroup: "infra", URL: "https://hidden.invalid"})
	c.StatusGroups[0].Hidden = true
	home, err := json.Marshal(directory(c))
	if err != nil || !strings.Contains(string(home), "example.invalid") {
		t.Fatal("missing visible shortcut")
	}
	for _, v := range []string{"hidden.invalid", "Scheduled", "PublicLabel", "Widgets", "WallpaperID", "StatusGroup"} {
		if strings.Contains(string(home), v) {
			t.Error("unexpected home field", v)
		}
	}
	if len(inventory(c)["services"]) != 2 || inventory(c)["services"][0].StatusGroup != nil {
		t.Fatal("hidden group")
	}
	c.HomeGroups[0].Hidden = true
	if len(directory(c)) != 0 {
		t.Fatal("hidden group visible")
	}
	c.StatusGroups[0].Hidden = false
	if *inventory(c)["services"][0].StatusGroup != "Core" {
		t.Fatal("wrong public group")
	}
}
