package snapshot

import (
	"context"
	"testing"
	"tianshi/store"
	"time"
)

func TestWidgetCache(t *testing.T) {
	c := new(widgetCache)
	n := 0
	get := func(ctx context.Context, s string) (*store.WeatherReading, error) {
		n++
		if n > 1 {
			return nil, unavailable
		}
		return &store.WeatherReading{Place: s, Celsius: 8}, nil
	}
	w := store.Widgets{Weather: true, City: "Test"}
	for range 4 {
		c.refresh(context.Background(), w, nil, get)
	}
	h := store.HomeData{Widgets: w}
	c.fill(&h)
	if n != 1 || h.Weather == nil || h.Weather.Stale {
		t.Fatal("cache missing")
	}
	c.weatherAttempt = time.Now().Add(-6 * time.Minute)
	c.refresh(context.Background(), w, nil, get)
	c.fill(&h)
	if n != 2 || !h.Weather.Stale {
		t.Fatal("expected stale reading")
	}
	h = store.HomeData{}
	c.fill(&h)
	if h.Weather != nil {
		t.Fatal("disabled widget")
	}
	w.City = "New"
	c.refresh(context.Background(), w, nil, get)
	h = store.HomeData{Widgets: w}
	c.fill(&h)
	if h.Weather != nil {
		t.Fatal("wrong location")
	}
}
