package store

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
)

// Decode and re-encode JPEG pixels only. Never serve the uploaded file,
// original metadata, a filesystem path or a user-controlled remote URL.
func wallpaper(raw string) (string, error) {
	if len(raw) > 512<<10 {
		return "", ErrInvalid
	}
	src, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", ErrInvalid
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(src))
	if err != nil || cfg.Width > 2560 || cfg.Height > 1600 {
		return "", ErrInvalid
	}
	img, err := jpeg.Decode(bytes.NewReader(src))
	if err != nil {
		return "", ErrInvalid
	}
	var out bytes.Buffer
	if jpeg.Encode(&out, img, &jpeg.Options{Quality: 80}) != nil || out.Len() > 384<<10 {
		return "", ErrInvalid
	}
	return base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
