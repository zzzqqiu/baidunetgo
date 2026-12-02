package app

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// iconButton is a quiet, labeled action for compact toolbars.
func iconButton(c *ui.Context, _ *ui.Theme, _ *palette, ic, label string) ui.Element {
	return action.ActionIcon(c, icon(ic), action.ActionIconProps{BlockSize: 28, GlyphSize: 15, Title: label})
}

// toolButton gives toolbar actions a visible outline.
func toolButton(c *ui.Context, _ *ui.Theme, _ *palette, ic, label string) ui.Element {
	return action.ActionIcon(c, icon(ic), action.ActionIconProps{
		Variant: action.ActionIconOutlined, BlockSize: 28, GlyphSize: 14, Title: label,
	})
}

// pill is a push button with an optional icon and a label: the main action
// of a view filled with the accent color, a quiet one on the control gray.
func pill(c *ui.Context, t *ui.Theme, p *palette, ic, label string, primary bool) ui.Element {
	return pillOf(c, t, p, ic, label, primary, false)
}

// pillOf lets a toolbar action fold to its icon when the window is narrow.
func pillOf(c *ui.Context, _ *ui.Theme, _ *palette, ic, label string, primary, folded bool) ui.Element {
	variant := action.Default
	if primary {
		variant = action.Primary
	}
	b := action.StyleButton(c, ui.ButtonBase(c).Label(label), "", action.ButtonProps{Variant: variant}).
		Height(28).PaddingX(10).AlignItems(ui.Center)
	if folded {
		b.Width(28).PaddingX(0).Center().Tooltip(label)
	}
	b.Children(func() {
		if ic != "" {
			ui.Icon(c, icon(ic)).FontSize(13)
		}
		if !folded {
			ui.Text(c, label).FontWeight(500).SingleLine()
		}
	})
	return b
}

// wholeOnHover shows the full text when the layout cut it with an ellipsis.
func wholeOnHover(el ui.Element, s string) ui.Element {
	if el.Truncated() {
		el.Tooltip(s)
	}
	return el
}

// figure is a number, its digits of one width so that they line up and
// hold still as they change.
func figure(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).FontFeatures("tnum").SingleLine()
}

// numberChoice is a whole number chosen from a pop-up of presets, as
// System Settings chooses its numbers: the value itself among them when it
// is none of them, as a measured one may be, and zero read as none when
// that is given. The unit goes by the setting's name, not here. It
// reports a new value.
func numberChoice(c *ui.Context, t *ui.Theme, p *palette, value *int, presets []int, none, label string) bool {
	values := slices.Clone(presets)
	if !slices.Contains(values, *value) {
		values = append(values, *value)
		slices.Sort(values)
	}
	labels := make([]string, len(values))
	for i, v := range values {
		labels[i] = itoa(v)
		if v == 0 && none != "" {
			labels[i] = none
		}
	}
	chosen := slices.Index(values, *value)
	was := chosen
	popUp(c, t, p, &chosen, labels, nil).Label(label)
	if chosen == was {
		return false
	}
	*value = values[chosen]
	return true
}

// chip is a small rounded label tinted with a color, as for a membership
// or a state.
func chip(c *ui.Context, label string, color ui.Color) ui.Element {
	return ui.Text(c, label).FontSize(11).FontWeight(600).Padding(1, 7).Radius(9).
		Background(color.Alpha(0.14)).TextColor(color).SingleLine()
}

// segmented is a set of choices with a sliding selection indicator.
func segmented(c *ui.Context, t *ui.Theme, p *palette, chosen *int, labels ...string) ui.Element {
	return segmentedOf(c, t, p, chosen, len(labels), func(i int, s ui.Element) {
		s.Label(labels[i]).PaddingX(12)
		s.Children(func() {
			ui.Text(c, labels[i]).FontSize(12).FontWeight(500).SingleLine().FontFeatures("tnum").
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
}

// choice folds a set of labels into a pop-up when the toolbar is narrow.
func choice(c *ui.Context, t *ui.Theme, p *palette, chosen *int, compact bool, labels ...string) ui.Element {
	if compact {
		return popUp(c, t, p, chosen, labels, nil)
	}
	return segmented(c, t, p, chosen, labels...)
}

// popUp shows the current choice and opens the menu of available options.
func popUp(c *ui.Context, t *ui.Theme, _ *palette, chosen *int, labels, icons []string) ui.Element {
	b := action.StyleButton(c, ui.ButtonBase(c).Label(labels[*chosen]), "", action.ButtonProps{Size: theme.Small}).
		Height(28).Gap(5).AlignItems(ui.Center).Shrink(0)
	b.Children(func() {
		if icons != nil {
			ui.Icon(c, icon(icons[*chosen])).FontSize(14)
		} else {
			ui.Text(c, labels[*chosen]).FontSize(12).FontWeight(500).SingleLine().FontFeatures("tnum")
		}
		ui.Icon(c, icon("chevron-down")).FontSize(11).TextColor(t.TextMuted)
	})
	menuButton(b, func(m *ui.Menu) {
		for i, l := range labels {
			if m.Item(l).Radio(i == *chosen).Chosen() {
				*chosen = i
			}
		}
	})
	return b
}

// segmentedOf builds a segmented control with custom labels or icons.
func segmentedOf(c *ui.Context, t *ui.Theme, p *palette, chosen *int, n int, build func(i int, s ui.Element)) ui.Element {
	seg := ui.SegmentedBase(c, chosen, n)
	seg.Track.Height(28).Padding(2).Radius(6).Background(p.Control).Border(1, p.Hairline)
	x := seg.Track.AnimateTo("thumb", float32(*chosen), motionPanel)
	thumb, shadow, dark := p.Raised, p.Shadow, t.Dark
	seg.Track.Draw(func(pt *ui.Painter, r ui.Rect) {
		w := (r.W - 4) / float32(n)
		at := ui.Rect{X: r.X + 2 + x*w, Y: r.Y + 2, W: w, H: r.H - 4}
		if !dark {
			pt.Shadow(at, 4, 0, 1, 3, 0, shadow)
		}
		pt.Fill(at, thumb, 4)
	})
	seg.Track.Children(func() {
		for i := range n {
			s := seg.Segment(i).Grow(1).Basis(0).Height(24).Center()
			color := t.TextMuted
			if i == *chosen {
				color = t.Text
			}
			s.TextColor(s.AnimateColor("fg", color, motionHover))
			build(i, s)
		}
	})
	return seg.Track
}

// pageTitle is the title of a page in the title bar, and a line under it
// of what the page holds.
func pageTitle(c *ui.Context, t *ui.Theme, title, subtitle string) {
	ui.Column(c).Shrink(1).Gap(1).Children(func() {
		ui.Text(c, title).FontSize(17).FontWeight(650).SingleLine()
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(11).TextColor(t.TextMuted).SingleLine().FontFeatures("tnum")
		}
	})
}

// stripe gives a list's row i its fill: gray under the pointer, a faint
// band on every other row.
func stripe(r ui.Element, p *palette, i int) ui.Element {
	r.Radius(6)
	if r.Hovered() {
		r.Background(p.Hover)
	} else if i%2 == 1 {
		r.Background(p.Stripe)
	}
	return r
}

// group is a raised surface holding a summary or a set of rows.
func group(c *ui.Context, p *palette) ui.Element {
	return ui.Column(c).Radius(8).Background(p.Group).Border(1, p.Hairline)
}

// emptyState is a centered message with an icon, as for an empty folder.
func emptyState(c *ui.Context, t *ui.Theme, p *palette, ic, title, detail string, action func()) {
	var retry func()
	if action != nil {
		retry = func() {
			if pill(c, t, p, "refresh-cw", "重试", false).Clicked() {
				action()
			}
		}
	}
	ui.Column(c).Grow(1).Center().Padding(24).Transition(popIn).Children(func() {
		display.Empty(c, display.EmptyProps{Icon: icon(ic), Title: title, Description: detail, Action: retry})
	})
}

// skeletonRows shows placeholder rows pulsing while a listing loads.
func skeletonRows(c *ui.Context, t *ui.Theme, p *palette) {
	ui.Column(c).Grow(1).Padding(6, 12).Gap(0).Children(func() {
		for i := range 14 {
			row := ui.Row(c).Height(rowHeight).PaddingX(10).Gap(10).AlignItems(ui.Center).Radius(6)
			if i%2 == 1 {
				row.Background(p.Stripe)
			}
			pulse := row.Loop("pulse", 1400*time.Millisecond, ui.Bounce(ui.EaseInOut))
			row.Opacity(0.55 + 0.45*pulse - float32(i)*0.03)
			row.Children(func() {
				ui.Box(c).Size(16, 16).Radius(4).Background(p.Control)
				ui.Box(c).Size(float32(140+(i*53)%160), 9).Radius(4).Background(p.Control)
			})
		}
	})
}
