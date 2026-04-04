// Package pob handles decoding of Path of Building Community Fork build codes.
// A PoB code is a URL-safe base64-encoded, zlib-deflate-compressed XML document.
// A PoB code can also be acquired via a pobb.in URL.
package pob

import (
	"compress/zlib"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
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

// DecodeURL fetches a pobb.in URL by calling the pobb.in API to retrieve the base64-encoded code.
func DecodeURL(url string) (string, error) {
	parts := strings.Split(url, "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("invalid pobb.in URL: %s", url)
	}

	pobbCode := parts[len(parts)-1]
	pobbEndpoint := fmt.Sprintf("https://pobb.in/pob/%s", pobbCode)

	resp, err := http.Get(pobbEndpoint)
	if err != nil {
		return "", fmt.Errorf("failed to fetch decoded pobb.in URL: %w; url: %s", err, pobbEndpoint)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch decoded pobb.in URL: %s, response: %s; url: %s", resp.Status, resp.Body, pobbEndpoint)
	}

	// read the response body as a string
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w; url: %s", err, pobbEndpoint)
	}

	return string(body), nil
}
