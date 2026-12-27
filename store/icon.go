package store

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"regexp"
	"strings"
)

var vectorName = regexp.MustCompile(`^(mdi|si)-[a-z0-9][a-z0-9_-]*(\.svg)?(-#[0-9a-fA-F]{6})?$`)
var dashboardName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*(\.(png|svg|webp))?$`)

// Only the private browser resolves names. Never fetch icons on the server.
func normalizeIcon(icon string) (string, error) {
	switch icon {
	case "", "Server", "Network", "Storage", "Activity", "Shield", "Cloud",
		"Book", "Calendar", "Code", "Media", "Mail", "Terminal":
		return icon, nil
	}
	if len(icon) <= 100 {
		if strings.HasPrefix(icon, "mdi-") || strings.HasPrefix(icon, "si-") {
			if vectorName.MatchString(icon) {
				return icon, nil
			}
		} else if dashboardName.MatchString(strings.TrimPrefix(icon, "sh-")) {
			return icon, nil
		}
	}
	if !strings.HasPrefix(icon, "png:") || len(icon) > 22000 {
		return "", ErrInvalid
	}
	raw, err := base64.StdEncoding.DecodeString(icon[4:])
	if err != nil || len(raw) > 16384 {
		return "", ErrInvalid
	}
	size, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || size.Width > 128 || size.Height > 128 {
		return "", ErrInvalid
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", ErrInvalid
	}
	var clean bytes.Buffer
	if png.Encode(&clean, img) != nil || clean.Len() > 16384 {
		return "", ErrInvalid
	}
	return "png:" + base64.StdEncoding.EncodeToString(clean.Bytes()), nil
}
