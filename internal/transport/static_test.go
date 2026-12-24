package transport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const testPage = `<!doctype html><html><head><title>PokerBagres</title></head><body></body></html>`

func newStaticServer(t *testing.T, publicURL string) *httptest.Server {
	t.Helper()
	files := fstest.MapFS{"index.html": {Data: []byte(testPage)}}
	for _, name := range []string{"favicon.svg", "apple-touch-icon.png", "icon-192.png", "icon-512.png", "icon-maskable-512.png", "og.jpg", "manifest.webmanifest"} {
		// The files as published, so a missing one fails here.
		data, err := os.ReadFile("../../web/public/" + name)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: data}
	}
	srv := httptest.NewServer(Router(Deps{Log: discard, Static: files, PublicURL: publicURL}))
	t.Cleanup(srv.Close)
	return srv
}

func getPage(t *testing.T, url, host string) string {
	t.Helper()
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if ct := resp.Header.Get("Content-Type"); resp.StatusCode != 200 || ct != "text/html; charset=utf-8" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("%s: %d %v", url, resp.StatusCode, resp.Header)
	}
	return string(body)
}

// The preview of an invite is the same for every table, so it tells nothing
// about one, not even whether it exists.
func TestPreviewIsTheSameOnEveryPage(t *testing.T) {
	srv := newStaticServer(t, "https://pokerbagres.example")
	home := getPage(t, srv.URL+"/", "")
	const image = `<meta property="og:image" content="https://pokerbagres.example/og.jpg"`
	if head, _, _ := strings.Cut(home, "</head>"); strings.Count(head, image) != 1 {
		t.Fatalf("no image in the head: %s", home)
	}
	for _, path := range []string{"/m/7K2QM9XA", "/m/7K2Q-M9XA", "/m/nothing", "/new"} {
		if got := getPage(t, srv.URL+path, "evil.example"); got != home {
			t.Errorf("%s differs from /: %s", path, got)
		}
	}
}

func TestPreviewWithoutPublicURL(t *testing.T) {
	srv := newStaticServer(t, "")
	if got := getPage(t, srv.URL+"/m/7K2QM9XA", "evil.example"); got != testPage {
		t.Errorf("page changed: %s", got)
	}
}

// With nosniff, a browser may refuse a file of the wrong type.
func TestStaticContentTypes(t *testing.T) {
	srv := newStaticServer(t, "")
	for path, want := range map[string]string{
		"/favicon.svg": "image/svg+xml", "/apple-touch-icon.png": "image/png", "/icon-192.png": "image/png",
		"/icon-512.png": "image/png", "/icon-maskable-512.png": "image/png", "/og.jpg": "image/jpeg",
		"/manifest.webmanifest": "application/manifest+json",
	} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if got := resp.Header.Get("Content-Type"); resp.StatusCode != 200 || got != want {
			t.Errorf("%s: %d %q, want %q", path, resp.StatusCode, got, want)
		}
	}
}
