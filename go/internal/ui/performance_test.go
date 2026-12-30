package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/wrestle-R/Spotify-Tui/go/internal/spotify"
)

var benchmarkFrame string

func BenchmarkPlayer(b *testing.B) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	b.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	for _, tc := range []struct {
		name    string
		w, h, n int
	}{
		{"normal", 110, 30, 40}, {"wide", 200, 55, 40}, {"largeLibrary", 110, 30, 5000}, {"narrow", 60, 22, 5000}, {"search", 90, 27, 40}, {"shortSearch", 60, 22, 40}, {"pastedSearch", 60, 22, 40}, {"shortcuts", 110, 30, 40},
	} {
		b.Run(tc.name, func(b *testing.B) {
			m := fixture()
			m.width, m.height = tc.w, tc.h
			m.playlists = make([]spotify.Playlist, tc.n)
			for i := range m.playlists {
				m.playlists[i].Name = fmt.Sprintf("Playlist %04d", i)
			}
			m.sidebar = false
			for i := range m.tracks {
				t := &m.tracks[i]
				t.Name = fmt.Sprintf("Evening in the city 日本語 %d", i)
				t.Artists = append(t.Artists, struct {
					Name string `json:"name"`
				}{"Example artist"})
				t.DurationMS = 205000
			}
			if tc.name == "search" || tc.name == "shortSearch" || tc.name == "pastedSearch" {
				m.search()
				m.input = "evening"
				if tc.name == "pastedSearch" {
					m.input = strings.Repeat("a日", 256)
				}
				m.cursor = len([]rune(m.input))
			}
			m.help = tc.name == "shortcuts"
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if m.inputMode == "" && !m.help {
					m, _ = key(m, tea.KeyDown)
					if m.selected == 99 {
						m, _ = key(m, tea.KeyHome)
					}
				}
				benchmarkFrame = m.View()
			}
		})
	}
}

func BenchmarkSwitchCached(b *testing.B) {
	m := fixture()
	m.loadedAt = time.Now()
	m.rememberView()
	m.view = "playlist"
	m.playlistID = "other"
	m.rememberView()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if m.open("liked", "Liked songs", "") != nil || m.open("playlist", "Playlist", "other") != nil {
			b.Fatal("missed cache")
		}
	}
}

func BenchmarkExplore(b *testing.B) {
	m := fixture()
	for i, t := range m.tracks {
		m.history.Listening = append(m.history.Listening, listeningEntry{Track: t, Plays: i%7 + 1})
	}
	cmd := m.loadRows("explore", "", 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(cmd().(rowsMsg).tracks) != 50 {
			b.Fatal("expected 50 songs")
		}
	}
}
