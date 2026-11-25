package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type MenuBar struct {
	Tiles []*ImageTile
	Idx   int
}

func menuBarUpdate(g *Game, w *Widget) error {
	if g.FocusWidget != w {
		return nil
	}
	m := g.MenuBar
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		m.Idx -= 1
		if m.Idx < 0 {
			m.Idx = 0
		}
		return UpdateHandled
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		m.Idx += 1
		if m.Idx >= len(m.Tiles) {
			m.Idx = len(m.Tiles) - 1
		}
		return UpdateHandled
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		switch m.Idx {
		case 0:
			if g.NormalMode == g.WorldMode {
				return UpdateHandled
			}
			g.NormalMode = g.WorldMode
		case 1:
			if g.NormalMode == g.CharMode {
				return UpdateHandled
			}
			g.NormalMode = g.CharMode
		}
		g.ModeWidget = g.Widget.Child("body/mode")
		g.ModeWidget.ActiveChild = g.ModeWidget.Child("normal")
		g.FocusWidget = g.ModeWidget
		return UpdateHandled
	}
	return nil
}

func menuBarDraw(g *Game, w *Widget) {
	m := g.MenuBar
	c := color.RGBA{R: 192, G: 192, B: 192, A: 128}
	drawOutline(g.screen, w.Bounds, 2, c)
	bounds := w.Bounds.Inset(2)
	screen := g.screen.SubImage(bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Scale(2, 2)
	toScreen.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
	for i, t := range g.MenuBar.Tiles {
		op := ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(i)*tileSize, 0)
		op.GeoM.Concat(toScreen)
		screen.DrawImage(t.Image, &op)
	}
	if len(m.Tiles) == 0 {
		return
	}
	b := image.Rect(m.Idx*tileSize*2, 0, (m.Idx+1)*tileSize*2, tileSize*2).Add(bounds.Min)
	c = color.RGBA{R: 192, G: 192, B: 64, A: 128}
	drawOutline(screen, b, 2, c)

	if g.FocusWidget != g.MenuBarWidget {
		shadeImage(screen, color.RGBA{A: 128})
	}
}
