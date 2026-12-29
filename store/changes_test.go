package store

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestGroupChanges(t *testing.T) {
	c := fixture()
	c.HomeGroups = append(c.HomeGroups, Group{ID: "new", Name: "Second"})
	if c.groupAction("new", "home-action", "up", "") != nil || c.HomeGroups[0].ID != "new" ||
		c.Services[0].HomeGroup != "infra" {
		t.Fatal("reordering changed membership")
	}
	if c.groupAction("infra", "home-action", "delete", "") == nil {
		t.Fatal("deleted populated group")
	}
	if c.groupAction("new", "home-action", "move", "test") != nil ||
		c.groupAction("infra", "home-action", "delete", "") != nil || c.Validate() != nil {
		t.Fatal("move and delete failed")
	}
	if c.groupAction("new", "home-action", "delete", "") == nil {
		t.Fatal("deleted last group")
	}
	c.StatusGroups = append(c.StatusGroups, Group{ID: "other", Name: "Other"})
	m := change{Kind: "status-action", ID: "other", Value: json.RawMessage(`{"Action":"move","Service":"test"}`)}
	if c.apply(m) == nil {
		t.Fatal("unapproved public move")
	}
	m.Approved = true
	if c.apply(m) != nil || c.Services[0].StatusGroup != "other" || c.Services[0].HomeGroup != "new" {
		t.Fatal("independent groups")
	}
}

func TestLabelReview(t *testing.T) {
	c := fixture()
	s := c.Services[0]
	s.PublicLabel = "Changed"
	raw, _ := json.Marshal(s)
	m := change{Kind: "service", ID: s.ID, Value: raw}
	if c.apply(m) == nil || c.Services[0].PublicLabel == "Changed" {
		t.Fatal("changed public label without approval")
	}
	m.Approved = true
	if c.apply(m) != nil || c.Services[0].PublicLabel != "Changed" {
		t.Fatal("approval failed")
	}
}

func TestWallpaper(t *testing.T) {
	if _, err := wallpaper(base64.StdEncoding.EncodeToString([]byte("<svg/>"))); err == nil {
		t.Fatal("non-JPEG accepted")
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	b.WriteString("discard-me")
	encoded, err := wallpaper(base64.StdEncoding.EncodeToString(b.Bytes()))
	data, decodeErr := base64.StdEncoding.DecodeString(encoded)
	if err != nil || decodeErr != nil || bytes.Contains(data, []byte("discard-me")) || len(data) == 0 {
		t.Fatal("failed to re-encode")
	}
}

func TestStatusTitleReview(t *testing.T) {
	c := fixture()
	m := change{Kind: "theme", ID: "Status", Value: json.RawMessage(`{"Title":"Example Network"}`)}
	if c.apply(m) == nil || c.Status.Title != "" {
		t.Fatal("unapproved title change")
	}
	m.Approved = true
	if c.apply(m) != nil || c.Status.Title != "Example Network" || c.Validate() != nil {
		t.Fatal("failed to set title")
	}
	c.Status.Title = string(bytes.Repeat([]byte("X"), 81))
	if c.Validate() == nil {
		t.Fatal("oversized title accepted")
	}
}

func TestThemeArtwork(t *testing.T) {
	c := fixture()
	for _, id := range []string{"Home", "Status", "Management", "SignIn"} {
		for _, bad := range []string{`{"Logo":"Server"}`, `{"Favicon":"png:invalid"}`, `{"Position":"url(bad)"}`} {
			if c.apply(change{Kind: "theme", ID: id, Value: json.RawMessage(bad), Approved: true}) == nil {
				t.Fatal(id, bad)
			}
		}
	}
	if c.apply(change{Kind: "theme", ID: "SignIn", Value: json.RawMessage(`{"WallpaperID":"lake"}`)}) == nil {
		t.Fatal("unapproved branding")
	}
}

func TestHomeIcons(t *testing.T) {
	for _, raw := range []string{"https://example.invalid/icon.png", "png:invalid", "<svg/>"} {
		if _, err := normalizeIcon(raw); err == nil {
			t.Fatal("invalid icon accepted")
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	icon, err := normalizeIcon("png:" + base64.StdEncoding.EncodeToString(b.Bytes()))
	if err != nil || icon == "" {
		t.Fatal("PNG icon rejected")
	}
	c := fixture()
	c.Services[0].Icon = "Server"
	if directory(c)[0].Links[0].Icon != "Server" {
		t.Fatal("missing directory icon")
	}
}

func TestCatalogueIcons(t *testing.T) {
	for _, name := range []string{"proxmox", "plex.svg", "sh-jellyfin.webp", "mdi-server-#80efcf", "si-github"} {
		if normalized, err := normalizeIcon(name); err != nil || normalized != name {
			t.Fatal("catalogue icon rejected", name)
		}
	}
	for _, name := range []string{"../icon", "sh-", "mdi-icon.png", "si-../host", "name?x", "//host", "app.svg#x"} {
		if _, err := normalizeIcon(name); err == nil {
			t.Fatal("invalid catalogue name accepted", name)
		}
	}
}
