// Package soloist installs Spotify's separate playback engine on explicit request.
package soloist

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wrestle-R/Spotify-Tui/go/internal/config"
)

const Downloads = "https://developer.spotify.com/documentation/soloist/reference/downloads-and-updates"

func Install(ctx context.Context, p config.Paths) (string, error) {
	// Keep the download on Spotify's CDN. Never include the engine in our releases.
	var archive string
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		archive = "soloist_release_x86_64.tar.gz"
	case "darwin/arm64":
		archive = "soloist_release_osx_arm64.tar.gz"
	default:
		return "", errors.New("Soloist setup supports Linux x86_64 and Apple Silicon Macs")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://soloist-builds.spotifycdn.com/"+archive, nil)
	if err != nil {
		return "", err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download Soloist: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Soloist download returned HTTP %d", res.StatusCode)
	}
	return installArchive(ctx, p, res.Body)
}

func installArchive(ctx context.Context, p config.Paths, source io.Reader) (string, error) {
	// Keep executable files separate from pairing data, which logout removes.
	dir := filepath.Join(p.Data, "bin")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
		return "", errors.New("expected a private Soloist bin directory")
	}
	f, err := os.CreateTemp(dir, ".soloist-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	err = extract(source, f)
	closeErr := f.Close()
	if err != nil {
		return "", fmt.Errorf("invalid Soloist download: %w", err)
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err = os.Chmod(f.Name(), 0700); err != nil {
		return "", err
	}
	probe, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(probe, f.Name(), "--version").Output()
	if err != nil || !strings.HasPrefix(string(out), "soloist ") {
		return "", errors.New("downloaded Soloist failed its version check")
	}
	cfg, err := config.Load(p)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "soloist")
	if err = os.Rename(f.Name(), path); err != nil {
		return "", err
	}
	cfg.SoloistPath = path
	if err = config.Save(p, cfg); err != nil {
		return "", fmt.Errorf("Soloist installed, could not save its path: %w", err)
	}
	return path, nil
}

func extract(source io.Reader, dst io.Writer) error {
	const limit = 128 << 20
	gz, err := gzip.NewReader(io.LimitReader(source, limit))
	if err != nil {
		return err
	}
	defer gz.Close()
	data := &io.LimitedReader{R: gz, N: limit}
	tr := tar.NewReader(data)
	found := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Name != "soloist" && h.Name != "./soloist" {
			continue
		}
		if found || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > limit {
			return errors.New("expected one regular soloist executable")
		}
		if _, err = io.Copy(dst, tr); err != nil {
			return err
		}
		found = true
	}
	// Consume the gzip trailer so a truncated download cannot replace a good install.
	if _, err = io.Copy(io.Discard, data); err != nil {
		return err
	}
	if !found || data.N == 0 {
		return errors.New("missing soloist or oversized archive")
	}
	return nil
}
