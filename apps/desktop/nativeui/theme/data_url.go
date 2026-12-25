package theme

import (
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
)

func ParseDataURL(raw string) (mimeType string, data []byte, err error) {
	body, ok := strings.CutPrefix(strings.TrimSpace(raw), "data:")
	header, payload, found := strings.Cut(body, ",")
	if !ok || !found || header == "" {
		return "", nil, errors.New("invalid data URL")
	}
	header = strings.ToLower(header)
	if !strings.Contains(header, ";base64") {
		text, err := url.PathUnescape(payload)
		return header, []byte(text), err
	}
	data, err = base64.StdEncoding.DecodeString(payload)
	if err != nil {
		data, err = base64.RawStdEncoding.DecodeString(payload)
	}
	return header, data, err
}
