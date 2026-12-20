package demokit

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (c *ControlsSuite) initTypographyAndSwipe() {
	h := c.Host

	c.StrikeLabel = ui.NewLabel("Completed: Ship v0.8 typography & swipe primitives")
	c.StrikeLabel.Font = font.Spec{Size: 13, Strikethrough: true}

	clampedText := "MaxLines(2) + Ellipsis: This multi-line description intentionally exceeds two lines so you can verify line clamping and trailing ellipsis behavior across window resizes and font changes."
	if h.Compact {
		clampedText = "MaxLines(2) + Ellipsis: This multi-line description intentionally exceeds two lines so you can verify line clamping and trailing ellipsis on mobile screens."
	}
	c.ClampedLabel = ui.NewLabel(clampedText)
	c.ClampedLabel.Wrap = true
	c.ClampedLabel.Ellipsis = true
	c.ClampedLabel.SetMaxLines(2)

	swipeHint := "Swipe left/right (or drag) — Archive / Done"
	swipeRadius := float32(6)
	if h.Compact {
		swipeHint = "Swipe left/right — Archive / Done"
		swipeRadius = 8
	}
	c.SwipeStatus = ui.NewLabel(swipeHint)
	c.SwipeStatus.Background = h.DarkTheme.PanelAlt
	c.SwipeStatus.Border = h.DarkTheme.Border
	c.SwipeStatus.Padding = core.Symmetric(12, 10)
	c.SwipeStatus.SetCornerRadius(swipeRadius)
	c.SwipeCard = ui.NewSwipeContainer(
		c.SwipeStatus,
		func() {
			prev := c.SwipeStatus.Text
			if h.Compact {
				c.SwipeStatus.SetText("Swiped LEFT -> Archived")
				h.Haptic(HapticMedium)
				if h.Manager != nil {
					h.Manager.NotifyAction("Task archived", "Undo", func() {
						c.SwipeStatus.SetText(prev)
					})
				}
			} else {
				c.SwipeStatus.SetText("Swiped LEFT -> Archived (click Undo)")
				if h.Manager != nil {
					h.Manager.NotifyAction("Task archived via SwipeContainer", "Undo", func() {
						c.SwipeStatus.SetText(prev)
					})
				}
			}
			h.Log("SwipeContainer: OnSwipeLeft")
		},
		func() {
			prev := c.SwipeStatus.Text
			if h.Compact {
				c.SwipeStatus.SetText("Swiped RIGHT -> Done")
				h.Haptic(HapticLight)
				if h.Manager != nil {
					h.Manager.NotifyAction("Task completed", "Undo", func() {
						c.SwipeStatus.SetText(prev)
					})
				}
			} else {
				c.SwipeStatus.SetText("Swiped RIGHT -> Marked Done")
				if h.Manager != nil {
					h.Manager.NotifyAction("Task completed via SwipeContainer", "Undo", func() {
						c.SwipeStatus.SetText(prev)
					})
				}
			}
			h.Log("SwipeContainer: OnSwipeRight")
		},
	)
	if !h.Compact {
		c.SwipeCard.AllowMouse = true
	}
}

func (c *ControlsSuite) initCreativeWidgets() {
	h := c.Host

	c.SwatchGrid = ui.NewSwatchGrid(SwatchDemoColors(), h.DarkTheme.Accent, func(idx int, col core.Color) {
		if c.Shell != nil {
			c.Shell.ApplyPickedAccentColor(col)
		}
		h.Log("SwatchGrid #%d -> %s", idx, col.HexAlpha())
	})
	c.SwatchGrid.Columns = 8
	c.SwatchGrid.CellSize = 30

	layerItems := []ui.LayerItem{
		{ID: "bg", Name: "Background Sky", Meta: "100% · Normal", Visible: true, Opacity: 1.0, Thumbnail: h.BannerImg},
		{ID: "fg", Name: "Hero Sprite", Meta: "90% · Overlay", Visible: true, Locked: false, Opacity: 0.9, Thumbnail: c.iconAt(0)},
		{ID: "fx", Name: "Glow FX Layer", Meta: "65% · Additive", Visible: true, Locked: true, Opacity: 0.65, Thumbnail: c.iconAt(2)},
	}
	c.LayerList = ui.NewLayerList(func(idx int) {
		h.Log("LayerList selected #%d", idx)
	})
	c.LayerList.OnToggleVis = func(idx int) {
		layerItems[idx].Visible = !layerItems[idx].Visible
		c.LayerList.SetItems(layerItems, c.LayerList.SelectedIndex)
		h.Log("Layer %q visible=%v", layerItems[idx].Name, layerItems[idx].Visible)
	}
	c.LayerList.OnToggleLock = func(idx int) {
		layerItems[idx].Locked = !layerItems[idx].Locked
		c.LayerList.SetItems(layerItems, c.LayerList.SelectedIndex)
		h.Log("Layer %q locked=%v", layerItems[idx].Name, layerItems[idx].Locked)
	}
	c.LayerList.SetItems(layerItems, 0)
	c.LayerList.SetPreferredSize(core.Vec2{X: 300, Y: 148})

	frameItems := make([]ui.FrameStripItem, 8)
	for i := range frameItems {
		frameItems[i] = ui.FrameStripItem{
			ID:        fmt.Sprintf("f-%d", i+1),
			Header:    fmt.Sprintf("%02d · 16ms", i+1),
			Title:     fmt.Sprintf("Frame %d", i+1),
			Thumbnail: c.iconAt(i % max(1, len(h.Icons))),
		}
	}
	c.FrameStrip = ui.NewFrameStrip(func(idx int) {
		c.FrameStrip.PlayingIndex = idx
		h.Log("FrameStrip selected #%d", idx+1)
	})
	c.FrameStrip.SetItems(frameItems, 0, 0)
}

func (c *ControlsSuite) initOverflowControls() {
	h := c.Host

	c.OverflowLabel = ui.NewLabelKey("ctrl.overflow_lbl")
	c.OverflowLabel.Ellipsis = true
	if h.Compact {
		c.OverflowLabel.Font = font.Spec{Size: 18, Weight: 700}
	} else {
		c.OverflowLabel.Font = font.Spec{Size: 22, Weight: 700}
		c.OverflowLabel.UIState().SetPreferredSize(core.Vec2{X: 320, Y: 34})
	}

	c.OverflowBtn = ui.NewButton("", func() {
		if h.Compact {
			h.Log("Overflow button tapped")
		} else {
			h.Log("Overflow clipping button clicked")
		}
	})
	c.OverflowBtn.SetTextKey("ctrl.overflow_btn")
	if h.Compact {
		c.OverflowBtn.Font = font.Spec{Size: 18, Weight: 600}
	} else {
		c.OverflowBtn.Font = font.Spec{Size: 20, Weight: 600}
	}
}

// BuildTypographyAndSwipeSection returns the strikethrough label, clamped label, and swipe card.
func (c *ControlsSuite) BuildTypographyAndSwipeSection() []core.Component {
	return []core.Component{
		c.StrikeLabel,
		c.ClampedLabel,
		c.SwipeCard,
	}
}

// BuildCreativeSection returns SwatchGrid, LayerList, and FrameStrip.
func (c *ControlsSuite) BuildCreativeSection() []core.Component {
	return []core.Component{
		c.SwatchGrid,
		c.LayerList,
		c.FrameStrip,
	}
}

// BuildOverflowSection returns the overflow-clipping label and button.
func (c *ControlsSuite) BuildOverflowSection() []core.Component {
	return []core.Component{
		c.OverflowLabel,
		c.OverflowBtn,
	}
}
