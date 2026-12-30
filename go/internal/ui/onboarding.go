package ui

import (
	"context"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wrestle-R/Spotify-Tui/go/internal/config"
	"github.com/wrestle-R/Spotify-Tui/go/internal/soloist"
	"github.com/wrestle-R/Spotify-Tui/go/internal/spotify"
)

func (m Model) accountView() string {
	hint := muted.Render("Use the public ID, never the secret.")
	if m.noticeKind == "error" {
		hint = errorStyle.Render(plainFit(m.status, m.width))
	}
	return bounded([]string{
		active.Render("spotify tui   /   Set up your library"), "",
		bright.Render("1  Create a Spotify Web API app"),
		"https://developer.spotify.com/dashboard", "",
		bright.Render("2  Save this redirect URI"),
		spotify.Clean(m.Cfg.RedirectURI), "",
		bright.Render("3  Paste your public client ID"),
		m.inputLine(m.width), hint, "",
		active.Render("Enter  Save and continue") + "   Ctrl-C  Quit",
		muted.Render("Try it first with spotify-tui --demo"),
	}, m.width, m.height)
}

// A running player can outlive an install-soloist command in another terminal.
func (m *Model) refreshSoloist() {
	if m.Paths.Config != "" {
		if cfg, err := config.Load(m.Paths); err == nil && cfg.ClientID == m.Cfg.ClientID {
			m.Cfg.SoloistPath = cfg.SoloistPath
		}
	}
}

func (m *Model) openSetup() {
	m.refreshSoloist()
	m.inputMode = "guide"
	_, err := exec.LookPath(m.Cfg.SoloistPath)
	m.missingSoloist = err != nil
}

func (m Model) setupView() string {
	engine := "Soloist is installed"
	if m.missingSoloist {
		engine = "I  Install Soloist from Spotify"
	}
	if m.installing {
		engine = "Downloading Soloist from Spotify…"
	}
	pairing := "Select Spotify TUI Local in Spotify."
	if m.player.Connected && m.player.LoggedIn {
		pairing = "Paired. Press Esc to pick a song."
	}
	notice := plainFit(m.status, m.width)
	if m.noticeKind == "error" {
		notice = errorStyle.Render(notice)
	}
	return bounded([]string{
		active.Render("spotify tui   /   Setup      Esc  Back"), "",
		bright.Render("1  Library"),
		"L  Sign in through your browser", "",
		bright.Render("2  Local audio · Spotify Premium"),
		engine, "Get your personal key at",
		"developer.spotify.com/dashboard/soloist",
		"In another terminal, run",
		active.Render("spotify-tui provider-key"), "",
		bright.Render("c  Connect the player"), pairing,
		notice,
	}, m.width, m.height)
}

type soloistInstalledMsg struct {
	path string
	err  error
}

func (m Model) setupKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Paste {
		return m, nil
	}
	switch msg.String() {
	case "esc", "S":
		m.inputMode = ""
	case "q", "Q", "L", "c":
		if msg.String() == "c" && m.installing {
			return m, nil
		}
		m.inputMode = ""
		next, cmd := m.updateKey(msg)
		m = next.(Model)
		m.inputMode = "guide"
		return m, cmd
	case "I":
		if !m.missingSoloist || m.installing || m.updating {
			return m, nil
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.installCancel = cancel
		m.installing = true
		return m, func() tea.Msg {
			defer cancel()
			path, err := soloist.Install(ctx, m.Paths)
			return soloistInstalledMsg{path, err}
		}
	}
	return m, nil
}
