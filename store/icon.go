package store

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
)

// Icons are local assets. No browser or worker fetches an operator-supplied URL.
func normalizeIcon(icon string) (string, error) {
	switch icon {
	case "", "Server", "Network", "Storage", "Activity", "Shield", "Cloud",
		"Book", "Calendar", "Code", "Media", "Mail", "Terminal":
		return icon, nil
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
