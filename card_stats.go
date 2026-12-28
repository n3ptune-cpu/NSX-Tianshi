package snapshot

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Only local labels and numeric aggregates may reach Home.
func cardStats(provider string, raw []byte) []string {
	var result []string
	add := func(label string, n int) { result = append(result, fmt.Sprintf("%s %d", label, n)) }
	switch provider {
	case "proxmox":
		type usage struct{ Used, Total float64 }
		var node struct {
			Data struct {
				CPU            *float64
				Memory, Rootfs usage
			}
		}
		if json.Unmarshal(raw, &node) != nil {
			return nil
		}
		n := node.Data
		valid := func(v usage) bool { return v.Total > 0 && v.Used >= 0 && v.Used <= v.Total }
		if n.CPU == nil || *n.CPU < 0 || *n.CPU > 1 || !valid(n.Memory) || !valid(n.Rootfs) {
			return nil
		}
		return []string{fmt.Sprintf("CPU %.0f%%", 100**n.CPU), fmt.Sprintf("RAM %.0f%%", 100*n.Memory.Used/n.Memory.Total), fmt.Sprintf("Disk %.0f%%", 100*n.Rootfs.Used/n.Rootfs.Total)}
	case "adguard", "pihole":
		var stats struct {
			Total   *int `json:"num_dns_queries"`
			Blocked *int `json:"num_blocked_filtering"`
			Queries struct{ Total, Blocked *int }
		}
		if json.Unmarshal(raw, &stats) != nil {
			return nil
		}
		if provider == "pihole" {
			stats.Total, stats.Blocked = stats.Queries.Total, stats.Queries.Blocked
		}
		if stats.Total == nil || stats.Blocked == nil || *stats.Total < 0 || *stats.Blocked < 0 || *stats.Blocked > *stats.Total {
			return nil
		}
		add("Queries", *stats.Total)
		add("Blocked", *stats.Blocked)
		if *stats.Total > 0 {
			result = append(result, fmt.Sprintf("%.1f%% blocked", 100*float64(*stats.Blocked)/float64(*stats.Total)))
		}
	case "plex":
		var p struct {
			MediaContainer struct {
				Size     *int
				Metadata []struct{ Session struct{ Bandwidth int } }
			}
		}
		if json.Unmarshal(raw, &p) != nil || p.MediaContainer.Size == nil {
			return nil
		}
		add("Streams", *p.MediaContainer.Size)
		bandwidth := 0
		for _, m := range p.MediaContainer.Metadata {
			bandwidth += m.Session.Bandwidth
		}
		result = append(result, fmt.Sprintf("%.1f Mbps", float64(bandwidth)/1000))
	default:
		var rows []struct {
			State                             string
			Entity                            string `json:"entity_id"`
			Health                            *bool  `json:"healthy"`
			Size, Allocated, DLspeed, UPspeed int64
			NowPlayingItem                    *struct{}
			HasFile                           bool
			Statistics                        struct{ EpisodeCount, EpisodeFileCount int }
		}
		if json.Unmarshal(raw, &rows) != nil || rows == nil {
			return nil
		}
		count := 0
		var a, b int64
		for _, row := range rows {
			switch provider {
			case "truenas":
				if row.Health == nil {
					return nil
				}
				if *row.Health {
					count++
				}
				a += row.Allocated
				b += row.Size
			case "jellyfin":
				if row.NowPlayingItem != nil {
					count++
				}
			case "portainer":
				if row.State == "running" {
					count++
				}
			case "homeassistant":
				if strings.HasPrefix(row.Entity, "automation.") && row.State == "on" {
					count++
				}
			case "sonarr":
				count += max(0, row.Statistics.EpisodeCount-row.Statistics.EpisodeFileCount)
			case "radarr":
				if !row.HasFile {
					count++
				}
			case "qbittorrent":
				a += row.DLspeed
				b += row.UPspeed
			}
		}
		switch provider {
		case "truenas":
			result = append(result, fmt.Sprintf("%d/%d healthy pools", count, len(rows)))
			if b > 0 {
				result = append(result, fmt.Sprintf("%.1f%% used", 100*float64(a)/float64(b)))
			}
		case "jellyfin":
			add("Streams", count)
			add("Sessions", len(rows))
		case "portainer":
			add("Running", count)
			add("Inactive", len(rows)-count)
		case "homeassistant":
			add("Entities", len(rows))
			add("Enabled automations", count)
		case "sonarr":
			add("Series", len(rows))
			add("Missing episodes", count)
		case "radarr":
			add("Movies", len(rows))
			add("Missing", count)
		case "qbittorrent":
			add("Torrents", len(rows))
			result = append(result, fmt.Sprintf("↓ %.1f MB/s", float64(a)/1e6), fmt.Sprintf("↑ %.1f MB/s", float64(b)/1e6))
		default:
			return nil
		}
	}
	return result
}
