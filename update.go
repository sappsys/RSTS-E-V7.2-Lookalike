package rsts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const githubRepo = "sappsys/RSTS-E-V7.2-Lookalike"

var (
	githubLatestAPI = "https://api.github.com/repos/" + githubRepo + "/releases/latest"
	updateHTTP      = &http.Client{Timeout: 60 * time.Second}
)

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

func (r ghRelease) assetURL(name string) string {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.URL
		}
	}
	return ""
}

func (r ghRelease) assetSize(name string) int64 {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.Size
		}
	}
	return 0
}

func releaseAssetName(goos, goarch string) string {
	name := "rsts-" + goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// parseReleaseLevel reads the dash number from V7.2-13 / 7.2-13.
func parseReleaseLevel(v string) (int, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "RSTS/E ")
	v = strings.TrimPrefix(v, "RSTS ")
	v = strings.TrimPrefix(v, "V")
	v = strings.TrimPrefix(v, "v")
	_, rest, ok := strings.Cut(v, "-")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func newerRelease(current, tag string) bool {
	c, ok1 := parseReleaseLevel(current)
	t, ok2 := parseReleaseLevel(tag)
	return ok1 && ok2 && t > c
}

func skipUpdate(args []string) bool {
	if os.Getenv("RSTS_NO_UPDATE") != "" {
		return true
	}
	for _, a := range args {
		switch a {
		case "--no-update", "--version", "-h", "--help":
			return true
		}
	}
	return false
}

func skipBinary(exe string) bool {
	sl := filepath.ToSlash(exe)
	return strings.Contains(sl, "/go-build") || strings.Contains(sl, "/go-run")
}

func looksLikeBinary(goos string, buf []byte) bool {
	if len(buf) < 4 {
		return false
	}
	switch goos {
	case "windows":
		return buf[0] == 'M' && buf[1] == 'Z'
	case "darwin":
		le := buf[0] == 0xcf && buf[1] == 0xfa && buf[2] == 0xed && buf[3] == 0xfe
		be := buf[0] == 0xfe && buf[1] == 0xed && buf[2] == 0xfa && buf[3] == 0xcf
		fat := buf[0] == 0xca && buf[1] == 0xfe && buf[2] == 0xba && buf[3] == 0xbe
		return le || be || fat
	default:
		return buf[0] == 0x7f && buf[1] == 'E' && buf[2] == 'L' && buf[3] == 'F'
	}
}

type selfUpdater struct {
	current  string
	goos     string
	goarch   string
	exe      string
	apiURL   string
	client   *http.Client
	errw     io.Writer
	relaunch func(string) error
}

func maybeSelfUpdate(args []string) {
	if os.Getenv("RSTS_JUST_UPDATED") != "" {
		_ = os.Unsetenv("RSTS_JUST_UPDATED")
		return
	}
	if skipUpdate(args) {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	exe, err = filepath.Abs(exe)
	if err != nil || skipBinary(exe) {
		return
	}
	u := selfUpdater{
		current:  Version,
		goos:     runtime.GOOS,
		goarch:   runtime.GOARCH,
		exe:      exe,
		apiURL:   githubLatestAPI,
		client:   updateHTTP,
		errw:     os.Stderr,
		relaunch: relaunch,
	}
	_ = u.run()
}

func (u *selfUpdater) run() error {
	rel, err := u.fetchLatest()
	if err != nil || !newerRelease(u.current, rel.TagName) {
		return err
	}
	name := releaseAssetName(u.goos, u.goarch)
	url := rel.assetURL(name)
	if url == "" {
		return nil
	}
	fmt.Fprintln(u.errw, "Updating...")
	if err := u.replace(url, rel.assetSize(name)); err != nil {
		fmt.Fprintf(u.errw, "Update failed: %v\n", err)
		return err
	}
	if u.relaunch == nil {
		return nil
	}
	if err := os.Setenv("RSTS_JUST_UPDATED", rel.TagName); err != nil {
		fmt.Fprintf(u.errw, "Update failed: %v\n", err)
		return err
	}
	if err := u.relaunch(u.exe); err != nil {
		_ = os.Unsetenv("RSTS_JUST_UPDATED")
		fmt.Fprintf(u.errw, "Update failed: %v\n", err)
		return err
	}
	return nil
}

func (u *selfUpdater) fetchLatest() (ghRelease, error) {
	var rel ghRelease
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.apiURL, nil)
	if err != nil {
		return rel, err
	}
	req.Header.Set("User-Agent", "rsts/"+SystemRelease)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := u.client.Do(req)
	if err != nil {
		return rel, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return rel, fmt.Errorf("github %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return rel, err
	}
	return rel, nil
}

func (u *selfUpdater) replace(url string, expect int64) error {
	_ = os.Remove(u.exe + ".old")
	dir := filepath.Dir(u.exe)
	tmp, err := os.CreateTemp(dir, ".rsts-update-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "rsts/"+SystemRelease)
	req.Header.Set("Accept", "application/octet-stream")
	resp, err := u.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s", resp.Status)
	}
	n, err := io.Copy(tmp, resp.Body)
	if err != nil {
		return err
	}
	if expect > 0 && n != expect {
		return fmt.Errorf("download size %d, expected %d", n, expect)
	}
	if n < 4 {
		return fmt.Errorf("download too small")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(tmp, head); err != nil {
		return err
	}
	if !looksLikeBinary(u.goos, head) {
		return fmt.Errorf("download is not a %s binary", u.goos)
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if st, err := os.Stat(u.exe); err == nil {
		_ = tmp.Chmod(st.Mode())
	} else {
		_ = tmp.Chmod(0o755)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := installBinary(tmpName, u.exe); err != nil {
		return err
	}
	tmpName = "" // installed; do not remove
	return nil
}

func installBinary(tmp, exe string) error {
	if runtime.GOOS == "windows" {
		old := exe + ".old"
		_ = os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			return err
		}
		if err := os.Rename(tmp, exe); err != nil {
			_ = os.Rename(old, exe)
			return err
		}
		return nil
	}
	return os.Rename(tmp, exe)
}
