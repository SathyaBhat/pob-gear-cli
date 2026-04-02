// Package pob handles decoding of Path of Building Community Fork build codes.
// A PoB code is a URL-safe base64-encoded, zlib-deflate-compressed XML document.
package pob

import (
	"compress/zlib"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Decode takes a PoB share code (URL-safe base64 + zlib) and returns the parsed Build.
func Decode(code string) (*Build, error) {
	// PoB uses URL-safe base64: replace - with + and _ with /
	standard := strings.ReplaceAll(code, "-", "+")
	standard = strings.ReplaceAll(standard, "_", "/")

	// Add padding if needed
	switch len(standard) % 4 {
	case 2:
		standard += "=="
	case 3:
		standard += "="
	}

	compressed, err := base64.StdEncoding.DecodeString(standard)
	if err != nil {
		return nil, fmt.Errorf("base64 decode: %w", err)
	}

	r, err := zlib.NewReader(strings.NewReader(string(compressed)))
	if err != nil {
		return nil, fmt.Errorf("zlib init: %w", err)
	}
	defer r.Close()

	xmlBytes, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("zlib decompress: %w", err)
	}

	var build Build
	if err := xml.Unmarshal(xmlBytes, &build); err != nil {
		return nil, fmt.Errorf("xml parse: %w", err)
	}

	return &build, nil
}
