package store

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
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
