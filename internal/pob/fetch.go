// package pob fetches required information from the internet
// it is perform the initial steps before the parsing process
package pob

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// decodes pobb.in URLs by calling the apt pobb.in API to retrieve the base64-encoded code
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
