package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

var (
	widgetReleaseTag    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	companionReleaseTag = regexp.MustCompile(`^companion-v[0-9]+\.[0-9]+\.[0-9]+$`)
)

// Read all pages: a newer release may belong to the other component, and a
// platform's newest available download may be on an earlier companion release.
func fetchReleases(ctx context.Context, client *http.Client, endpoint string) ([]githubRelease, error) {
	var releases []githubRelease
	for page := 1; ; page++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet,
			fmt.Sprintf("%s?per_page=100&page=%d", endpoint, page), nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Accept", "application/vnd.github+json")
		request.Header.Set("User-Agent", "White-Raven-Companion")
		response, err := client.Do(request)
		if err != nil {
			return nil, fmt.Errorf("fetch GitHub releases: %w", err)
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			return nil, fmt.Errorf("fetch GitHub releases: %s", response.Status)
		}
		var batch []githubRelease
		err = json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&batch)
		response.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read GitHub releases: %w", err)
		}
		releases = append(releases, batch...)
		if len(batch) < 100 {
			return releases, nil
		}
	}
}
