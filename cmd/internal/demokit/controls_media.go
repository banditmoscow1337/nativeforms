package demokit

import (
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (c *ControlsSuite) initMediaAndCanvas() {
	h := c.Host

	accGap := float32(4)
	if h.Compact {
		accGap = 6
	}
	accBody1 := ui.NewStack(core.Vertical, accGap)
	accLbl1 := ui.NewLabelKey("ctrl.acc_1_body")
	accLbl1.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	linkURL := "https://github.com/banditmoscow1337/nativeForms"
	if h.Compact {
		linkURL = "https://github.com/banditmoscow1337/nativeforms"
	}
	c.DocHyperlink = ui.NewHyperlink("", linkURL, func(url string) {
		if h.Manager != nil {
			if h.Compact {
				h.Manager.Notifyf("Link: %s", url)
			} else {
				h.Manager.Notifyf("Opening link: %s", url)
			}
		}
		if h.Compact {
			h.Log("Hyperlink: %s", url)
		} else {
			h.Log("Hyperlink activated: %s", url)
		}
	})
	c.DocHyperlink.SetTextKey("ctrl.acc_link")
	accBody1.Add(accLbl1, c.DocHyperlink)

	accBody2 := ui.NewLabelKey("ctrl.acc_2_body")
	accBody2.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)

	sec1 := ui.NewCollapsible("", accBody1, true, nil)
	sec1.SetTextKey("ctrl.acc_1_title")
	sec1.Icon = c.iconAt(0)
	sec2 := ui.NewCollapsible("", accBody2, false, nil)
	sec2.SetTextKey("ctrl.acc_2_title")
	sec2.Icon = c.iconAt(1)
	c.Accordion = ui.NewAccordion(true, sec1, sec2)

	fixedW := float32(150)
	overlayH := float32(84)
	badgeFontSize := float32(12)
	overlayRadius := float32(6)
	actGap := float32(4)
	if h.Compact {
		fixedW = 136
		overlayH = 88
		badgeFontSize = 11
		overlayRadius = 8
		actGap = 6
	}
	c.DynamicGrid = ui.NewGrid(
		ui.Track{Mode: ui.TrackFixed, Value: fixedW},
		ui.Track{Mode: ui.TrackStar, Value: 1},
	)
	c.DynamicGrid.ColumnGap = 8
	c.DynamicGrid.RowGap = 6

	overlayContainer := ui.NewPanel(core.Overlay)
	overlayContainer.UIState().SetPreferredSize(core.Vec2{X: fixedW, Y: overlayH})
	overlayContainer.Border = h.DarkTheme.Border
	overlayContainer.BorderWidth = 1
	overlayContainer.CornerRadius = overlayRadius

	c.ImageWidget = ui.NewImage(h.BannerImg)
	c.ImageWidget.UIState().SetAnchor(core.AnchorFill)

	c.OverlayBadge = ui.NewLabel("OVERLAY")
	c.OverlayBadge.Font = font.Spec{Size: badgeFontSize, Weight: 700}
	c.OverlayBadge.Background = h.DarkTheme.Accent.WithAlpha(0.85)
	c.OverlayBadge.Color = core.RGBA(15, 18, 24, 255)
	c.OverlayBadge.Padding = core.Symmetric(6, 2)
	c.OverlayBadge.SetCornerRadius(4)
	c.OverlayBadge.UIState().SetAnchor(core.AnchorBottomRight)
	c.OverlayBadge.UIState().SetOffset(core.Vec2{X: -4, Y: -4})
	overlayContainer.Add(c.ImageWidget, c.OverlayBadge)

	imgActions := ui.NewStack(core.Vertical, actGap)
	c.BtnSwapImg = ui.NewButton("", func() {
		c.UsingAltImg = !c.UsingAltImg
		if c.UsingAltImg {
			if h.BannerImg != nil && h.AltBanner != nil {
				if replaced, err := h.BannerImg.Replace(h.AltBanner); err == nil {
					h.BannerImg = replaced
					c.ImageWidget.SetImage(replaced)
				}
			}
			c.ImageWidget.SetFilter(core.FilterNearest)
			if h.Compact {
				c.ImageWidget.SetTint(core.RGBA(225, 255, 225, 255))
			} else {
				c.ImageWidget.SetTint(core.RGBA(230, 255, 230, 255))
			}
		} else {
			c.ImageWidget.SetFilter(core.FilterBilinear)
			c.ImageWidget.SetTint(core.RGBA(255, 255, 255, 255))
		}
		if h.BannerImg != nil {
			if h.Compact {
				h.Log("ImageResource swapped (v=%d)", h.BannerImg.Version())
			} else {
				h.Log("ImageResource updated (Version=%d)", h.BannerImg.Version())
			}
		}
	})
	c.BtnSwapImg.SetTextKey("ctrl.btn_swap_img")

	c.BtnScrollTop = ui.NewButton("", func() {
		if c.OnScrollTop != nil {
			c.OnScrollTop()
		}
	})
	c.BtnScrollTop.SetTextKey("ctrl.btn_scroll_top")
	imgActions.Add(c.BtnSwapImg, c.BtnScrollTop)

	c.DynamicGrid.AddAt(overlayContainer, 0, 0, 1, 1)
	c.DynamicGrid.AddAt(imgActions, 0, 1, 1, 1)

	c.CanvasWidget = NewCustomCanvasWidget(c.iconAt(1), h.Compact)
	if h.Compact {
		c.CanvasWidget.SetCornerRadius(10)
	} else {
		c.CanvasWidget.SetCornerRadius(8)
	}

	// InteractiveCanvas widget
	var tapPt core.Vec2
	hasTap := false
	c.InteractiveCanvas = ui.NewInteractiveCanvas(func(canvas *core.Canvas, bounds core.Rect) {
		canvas.RoundedRect(bounds, 10, canvas.Theme().PanelAlt)
		canvas.RoundedBorder(bounds, 10, 1, canvas.Theme().Border)
		canvas.Text("InteractiveCanvas — tap or drag here", bounds.Inset(core.All(8)), 13, core.TextLeft, canvas.Theme().MutedText)
		if hasTap {
			dot := core.Rect{X: tapPt.X - 8, Y: tapPt.Y - 8, W: 16, H: 16}
			canvas.RoundedRect(dot, 8, canvas.Theme().Accent)
		}
	})
	c.InteractiveCanvas.SetPreferredSize(core.Vec2{X: 300, Y: 72})
	c.InteractiveCanvas.OnPointerDown = func(e core.Event, _ core.Vec2) bool {
		tapPt = core.Vec2{X: e.X, Y: e.Y}
		hasTap = true
		c.InteractiveCanvas.InvalidatePaint()
		return true
	}
	c.InteractiveCanvas.OnPointerMove = func(e core.Event, _ core.Vec2) bool {
		if hasTap {
			tapPt = core.Vec2{X: e.X, Y: e.Y}
			c.InteractiveCanvas.InvalidatePaint()
			return true
		}
		return false
	}
}

// BuildMediaAndCanvasSection returns the accordion, image/overlay grid, and custom canvases.
func (c *ControlsSuite) BuildMediaAndCanvasSection() []core.Component {
	if c.Host.Compact {
		return []core.Component{
			c.Accordion,
			c.DynamicGrid,
			c.CanvasWidget,
			c.InteractiveCanvas,
		}
	}
	return []core.Component{
		c.DynamicGrid,
		c.CanvasWidget,
	}
}
