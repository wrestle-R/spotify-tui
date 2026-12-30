package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/wrestle-R/Spotify-Tui/go/internal/auth"
	"github.com/wrestle-R/Spotify-Tui/go/internal/config"
)

func TestFirstRunWalkthrough(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	p := config.Paths{Config: t.TempDir(), State: t.TempDir()}
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	m := New(cfg, p, auth.New(cfg, p), nil, nil)
	m.width, m.height = 40, 15
	check := func(parts ...string) {
		t.Helper()
		view := ansi.Strip(m.View())
		for _, s := range parts {
			if !strings.Contains(view, s) {
				t.Fatalf("missing %q in\n%s", s, view)
			}
		}
	}
	check("developer.spotify.com/dashboard", cfg.RedirectURI, "client ID", "Ctrl-C")
	m, _ = key(m, tea.KeyEnter)
	check("32", "client ID")
	m.input = strings.Repeat("b", 32)
	m, _ = key(m, tea.KeyEnter)
	saved, err := config.Load(p)
	if err != nil || saved.ClientID != strings.Repeat("b", 32) {
		t.Fatal("client ID not saved")
	}
	check("L", "browser", "spotify-tui provider-key", "Spotify TUI Local")
	m, _ = key(m, tea.KeyEsc)
	check("LIBRARY")
	m, _ = runeKey(m, 'S')
	check("Spotify TUI Local", "I  Install Soloist")
	pasted, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("I"), Paste: true})
	if cmd != nil || pasted.(Model).installing {
		t.Fatal("paste triggered download")
	}
	m, cmd = runeKey(m, 'I')
	if cmd == nil {
		t.Fatal("install key did nothing")
	}
	check("Downloading")
	if _, cmd = runeKey(m, 'I'); cmd != nil {
		t.Fatal("duplicate download")
	}
	m.cancelWork()
	updated, _ := m.Update(soloistInstalledMsg{err: os.ErrPermission})
	m = updated.(Model)
	check("spotify-tui install-soloist")
	m, _ = key(m, tea.KeyEsc)
	saved.SoloistPath, err = os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err = config.Save(p, saved); err != nil {
		t.Fatal(err)
	}
	m, _ = runeKey(m, 'S')
	check("Soloist is installed")
}
