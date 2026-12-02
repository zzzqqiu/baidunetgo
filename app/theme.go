package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// palette holds the Mica backdrop and the surfaces for application-specific controls.
type palette struct {
	Sidebar  ui.Color // solid fallback for the window material
	Tint     ui.Color // the lighter end of the fallback backdrop
	Card     ui.Color // dialogs, menus and popovers
	Group    ui.Color // rounded groups on the content: settings, summaries
	Control  ui.Color // the face of quiet buttons, fields and segmented tracks
	Raised   ui.Color // the thumb of segmented controls
	Hover    ui.Color // rows under the pointer
	Stripe   ui.Color // every other row of a list
	Selected ui.Color // chosen rows while their list has not the focus
	Scrim    ui.Color // behind dialogs and previews
	Hairline ui.Color // separators and outlines
	Faint    ui.Color // the quietest text: section titles, units, hints
	Shadow   ui.Color // under dialogs, menus and thumbs
	Folder   ui.Color
	VIP      ui.Color // membership labels
}

var (
	lightPalette = palette{
		Sidebar:  ui.Hex("#e3eaf4"),
		Tint:     ui.Hex("#f2f4f9"),
		Card:     ui.Hex("#ffffff"),
		Group:    ui.Hex("#ffffff"),
		Control:  ui.Hex("#e9edf3"),
		Raised:   ui.Hex("#ffffff"),
		Hover:    ui.RGBA(26, 55, 97, 0.06),
		Stripe:   ui.RGBA(26, 55, 97, 0.025),
		Selected: ui.Hex("#dce9fa"),
		Scrim:    ui.RGBA(13, 23, 39, 0.32),
		Hairline: ui.Hex("#dce2ec"),
		Faint:    ui.Hex("#647287"),
		Shadow:   ui.RGBA(22, 43, 80, 0.16),
		Folder:   ui.Hex("#417fc3"),
		VIP:      ui.Hex("#895b12"),
	}
	darkPalette = palette{
		Sidebar:  ui.Hex("#161f2d"),
		Tint:     ui.Hex("#222d3d"),
		Card:     ui.Hex("#273345"),
		Group:    ui.Hex("#212b3a"),
		Control:  ui.Hex("#303c50"),
		Raised:   ui.Hex("#42526b"),
		Hover:    ui.RGBA(218, 231, 255, 0.075),
		Stripe:   ui.RGBA(218, 231, 255, 0.035),
		Selected: ui.Hex("#2d4363"),
		Scrim:    ui.RGBA(7, 11, 19, 0.6),
		Hairline: ui.Hex("#344155"),
		Faint:    ui.Hex("#a0aec3"),
		Shadow:   ui.RGBA(0, 0, 0, 0.5),
		Folder:   ui.Hex("#73adf1"),
		VIP:      ui.Hex("#ffcc76"),
	}
	micaThemes = []micaColorTheme{
		newMicaTheme("", "云海蓝", "#005fb8", "#81b9fb", "#102340"),
		newMicaTheme("jade", "青岚绿", "#00674e", "#66d9b2", "#0d2d23"),
		newMicaTheme("violet", "暮云紫", "#6041ad", "#c8aaff", "#261640"),
		newMicaTheme("amber", "晚霞橙", "#9b471c", "#ffbb85", "#3f2311"),
		newMicaTheme("rose", "玫瑰粉", "#a53366", "#f8a8cc", "#401128"),
	}
)

type micaColorTheme struct {
	id, name    string
	config      *theme.Config
	light, dark palette
}

// micaThemeFor also accepts settings from before the color picker was introduced.
func micaThemeFor(id string) *micaColorTheme {
	return &micaThemes[micaThemeIndex(id)]
}

func micaThemeIndex(id string) int {
	for i := range micaThemes {
		if micaThemes[i].id == id {
			return i
		}
	}
	return 0
}

func newMicaTheme(id, name, lightAccent, darkAccent, darkInk string) micaColorTheme {
	light, dark := theme.Light(), theme.Dark()
	lp, dp := lightPalette, darkPalette
	light.BgLayout, dark.BgLayout = ui.Hex("#f7f9fc"), ui.Hex("#1b2433")
	light.Text, dark.Text = ui.Hex("#172437"), ui.Hex("#edf3ff")
	light.TextSecondary, dark.TextSecondary = ui.Hex("#4c5d73"), ui.Hex("#b8c5d9")
	light.Primary, dark.Primary = ui.Hex(lightAccent), ui.Hex(darkAccent)
	light.PrimaryForeground, dark.PrimaryForeground = ui.Hex("#ffffff"), ui.Hex(darkInk)
	black, white := ui.Hex("#000000"), ui.Hex("#ffffff")
	light.PrimaryHover, dark.PrimaryHover = light.Primary.Mix(black, 0.12), dark.Primary.Mix(white, 0.23)
	light.PrimaryActive, dark.PrimaryActive = light.Primary.Mix(black, 0.23), dark.Primary.Mix(black, 0.14)
	light.Error, dark.Error = ui.Hex("#ad232d"), ui.Hex("#ffa1a7")
	light.Warning, dark.Warning = lp.VIP, dp.VIP
	light.Success, dark.Success = ui.Hex("#167148"), ui.Hex("#76d9a9")
	for _, pair := range []struct {
		t *theme.Tokens
		p *palette
	}{{light, &lp}, {dark, &dp}} {
		t, p := pair.t, pair.p
		if id != "" {
			tintSurfaces(t, p)
		}
		t.BgBase, t.BgContainer, t.BgContainerSecondary, t.BgElevated = p.Sidebar, p.Group, t.BgLayout, p.Card
		t.BgMask, t.Split, t.Border, t.BorderSecondary = p.Scrim, p.Hairline, p.Hairline, p.Hairline
		t.Fill, t.FillSecondary, t.FillTertiary = t.Text.Alpha(0.14), p.Hover, p.Control
		t.TextTertiary, t.TextQuaternary, t.TextPlaceholder, t.TextHeading = p.Faint, p.Faint, p.Faint, t.Text
		t.PrimaryBg, t.Info, t.Link = t.Primary.Alpha(0.18), t.Primary, t.Primary
		t.BorderRadius, t.BorderRadiusSM, t.BorderRadiusLG, t.FontSize = 8, 6, 12, 13
	}
	cfg := theme.NewConfig(*light, *dark)
	for _, dark := range []bool{false, true} {
		t := cfg.Theme(dark)
		t.Selection = t.Accent.Alpha(0.24)
	}
	return micaColorTheme{id: id, name: name, config: cfg, light: lp, dark: dp}
}

func tintSurfaces(t *theme.Tokens, p *palette) {
	accent := t.Primary
	t.BgLayout = t.BgLayout.Mix(accent, 0.035)
	p.Sidebar = p.Sidebar.Mix(accent, 0.11)
	p.Tint = p.Tint.Mix(accent, 0.065)
	p.Card = p.Card.Mix(accent, 0.025)
	p.Group = p.Group.Mix(accent, 0.025)
	p.Control = p.Control.Mix(accent, 0.055)
	p.Hairline = p.Hairline.Mix(accent, 0.10)
	p.Selected = p.Tint.Mix(accent, 0.21)
	p.Folder = accent
}

// apply uses the chosen color and follows the system's light or dark appearance.
func (m *micaColorTheme) apply(c *ui.Context) (*ui.Theme, *palette) {
	m.config.Apply(c)
	if c.Theme().Dark {
		return c.Theme(), &m.dark
	}
	return c.Theme(), &m.light
}

// micaBackdrop leaves the platform material visible, with a tinted fallback
// for platforms and window settings that don't provide it.
func micaBackdrop(c *ui.Context, t *ui.Theme, p *palette) {
	if c.Vibrancy() {
		// Allow the native material to show through a subtle hint of the accent.
		c.Root().Background(t.Accent.Alpha(0.065))
		return
	}
	c.Root().Background(p.Sidebar).LinearGradient(ui.LinearGradient{From: p.Tint, To: p.Sidebar, Angle: 145})
}

// Motion shared across the app: one curve, no bounce, and three lengths
// by what moves.
var (
	easeStandard = ui.CubicBezier(0.2, 0, 0, 1)

	motionHover = ui.Animation{Duration: 120 * time.Millisecond, Ease: easeStandard} // colors under the pointer
	motionFade  = ui.Animation{Duration: 160 * time.Millisecond, Ease: easeStandard} // menus, tips, dialogs
	motionPanel = ui.Animation{Duration: 180 * time.Millisecond, Ease: easeStandard} // panels, pages, shared elements

	// motionLand brings a file into the room the rows make for it, after
	// them: a folder made, a file dropped or picked. It is longer than the
	// others, as the way can be the whole window.
	motionLand = ui.Animation{Duration: 420 * time.Millisecond, Ease: easeStandard, Delay: 180 * time.Millisecond}

	// rowEnter brings rows in faded, from a little below.
	rowEnter = ui.ElementTransition{
		Animation: &motionPanel,
		Enter:     &ui.Motion{Y: 4, Opacity: 0},
		Exit:      &ui.Motion{Opacity: 0, Collapse: true},
	}
	// popIn fades panels in from a hair smaller.
	popIn = ui.ElementTransition{
		Animation: &motionFade,
		Enter:     &ui.Motion{Scale: 0.98, Opacity: 0},
		Exit:      &ui.Motion{Opacity: 0},
	}
)

// stagger returns a copy of a with a delay growing with i, capped so that
// long lists do not wait.
func stagger(a ui.Animation, i int) *ui.Animation {
	if i > 14 {
		i = 14
	}
	a.Delay = time.Duration(i) * 16 * time.Millisecond
	return &a
}
