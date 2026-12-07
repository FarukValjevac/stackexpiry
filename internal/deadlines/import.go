package deadlines

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Where pq-readiness publishes its releases and the file stackexpiry imports. Tests point them elsewhere.
var (
	ReleasesURL = "https://api.github.com/repos/FarukValjevac/pq-readiness/releases?per_page=30"
	FileURL     = "https://raw.githubusercontent.com/FarukValjevac/pq-readiness/%s/src/pq_readiness/deadlines.yaml"
)

// Import fetches deadlines.yaml from the newest pq-readiness release whose file this stackexpiry can read, and
// returns the file and the release tag. Releases before the shared format, drafts and pre-releases are skipped.
func Import(ctx context.Context, client *http.Client) (data []byte, tag string, err error) {
	body, err := get(ctx, client, ReleasesURL)
	if err != nil {
		return nil, "", err
	}
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, "", fmt.Errorf("pq-readiness releases: %w", err)
	}
	var skipped []error
	for _, r := range releases { // newest first
		if r.Draft || r.Prerelease {
			continue
		}
		data, err := get(ctx, client, fmt.Sprintf(FileURL, url.PathEscape(r.Tag)))
		if err == nil {
			_, err = Parse(data)
		}
		if err == nil {
			return data, r.Tag, nil
		}
		skipped = append(skipped, fmt.Errorf("%s: %w", r.Tag, err))
	}
	return nil, "", fmt.Errorf("no pq-readiness release has a deadlines.yaml this stackexpiry can read: %w", errors.Join(skipped...))
}

func get(ctx context.Context, client *http.Client, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }() // read only
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

// File is crypto.yaml as Import's result is stored: a header naming the release, then the file as pq-readiness
// wrote it.
func File(data []byte, tag string) []byte {
	header := "# Crypto deadlines imported from pq-readiness (https://github.com/FarukValjevac/pq-readiness), which maintains them.\n" +
		"# Do not edit: go generate ./internal/deadlines writes this file from the latest pq-readiness release.\n" +
		"# source: " + tag + "\n"
	return append([]byte(header), data...)
}
