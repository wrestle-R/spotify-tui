package ipc

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrestle-R/Spotify-Tui/go/internal/auth"
	"github.com/wrestle-R/Spotify-Tui/go/internal/config"
	"github.com/zalando/go-keyring"
)

func TestConnectWithRemovedSoloistGivesRepairCommand(t *testing.T) {
	keyring.MockInit()
	if err := (auth.Vault{Dir: t.TempDir()}).Put("soloist", "fixture"); err != nil {
		t.Fatal(err)
	}
	d := shortSocketDir(t)
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SoloistPath: filepath.Join(d, "deleted", "soloist"), HelperPath: helper}
	p := config.Paths{Runtime: d, State: d, Data: d}
	err = New(p).Ensure(context.Background(), cfg, p, auth.Vault{})
	if err == nil || !strings.Contains(err.Error(), "spotify-tui install-soloist") {
		t.Fatalf("missing repair suggestion: %v", err)
	}
}
