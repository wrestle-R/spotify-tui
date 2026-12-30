package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/wrestle-R/Spotify-Tui/go/internal/spotify"
)

func TestOversizedCollectionKeepsOtherViewsWarm(t *testing.T) {
	m := fixture()
	m.selected = 12
	m.open("playlist", "Huge", "big")
	next, _ := m.Update(rowsMsg{generation: m.generation, tracks: make([]spotify.Track, 20001)})
	m = next.(Model)
	if cmd := m.open("liked", "Liked songs", ""); cmd != nil || m.selected != 12 || len(m.tracks) != 100 {
		t.Fatal("oversized playlist evicted the cached liked songs")
	}
	if m.open("playlist", "Huge", "big") == nil {
		t.Fatal("oversized playlist should not be retained")
	}
	m.cancelWork()
}

func TestExpiredCollectionReloads(t *testing.T) {
	m := fixture()
	m.loadedAt = time.Now().Add(-16 * time.Minute)
	m.open("playlist", "Other", "other")
	if m.open("liked", "Liked songs", "") == nil {
		t.Fatal("expired liked songs were reused")
	}
	m.cancelWork()
}

func TestSearchWindowKeepsWholeCharacters(t *testing.T) {
	for _, s := range []string{"e\u0301", "👩‍💻", "🇮🇳", "日本語"} {
		m := fixture()
		m.search()
		m.input = strings.Repeat(s, 40) + "tail"
		m.cursor = len([]rune(m.input))
		line := ansi.Strip(m.inputLine(8))
		if line != "tail " {
			t.Errorf("left a broken cluster before the cursor: %q", line)
		}
	}
}

func TestExplorePrioritiesAndHistoryOrder(t *testing.T) {
	m := fixture()
	a, b, c := m.tracks[0], m.tracks[1], m.tracks[2]
	history := []listeningEntry{{a, 1}, {b, 5}, {c, 5}}
	for _, tc := range []struct {
		warning string
		want    []spotify.Track
	}{
		{"", []spotify.Track{a, c, b}}, {"fallback", []spotify.Track{b, c, a}},
	} {
		got := exploreTracks(spotify.Collection{Tracks: []spotify.Track{{URI: "local"}, a, a, c}, Warning: tc.warning}, history)
		if len(got) != len(tc.want) {
			t.Fatalf("unexpected ranking: %v", got)
		}
		for i, v := range got {
			if v.URI != tc.want[i].URI {
				t.Fatalf("unexpected order at %d: %v", i, got)
			}
		}
		if history[0].Track.URI != a.URI {
			t.Fatal("sorting changed saved history order")
		}
	}
}

func TestPlayerRowsFillTerminal(t *testing.T) {
	m := fixture()
	m.height = 24
	m.playlists[0].Name = "\x1b[31mWide 🇮🇳\nplaylist"
	for i := range m.tracks {
		m.tracks[i].Name = strings.Repeat("Ae\u0301日本👩‍💻", 10)
		m.tracks[i].Artists = append(m.tracks[i].Artists, struct {
			Name string `json:"name"`
		}{"\rartist\x1b[31m"})
	}
	for _, w := range []int{40, 53, 54, 60, 79, 80, 81, 98, 110, 200} {
		m.width = w
		for _, mode := range []string{"songs", "library", "history", "loading"} {
			m.sidebar = mode == "library"
			m.loading = mode == "loading"
			m.inputMode = ""
			if mode == "history" {
				m.search()
				m.history.Searches = []string{"日本語"}
			}
			rows := strings.Split(m.View(), "\n")
			if len(rows) != m.height {
				t.Fatalf("got %d rows", len(rows))
			}
			for i, r := range rows {
				if ansi.StringWidth(r) != w || strings.Contains(r, "\x1b[31m") {
					t.Fatalf("%s at %d, row %d: %q", mode, w, i, r)
				}
			}
		}
	}
}

func TestShortcutsFollowResizeAndReleaseMode(t *testing.T) {
	m := fixture()
	m.help = true
	m.width, m.height = 110, 30
	if !strings.Contains(m.View(), "Esc") {
		t.Fatal("missing dismiss key")
	}
	m.helpHeld = true
	if !strings.Contains(m.View(), "release to close") {
		t.Fatal("stale instructions after key hold")
	}
	m.width = 60
	if !strings.Contains(m.View(), "Enlarge the terminal") {
		t.Fatal("old panel after resize")
	}
	m.width = 110
	m.helpHeld = false
	if strings.Contains(m.View(), "release to close") {
		t.Fatal("stale hold hint after resize")
	}
}
