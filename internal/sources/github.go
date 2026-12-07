package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// GitHubAPI is the base URL of the GitHub REST API; tests point it to a local server.
var GitHubAPI = "https://api.github.com"

// OrgRepos lists the clone URLs of every repository of a GitHub organisation, or of a user when no organisation
// has that name. Archived repositories and forks are left out. token may be empty; with one, private repositories
// the token can read are listed too, and the rate limit is higher.
func OrgRepos(ctx context.Context, client *http.Client, name, token string) ([]string, error) {
	urls, err := listRepos(ctx, client, "/orgs/"+url.PathEscape(name)+"/repos?type=all", token)
	if errors.Is(err, errNotFound) {
		urls, err = listRepos(ctx, client, "/users/"+url.PathEscape(name)+"/repos?type=owner", token)
	}
	if errors.Is(err, errNotFound) {
		return nil, fmt.Errorf("no GitHub organisation or user named %s", name)
	}
	return urls, err
}

var errNotFound = errors.New("not found")

type repo struct {
	CloneURL string `json:"clone_url"`
	Archived bool   `json:"archived"`
	Fork     bool   `json:"fork"`
}

func listRepos(ctx context.Context, client *http.Client, path, token string) ([]string, error) {
	var urls []string
	for page := 1; ; page++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, GitHubAPI+path+"&per_page=100&page="+strconv.Itoa(page), http.NoBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var repos []repo
		switch {
		case resp.StatusCode == http.StatusNotFound:
			err = errNotFound
		case resp.StatusCode != http.StatusOK:
			err = fmt.Errorf("GitHub API: %s for %s", resp.Status, path)
		default:
			err = json.NewDecoder(resp.Body).Decode(&repos)
		}
		_ = resp.Body.Close() // read only
		if err != nil {
			return nil, err
		}
		for _, r := range repos {
			if !r.Archived && !r.Fork {
				urls = append(urls, r.CloneURL)
			}
		}
		if len(repos) < 100 {
			return urls, nil
		}
	}
}
