package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// PageRule is an installation boundary shared by core and monitor. A page
// administrator can assign a zone, but cannot extend its allowed destinations.
type PageRule struct {
	Limit                  int
	Zone, Kind, Host, Path string
	Network                netip.Prefix
	Port                   uint16
}

// Rules in a zone share one budget.
func PageBudgets(rules []PageRule) (map[string]int, error) {
	b := map[string]int{}
	for _, r := range rules {
		if !identifier.MatchString(r.Zone) || r.Limit < 1 || r.Limit > 256 || b[r.Zone] != 0 && b[r.Zone] != r.Limit || !r.Network.IsValid() || r.Network.Bits() == 0 || r.Network.Masked() != r.Network {
			return nil, ErrInvalid
		}
		b[r.Zone] = r.Limit
	}
	return b, nil
}

type PageCheck struct {
	Site, Zone, Kind, IP, Host, Path string
	Port                             uint16
	Seconds                          int
	Label, Group                     string
	Listed, History                  bool
}

// A page may narrow a network, never change the protocol, port, HTTP host,
// path or DNS question. Legacy whole-zone assignments remain exclusive.
func (r PageRule) within(parent PageRule) bool {
	return r.Zone == parent.Zone && r.Kind == parent.Kind && r.Host == parent.Host &&
		r.Port == parent.Port && r.Path == parent.Path && r.Limit <= parent.Limit &&
		r.Network.Bits() >= parent.Network.Bits() && parent.Network.Contains(r.Network.Addr())
}

func (c Config) fitsNetwork(site Site, rules []PageRule) bool {
	if site.Zone == "" {
		return len(site.Network) == 0
	}
	b, err := PageBudgets(rules)
	if err != nil || b[site.Zone] == 0 {
		return false
	}
	remaining := b[site.Zone]
	for _, other := range c.Sites {
		if other.Zone != site.Zone {
			continue
		}
		if len(other.Network) == 0 {
			remaining -= b[site.Zone]
			continue
		}
		limits, e := PageBudgets(other.Network)
		if e != nil || len(limits) != 1 || limits[site.Zone] == 0 {
			return false
		}
		remaining -= limits[site.Zone]
		for _, r := range other.Network {
			if !slices.ContainsFunc(rules, r.within) {
				return false
			}
		}
	}
	return remaining >= 0
}

var checkHost = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9.-]{0,251}[a-zA-Z0-9]$")
var checkPath = regexp.MustCompile("^/[a-zA-Z0-9._~/-]{0,511}$")

func (p PageCheck) valid() bool {
	ip, err := netip.ParseAddr(p.IP)
	if err != nil || ip.Zone() != "" || !ip.IsGlobalUnicast() || ip.Is4In6() || ip.String() != p.IP || p.IP == "100.100.100.100" ||
		!identifier.MatchString(p.Zone) || !identifier.MatchString(p.Site) || p.Seconds < 1 || p.Seconds > 5 ||
		len(p.Label) > 120 || len(p.Group) > 100 || p.Listed && (!text(p.Label, 120) || !text(p.Group, 100)) || p.History && !p.Listed {
		return false
	}
	hostOK := checkHost.MatchString(p.Host) && !strings.Contains(p.Host, "..")
	switch p.Kind {
	case "ping":
		return p.Port == 0 && p.Host == "" && p.Path == "" && p.Seconds == 5
	case "tcp":
		return p.Port > 0 && p.Host == "" && p.Path == ""
	case "dns":
		_, err := netip.ParseAddr(p.Host)
		return p.Port == 53 && hostOK && strings.Contains(p.Host, ".") && err != nil && p.Path == ""
	case "https", "http":
		if h, e := netip.ParseAddr(p.Host); e == nil {
			hostOK = h == ip
		}
		return hostOK && p.Port > 0 && checkPath.MatchString(p.Path) && !strings.Contains(p.Path, "..") && !strings.Contains(p.Path, "//")
	}
	return false
}

func (p PageCheck) Allowed(rules []PageRule) bool {
	if !p.valid() {
		return false
	}
	ip, _ := netip.ParseAddr(p.IP)
	for _, r := range rules {
		if r.Zone == p.Zone && r.Kind == p.Kind && r.Network.IsValid() && r.Network.Bits() > 0 && r.Network.Contains(ip) &&
			r.Port == p.Port && r.Host == p.Host && r.Path == p.Path {
			return true
		}
	}
	return false
}

func (c Config) validPageChecks() bool {
	zones := map[string]string{}
	owners := map[string]bool{}
	allocated := map[string]bool{}
	byPage := map[string][]PageRule{}
	left := map[string]int{}
	links := map[string][]string{}
	for _, site := range c.Sites {
		if site.Zone != "" && (!identifier.MatchString(site.Zone) || owners[site.Zone] || len(site.Network) == 0 && allocated[site.Zone]) {
			return false
		}
		if len(site.Network) > 0 {
			b, err := PageBudgets(site.Network)
			if err != nil || len(b) != 1 || b[site.Zone] == 0 {
				return false
			}
			allocated[site.Zone] = true
			byPage[site.ID] = site.Network
			left[site.ID] = b[site.Zone]
		} else {
			owners[site.Zone] = true
		}
		zones[site.ID] = site.Zone
		for _, l := range site.Listings {
			links[l.ServiceID] = append(links[l.ServiceID], site.ID)
		}
	}
	for _, s := range c.Services {
		p := s.PageCheck
		if p == nil {
			continue
		}
		if rules := byPage[p.Site]; len(rules) > 0 {
			left[p.Site]--
			if left[p.Site] < 0 || !p.Allowed(rules) {
				return false
			}
		}
		if !strings.HasPrefix(s.ID, "pc-") || zones[p.Site] != p.Zone || (len(links[s.ID]) > 0) != p.Listed {
			return false
		}
		if p.Listed && (len(links[s.ID]) != 1 || links[s.ID][0] != p.Site) {
			return false
		}
	}
	return true
}

type checkInput struct {
	ID, Name string
	Target   PageCheck
	Timing   Timing
	Paused   bool
}

var importedID = regexp.MustCompile("^kuma-check-[1-9][0-9]*$")
var importedGroup = regexp.MustCompile("^kuma-group-[1-9][0-9]*$")
var importedSite = regexp.MustCompile("^kuma-page-[1-9][0-9]*$")

// Older imports have no page or check kind. Never guess either from a name.
func (c Config) convertibleKuma(v Service) bool {
	if !importedID.MatchString(v.ID) || !importedGroup.MatchString(v.HomeGroup) ||
		(v.KumaSite == "") != (v.KumaKind == "") || v != (Service{ID: v.ID, Name: v.Name, Timing: v.Timing, HomeGroup: v.HomeGroup,
		KumaSite: v.KumaSite, KumaKind: v.KumaKind, Paused: true, URL: "https://unconfigured.invalid/"}) {
		return false
	}
	if !slices.ContainsFunc(c.HomeGroups, func(g Group) bool { return g.ID == v.HomeGroup && g.Hidden }) {
		return false
	}
	for _, site := range c.Sites {
		for _, l := range site.Listings {
			if l.ServiceID == v.ID {
				return false
			}
		}
	}
	return !slices.ContainsFunc(c.Events, func(e Event) bool { return e.ServiceID == v.ID })
}

func (s *Store) adoptKuma(c *Config, m change) error {
	var in struct {
		ID, ConfirmSite string
		Target          PageCheck
	}
	if decodeOne(strings.NewReader(string(m.Value)), &in) != nil || !importedSite.MatchString(m.ID) || in.ConfirmSite != m.ID {
		return ErrInvalid
	}
	i := slices.IndexFunc(c.Services, func(v Service) bool { return v.ID == in.ID })
	if i < 0 {
		return ErrInvalid
	}
	v, p := c.Services[i], in.Target
	if !c.convertibleKuma(v) || v.KumaSite != "" && v.KumaSite != m.ID || p.Listed || p.History || p.Label != "" || p.Group != "" {
		return ErrInvalid
	}
	switch v.KumaKind {
	case "":
	case "port":
		if p.Kind != "tcp" {
			return ErrInvalid
		}
	case "http":
		if p.Kind != "https" && p.Kind != "http" {
			return ErrInvalid
		}
	case "ping", "dns":
		if p.Kind != v.KumaKind {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	// Reuse creation validation and capacity accounting, even at the service
	// limit. Do not remove the placeholder until the replacement validates.
	next := *c
	next.Services = slices.Delete(slices.Clone(c.Services), i, i+1)
	next.Sites = slices.Clone(c.Sites)
	raw, err := json.Marshal(checkInput{Name: v.Name, Paused: true, Timing: v.Timing, Target: p})
	if err != nil {
		return err
	}
	if err = s.applyManaged(&next, change{Kind: "page-check", Approved: true, ID: m.ID, Value: raw}, "", true, nil); err != nil {
		return err
	}
	if err = next.Validate(); err != nil {
		return err
	}
	*c = next
	return nil
}

func (s *Store) applyManaged(c *Config, m change, issuer string, admin bool, roles map[string]string) error {
	if m.Kind == "adopt-kuma" {
		if !admin || !m.Approved {
			return ErrInvalid
		}
		return s.adoptKuma(c, m)
	}
	if m.Kind != "page-check" && m.Kind != "remove-check" {
		if m.Kind == "site" && admin {
			// Page listings owned by the check editor are preserved when editing the legacy list.
			var keep []Listing
			for _, site := range c.Sites {
				if site.ID == m.ID {
					for _, l := range site.Listings {
						for _, v := range c.Services {
							if v.ID == l.ServiceID && v.PageCheck != nil {
								keep = append(keep, l)
							}
						}
					}
				}
			}
			if err := c.applySite(m, issuer, admin, roles); err != nil {
				return err
			}
			for i, site := range c.Sites {
				if site.ID == m.ID {
					if !c.fitsNetwork(site, s.PageRules) {
						return ErrInvalid
					}
					for _, l := range site.Listings {
						if strings.HasPrefix(l.ServiceID, "pc-") {
							return ErrInvalid
						}
					}
					c.Sites[i].Listings = append(site.Listings, keep...)
				}
			}
			return nil
		}
		return c.applySite(m, issuer, admin, roles)
	}
	if !admin && roles[m.ID] != "editor" || !m.Approved {
		return ErrInvalid
	}
	n := slices.IndexFunc(c.Sites, func(x Site) bool { return x.ID == m.ID })
	if n < 0 {
		return ErrInvalid
	}
	site := &c.Sites[n]
	var x checkInput
	if decodeOne(strings.NewReader(string(m.Value)), &x) != nil {
		return ErrInvalid
	}
	var old *PageCheck
	pos := -1
	if x.ID != "" {
		pos = slices.IndexFunc(c.Services, func(v Service) bool { return v.ID == x.ID })
		if pos < 0 {
			return ErrInvalid
		}
		old = c.Services[pos].PageCheck
		if old == nil || old.Site != site.ID {
			return ErrInvalid
		}
	}
	if m.Kind == "remove-check" {
		if pos < 0 {
			return ErrInvalid
		}
		c.Services = slices.Delete(c.Services, pos, pos+1)
	} else {
		p := x.Target
		if p.Site != site.ID || p.Zone != site.Zone || !p.Allowed(s.PageRules) || len(site.Network) > 0 && !p.Allowed(site.Network) || !text(x.Name, 120) || !x.Timing.Valid() {
			return ErrInvalid
		}
		v := Service{Name: x.Name, ID: x.ID, Paused: x.Paused, Timing: x.Timing, PageCheck: &p}
		if old == nil || old.IP != p.IP || old.Port != p.Port || old.Host != p.Host || old.Path != p.Path || old.Kind != p.Kind {
			var b [16]byte
			if _, e := rand.Read(b[:]); e != nil {
				return e
			}
			v.ID = "pc-" + hex.EncodeToString(b[:])
		}
		if pos < 0 {
			budgets, err := PageBudgets(s.PageRules)
			if err != nil {
				return err
			}
			if len(site.Network) > 0 {
				budgets[site.Zone] = min(budgets[site.Zone], site.Network[0].Limit)
			}
			for _, other := range c.Services {
				if other.PageCheck != nil && other.PageCheck.Site == site.ID {
					budgets[site.Zone]--
					if other.Name == x.Name {
						return ErrInvalid
					}
				}
			}
			if len(c.Services) >= 256 || budgets[site.Zone] <= 0 {
				return ErrInvalid
			}
			c.Services = append(c.Services, v)
		} else {
			c.Services[pos] = v
		}
		if p.Listed {
			l := Listing{ServiceID: v.ID, Label: p.Label, Group: p.Group, History: p.History}
			for i, item := range site.Listings {
				if item.ServiceID == x.ID {
					site.Listings[i] = l
					return nil
				}
			}
			site.Listings = append(site.Listings, l)
			return nil
		}
	}
	site.Listings = slices.DeleteFunc(site.Listings, func(l Listing) bool { return l.ServiceID == x.ID })
	return nil
}
