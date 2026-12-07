package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/FarukValjevac/stackexpiry/internal/testkit"
)

func TestReadList(t *testing.T) {
	got, err := ReadList(strings.NewReader("# systems\n\n  api  \nhttps://github.com/o/r\n#gone\n"))
	if err != nil || !slices.Equal(got, []string{"api", "https://github.com/o/r"}) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestIsGit(t *testing.T) {
	for entry, want := range map[string]bool{
		"https://github.com/o/r": true, "git@github.com:o/r.git": true, "file:///tmp/r": true, "services/api": false, ".": false,
	} {
		if IsGit(entry) != want {
			t.Errorf("IsGit(%q) = %v, want %v", entry, !want, want)
		}
	}
}

func TestFetch(t *testing.T) {
	repo := "file://" + testkit.GitRepo(t, "../cli/testdata/scan-project")
	srcs, errs := Fetch(context.Background(), []string{".", repo, "nothing-here"}, t.TempDir())
	if len(srcs) != 2 || srcs[0].Dir != "." || srcs[1].Name != repo || len(errs) != 1 {
		t.Fatalf("srcs %+v, errs %v", srcs, errs)
	}
}

func TestOrgRepos(t *testing.T) {
	var auth []string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/orgs/acme/repos":
			if r.URL.Query().Get("page") != "1" {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"clone_url": "https://github.com/acme/api.git", "archived": false, "fork": false},
				{"clone_url": "https://github.com/acme/old.git", "archived": true, "fork": false},
				{"clone_url": "https://github.com/acme/lib.git", "archived": false, "fork": true}]`))
		case "/users/someone/repos":
			_, _ = w.Write([]byte(`[{"clone_url": "https://github.com/someone/site.git"}]`))
		default:
			http.NotFound(w, r)
		}
	})
	// CI runs the tests without any network, loopback included, so requests are answered in-process.
	client := &http.Client{Transport: handler{h}}
	ctx := context.Background()

	got, err := OrgRepos(ctx, client, "acme", "secret")
	if err != nil || !slices.Equal(got, []string{"https://github.com/acme/api.git"}) {
		t.Errorf("org: got %q, %v", got, err)
	}
	if len(auth) == 0 || auth[0] != "Bearer secret" {
		t.Errorf("Authorization = %q", auth[0])
	}
	if got, err := OrgRepos(ctx, client, "someone", ""); err != nil || len(got) != 1 {
		t.Errorf("user: got %q, %v", got, err)
	}
	if _, err := OrgRepos(ctx, client, "nobody", ""); err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("unknown name: err = %v", err)
	}
}

// handler is a RoundTripper that answers every request with h, without a network.
type handler struct{ h http.Handler }

func (t handler) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	t.h.ServeHTTP(rec, r)
	return rec.Result(), nil
}
