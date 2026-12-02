package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestThemeColorPersists(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })

	a, _, _ := signedIn(t)
	a.router.Push("/settings")
	var shown *ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		a.View(c)
		shown = c.Theme()
	}, 780, 600)
	waitFor(t, tt, "主题配色")
	tt.Advance(time.Second)

	if shown.Accent != ui.Hex("#005fb8") {
		t.Fatalf("default accent = %v", shown.Accent)
	}
	if err := tt.Click("暮云紫"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if shown.Accent != ui.Hex("#6041ad") || loadSettings().ThemeColor != "violet" {
		t.Fatalf("selected accent = %v, saved = %q", shown.Accent, loadSettings().ThemeColor)
	}
	save(t, tt, "theme-violet")

	// Reopen the same settings from disk while the system uses dark mode.
	a.settings = loadSettings()
	tt.SetDark(true)
	tt.Advance(time.Second)
	if !shown.Dark || shown.Accent != ui.Hex("#c8aaff") {
		t.Fatalf("dark = %v, restored accent = %v", shown.Dark, shown.Accent)
	}
	if err := tt.Click("云海蓝"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if shown.Accent != ui.Hex("#81b9fb") || loadSettings().ThemeColor != "" {
		t.Fatalf("reset accent = %v, saved = %q", shown.Accent, loadSettings().ThemeColor)
	}
}
