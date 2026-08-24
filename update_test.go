package rsts

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseReleaseLevel(t *testing.T) {
	cases := []struct {
		in     string
		want   int
		wantOK bool
	}{
		{"7.2-13", 13, true},
		{"V7.2-13", 13, true},
		{"v7.2-14", 14, true},
		{"RSTS V7.2-10", 10, true},
		{"RSTS/E V7.2-12", 12, true},
		{"7.2", 0, false},
		{"", 0, false},
		{"V9.0-1", 1, true},
	}
	for _, c := range cases {
		got, ok := parseReleaseLevel(c.in)
		if ok != c.wantOK || got != c.want {
			t.Errorf("%q: got %d %v, want %d %v", c.in, got, ok, c.want, c.wantOK)
		}
	}
}

func TestNewerRelease(t *testing.T) {
	if !newerRelease("7.2-13", "V7.2-14") {
		t.Fatal("14 should be newer than 13")
	}
	if newerRelease("7.2-14", "V7.2-13") {
		t.Fatal("13 is not newer than 14")
	}
	if newerRelease("7.2-13", "V7.2-13") {
		t.Fatal("same tag is not newer")
	}
	if newerRelease("nope", "V7.2-14") {
		t.Fatal("garbage current should not update")
	}
}

func TestReleaseAssetName(t *testing.T) {
	if g := releaseAssetName("linux", "amd64"); g != "rsts-linux-amd64" {
		t.Fatal(g)
	}
	if g := releaseAssetName("darwin", "arm64"); g != "rsts-darwin-arm64" {
		t.Fatal(g)
	}
	if g := releaseAssetName("windows", "amd64"); g != "rsts-windows-amd64.exe" {
		t.Fatal(g)
	}
}

func TestSkipUpdate(t *testing.T) {
	t.Setenv("RSTS_NO_UPDATE", "")
	if skipUpdate(nil) {
		t.Fatal("should check by default")
	}
	if !skipUpdate([]string{"--version"}) {
		t.Fatal("--version")
	}
	if !skipUpdate([]string{"--disk", "x", "--help"}) {
		t.Fatal("--help")
	}
	if !skipUpdate([]string{"--no-update"}) {
		t.Fatal("--no-update")
	}
	t.Setenv("RSTS_NO_UPDATE", "1")
	if !skipUpdate(nil) {
		t.Fatal("RSTS_NO_UPDATE")
	}
}

func TestSkipBinary(t *testing.T) {
	if !skipBinary("/tmp/go-build123/b001/exe/rsts") {
		t.Fatal("go run")
	}
	if skipBinary("/usr/local/bin/rsts") {
		t.Fatal("real binary")
	}
}

func TestLooksLikeBinary(t *testing.T) {
	if !looksLikeBinary("linux", []byte{0x7f, 'E', 'L', 'F'}) {
		t.Fatal("elf")
	}
	if !looksLikeBinary("windows", []byte{'M', 'Z', 0, 0}) {
		t.Fatal("mz")
	}
	if !looksLikeBinary("darwin", []byte{0xcf, 0xfa, 0xed, 0xfe}) {
		t.Fatal("mach-o")
	}
	if looksLikeBinary("linux", []byte("<!do")) {
		t.Fatal("html")
	}
}

func TestSelfUpdateDownloadsAndReplaces(t *testing.T) {
	t.Setenv("RSTS_JUST_UPDATED", "")
	payload := append([]byte{0x7f, 'E', 'L', 'F'}, bytesOf('N', 64)...)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			body, _ := json.Marshal(ghRelease{
				TagName: "V7.2-99",
				Assets: []struct {
					Name string `json:"name"`
					URL  string `json:"browser_download_url"`
					Size int64  `json:"size"`
				}{
					{Name: "rsts-linux-amd64", URL: srv.URL + "/rsts-linux-amd64", Size: int64(len(payload))},
				},
			})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
		case "/rsts-linux-amd64":
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	exe := filepath.Join(dir, "rsts")
	if err := os.WriteFile(exe, []byte("old-binary-contents"), 0o755); err != nil {
		t.Fatal(err)
	}

	var relaunched string
	var log strings.Builder
	u := selfUpdater{
		current:  "7.2-13",
		goos:     "linux",
		goarch:   "amd64",
		exe:      exe,
		apiURL:   srv.URL + "/releases/latest",
		client:   srv.Client(),
		errw:     &log,
		relaunch: func(path string) error { relaunched = path; return nil },
	}
	if err := u.run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "Updating...") {
		t.Fatalf("wanted Updating...: %q", log.String())
	}
	if relaunched != exe {
		t.Fatalf("relaunch path %q", relaunched)
	}
	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("binary not replaced: %q", got)
	}
	if os.Getenv("RSTS_JUST_UPDATED") != "V7.2-99" {
		t.Fatal("expected RSTS_JUST_UPDATED after replace")
	}
}

func TestSelfUpdateSkipsWhenCurrentIsNewer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"tag_name":"V7.2-13","assets":[]}`)
	}))
	defer srv.Close()
	var log strings.Builder
	u := selfUpdater{
		current: "7.2-14",
		goos:    "linux",
		goarch:  "amd64",
		exe:     filepath.Join(t.TempDir(), "rsts"),
		apiURL:  srv.URL,
		client:  srv.Client(),
		errw:    &log,
		relaunch: func(string) error {
			t.Fatal("should not relaunch")
			return nil
		},
	}
	if err := u.run(); err != nil {
		t.Fatal(err)
	}
	if log.Len() != 0 {
		t.Fatalf("unexpected output %q", log.String())
	}
}

func TestSelfUpdateRejectsHTML(t *testing.T) {
	html := []byte("<!DOCTYPE html>not a binary")
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "latest") {
			body, _ := json.Marshal(map[string]any{
				"tag_name": "V7.2-99",
				"assets": []map[string]any{
					{"name": "rsts-linux-amd64", "browser_download_url": srv.URL + "/a", "size": len(html)},
				},
			})
			_, _ = w.Write(body)
			return
		}
		_, _ = w.Write(html)
	}))
	defer srv.Close()
	exe := filepath.Join(t.TempDir(), "rsts")
	_ = os.WriteFile(exe, []byte("old"), 0o755)
	var log strings.Builder
	u := selfUpdater{
		current:  "7.2-13",
		goos:     "linux",
		goarch:   "amd64",
		exe:      exe,
		apiURL:   srv.URL + "/latest",
		client:   srv.Client(),
		errw:     &log,
		relaunch: func(string) error { t.Fatal("relaunch"); return nil },
	}
	if err := u.run(); err == nil {
		t.Fatal("expected failure")
	}
	if !strings.Contains(log.String(), "Updating...") || !strings.Contains(log.String(), "Update failed") {
		t.Fatalf("log: %q", log.String())
	}
	got, _ := os.ReadFile(exe)
	if string(got) != "old" {
		t.Fatal("left the old binary alone")
	}
}
