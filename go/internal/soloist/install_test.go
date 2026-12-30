package soloist

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"github.com/wrestle-R/Spotify-Tui/go/internal/config"
	"os"
	"path/filepath"
	"testing"
)

func archive(t *testing.T, name, body string, kind byte) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	a := tar.NewWriter(z)
	if err := a.WriteHeader(&tar.Header{Name: name, Typeflag: kind, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRepairKeepsConfigAndRejectsBrokenReplacements(t *testing.T) {
	p := config.Paths{Data: t.TempDir(), Config: t.TempDir()}
	cfg := config.Config{SoloistPath: "/deleted/soloist", ClientID: "fixture", HelperPath: "custom", AllowFileToken: true}
	if err := config.Save(p, cfg); err != nil {
		t.Fatal(err)
	}
	const body = "#!/bin/sh\necho 'soloist test'\n"
	valid := archive(t, "soloist", body, tar.TypeReg)
	path, err := installArchive(context.Background(), p, bytes.NewReader(valid))
	if err != nil {
		t.Fatal(err)
	}
	cfg.SoloistPath = filepath.Join(p.Data, "bin", "soloist")
	if path != cfg.SoloistPath {
		t.Fatal(path)
	}
	for _, bad := range [][]byte{valid[:len(valid)-5], archive(t, "../soloist", body, tar.TypeReg), archive(t, "soloist", "", tar.TypeSymlink), archive(t, "soloist", "broken", tar.TypeReg)} {
		if _, err := installArchive(context.Background(), p, bytes.NewReader(bad)); err == nil {
			t.Fatal("accepted bad archive")
		}
		if b, err := os.ReadFile(path); err != nil || string(b) != body {
			t.Fatal("lost working executable")
		}
		if got, err := config.Load(p); err != nil || got != cfg {
			t.Fatal("unexpected config changes")
		}
	}
}
