// Package github talks to the GitHub REST API and caches GET responses briefly.
package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const cacheTTL = 60 * time.Second

// Error carries GitHub's HTTP status so handlers can pass it on (404, 403, ...).
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("github: %d %s", e.Status, e.Message) }

type Client struct {
	token string
	http  *http.Client
	base  string

	// A map is not safe for concurrent use, and handlers run concurrently,
	// so every access goes through the mutex.
	// shortcut: expired entries are never deleted, fine for one user; add a sweep if it ever serves many.
	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	body    []byte
	expires time.Time
}

func New(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 15 * time.Second},
		base:  "https://api.github.com",
		cache: map[string]cacheEntry{},
	}
}

func (c *Client) HasToken() bool { return c.token != "" }

type Repo struct {
	Name            string `json:"name"`
	FullName        string `json:"full_name"`
	Description     string `json:"description"`
	OpenIssuesCount int    `json:"open_issues_count"`
	Private         bool   `json:"private"`
	Fork            bool   `json:"fork"`
	HTMLURL         string `json:"html_url"`
	Owner           struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type Issue struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	State   string `json:"state"`
	HTMLURL string `json:"html_url"`
	Labels  []struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"labels"`
	Assignee *struct {
		Login string `json:"login"`
	} `json:"assignee"`
	// GitHub returns pull requests from the issues endpoint too; they carry a
	// pull_request object. IsPR is derived from it for the frontend.
	PullRequest *json.RawMessage `json:"pull_request,omitempty"`
	IsPR        bool             `json:"is_pr"`
}

// Repos lists the user's repos. If the token belongs to that user, private
// repos are included too.
func (c *Client) Repos(ctx context.Context, user string) ([]Repo, error) {
	path := "/users/" + url.PathEscape(user) + "/repos?sort=updated"
	if c.token != "" {
		var me struct {
			Login string `json:"login"`
		}
		if err := c.get(ctx, "/user", &me); err == nil && strings.EqualFold(me.Login, user) {
			path = "/user/repos?affiliation=owner&sort=updated"
		}
	}
	return getAll[Repo](ctx, c, path)
}

// Orgs lists the organizations of the token's owner, including private
// memberships, which the public /users/{user}/orgs endpoint hides.
func (c *Client) Orgs(ctx context.Context) ([]string, error) {
	if c.token == "" {
		return nil, nil
	}
	var orgs []struct {
		Login string `json:"login"`
	}
	if err := c.get(ctx, "/user/orgs?per_page=100", &orgs); err != nil {
		return nil, err
	}
	logins := make([]string, len(orgs))
	for i, o := range orgs {
		logins[i] = o.Login
	}
	return logins, nil
}

// OrgRepos lists an organization's repos the token can see.
func (c *Client) OrgRepos(ctx context.Context, org string) ([]Repo, error) {
	return getAll[Repo](ctx, c, "/orgs/"+url.PathEscape(org)+"/repos?sort=updated")
}

// SearchRepos searches all of GitHub, best matches first.
// shortcut: only the first 50 hits, add paging if anyone needs more.
func (c *Client) SearchRepos(ctx context.Context, q string) ([]Repo, error) {
	var res struct {
		Items []Repo `json:"items"`
	}
	err := c.get(ctx, "/search/repositories?per_page=50&q="+url.QueryEscape(q), &res)
	return res.Items, err
}

// Issues lists issues and pull requests. state: open, closed or all.
func (c *Client) Issues(ctx context.Context, owner, repo, state string) ([]Issue, error) {
	all, err := getAll[Issue](ctx, c, fmt.Sprintf("/repos/%s/%s/issues?state=%s",
		url.PathEscape(owner), url.PathEscape(repo), url.QueryEscape(state)))
	// range gives a copy of each element, so we index to change the original.
	for i := range all {
		all[i].IsPR = all[i].PullRequest != nil
	}
	return all, err
}

// PutFile creates or updates a file via the Contents API and returns the commit URL.
func (c *Client) PutFile(ctx context.Context, owner, repo, path, message string, content []byte) (string, error) {
	apiPath := fmt.Sprintf("/repos/%s/%s/contents/%s", url.PathEscape(owner), url.PathEscape(repo), path)

	// Updating an existing file requires its current blob SHA.
	var existing struct {
		SHA string `json:"sha"`
	}
	err := c.do(ctx, http.MethodGet, apiPath, nil, &existing)
	var ghErr *Error
	if err != nil && !(errors.As(err, &ghErr) && ghErr.Status == http.StatusNotFound) {
		return "", err
	}

	body := map[string]string{
		"message": message,
		"content": base64.StdEncoding.EncodeToString(content),
	}
	if existing.SHA != "" {
		body["sha"] = existing.SHA
	}
	var res struct {
		Commit struct {
			HTMLURL string `json:"html_url"`
		} `json:"commit"`
	}
	if err := c.do(ctx, http.MethodPut, apiPath, body, &res); err != nil {
		return "", err
	}
	return res.Commit.HTMLURL, nil
}

// getAll follows pages of 100 until a short page comes back.
// It is a function, not a method, because Go methods cannot have type parameters.
func getAll[T any](ctx context.Context, c *Client, path string) ([]T, error) {
	var all []T
	for page := 1; ; page++ {
		var batch []T
		if err := c.get(ctx, fmt.Sprintf("%s&per_page=100&page=%d", path, page), &batch); err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < 100 || page == 10 { // stop at 1000 items
			return all, nil
		}
	}
}

// get is a cached GET.
func (c *Client) get(ctx context.Context, path string, v any) error {
	c.mu.Lock()
	e, ok := c.cache[path]
	c.mu.Unlock()
	if ok && time.Now().Before(e.expires) {
		return json.Unmarshal(e.body, v)
	}

	body, err := c.raw(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.cache[path] = cacheEntry{body: body, expires: time.Now().Add(cacheTTL)}
	c.mu.Unlock()
	return json.Unmarshal(body, v)
}

// do is an uncached request with a JSON body.
func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var reqBody io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}
	body, err := c.raw(ctx, method, path, reqBody)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

func (c *Client) raw(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		var msg struct {
			Message string `json:"message"`
		}
		json.Unmarshal(b, &msg)
		if res.Header.Get("X-RateLimit-Remaining") == "0" {
			msg.Message = "Rate-Limit erreicht"
			if reset, err := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
				msg.Message += ", wieder frei um " + time.Unix(reset, 0).Format("15:04")
			}
			if c.token == "" {
				msg.Message += ". Mit GITHUB_TOKEN in .env gilt ein Limit von 5000/h statt 60/h."
			}
		}
		return nil, &Error{Status: res.StatusCode, Message: msg.Message}
	}
	return b, nil
}
