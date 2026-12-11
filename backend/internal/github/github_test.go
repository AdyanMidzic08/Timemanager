package github

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeGitHub answers the Contents API. existingSHA "" means the file is new.
func fakeGitHub(t *testing.T, existingSHA string, got *map[string]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/me/proj/contents/docs/zeitnachweis.md" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("missing token header")
		}
		switch r.Method {
		case http.MethodGet:
			if existingSHA == "" {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"message":"Not Found"}`))
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"sha": existingSHA})
		case http.MethodPut:
			json.NewDecoder(r.Body).Decode(got)
			w.Write([]byte(`{"commit":{"html_url":"https://github.com/me/proj/commit/abc"}}`))
		}
	}))
}

func TestPutFile(t *testing.T) {
	for _, sha := range []string{"", "oldsha"} {
		var got map[string]string
		srv := fakeGitHub(t, sha, &got)
		c := New("secret")
		c.base = srv.URL

		url, err := c.PutFile(context.Background(), "me", "proj", "docs/zeitnachweis.md", "docs: update time report", []byte("# hi"))
		srv.Close()
		if err != nil {
			t.Fatalf("sha %q: %v", sha, err)
		}
		if url != "https://github.com/me/proj/commit/abc" {
			t.Errorf("url = %q", url)
		}
		if got["sha"] != sha {
			t.Errorf("sent sha %q, want %q", got["sha"], sha)
		}
		if content, _ := base64.StdEncoding.DecodeString(got["content"]); string(content) != "# hi" {
			t.Errorf("content = %q", content)
		}
		if got["message"] != "docs: update time report" {
			t.Errorf("message = %q", got["message"])
		}
	}
}

func TestPutFilePassesErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"Resource not accessible by personal access token"}`))
	}))
	defer srv.Close()
	c := New("secret")
	c.base = srv.URL
	_, err := c.PutFile(context.Background(), "me", "proj", "docs/zeitnachweis.md", "m", nil)
	if e, ok := err.(*Error); !ok || e.Status != 403 {
		t.Errorf("err = %v, want 403 *Error", err)
	}
}

func TestSearchRepos(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/repositories" || r.URL.Query().Get("q") != "vue timer" {
			t.Errorf("got %s", r.URL)
		}
		w.Write([]byte(`{"items":[{"full_name":"a/b","fork":true}]}`))
	}))
	defer srv.Close()
	c := New("")
	c.base = srv.URL
	repos, err := c.SearchRepos(context.Background(), "vue timer")
	if err != nil || len(repos) != 1 || repos[0].FullName != "a/b" || !repos[0].Fork {
		t.Fatalf("repos = %+v, err = %v", repos, err)
	}
}

func TestOrgs(t *testing.T) {
	if orgs, err := New("").Orgs(context.Background()); orgs != nil || err != nil {
		t.Fatalf("without token: %v, %v", orgs, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user/orgs" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"login":"htl-leo-itp"},{"login":"other"}]`))
	}))
	defer srv.Close()
	c := New("secret")
	c.base = srv.URL
	orgs, err := c.Orgs(context.Background())
	if err != nil || len(orgs) != 2 || orgs[0] != "htl-leo-itp" {
		t.Fatalf("orgs = %v, err = %v", orgs, err)
	}
}
