package main

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type ZoomMode struct {
	Dirty             *bool
	CurrentNormalMode **NormalMode
	Mover
	Hue        int
	Saturation int
	Lightness  int
}

func (m *ZoomMode) NewTile() *ImageTile {
	nm := *m.CurrentNormalMode
	imgLayer, ok := nm.Layer().(*ImageLayer)
	if !ok {
		return nil
	}
	return imgLayer.NewTile(nm.Pos)
}

func (m *ZoomMode) ActionTile() *ImageTile {
	nm := *m.CurrentNormalMode
	imgLayer, ok := nm.Layer().(*ImageLayer)
	if !ok {
		return nil
	}
	return imgLayer.TileAt(nm.Pos)
}

func (m *ZoomMode) MoveTo(dest image.Point) {
	p := m.Pos
	m.Mover.MoveTo(dest)
	if p.In(image.Rect(0, 0, tileSize, tileSize)) {
		return
	}
	// user go outside of the tile
	nm := *m.CurrentNormalMode
	np := nm.Pos
	if p.X < 0 {
		np = np.Add(image.Pt(-1, 0))
	}
	if p.X >= tileSize {
		np = np.Add(image.Pt(1, 0))
	}
	if p.Y < 0 {
		np = np.Add(image.Pt(0, -1))
	}
	if p.Y >= tileSize {
		np = np.Add(image.Pt(0, 1))
	}
	// moved to a new tile if needed
	nm.Pos = np
	nm.OldPos = np
	nm.steps = 0
	if p.X < 0 {
		p.X = tileSize - 1
	}
	if p.X >= tileSize {
		p.X = 0
	}
	if p.Y < 0 {
		p.Y = tileSize - 1
	}
	if p.Y >= tileSize {
		p.Y = 0
	}
	m.Pos = p
}

func zoomModeUpdate(g *Game, w *Widget) error {
	if g.FocusWidget != g.ModeWidget {
		return nil
	}
	m := g.ZoomMode
	keys := inpututil.AppendPressedKeys(nil)
	alt := false
	shift := false
	for _, k := range keys {
		if k == ebiten.KeyAlt {
			alt = true
		}
		if k == ebiten.KeyShift {
			shift = true
		}
	}
	dest := m.Pos
	if alt {
		for _, k := range keys {
			if k == ebiten.KeyArrowLeft {
				m.Hue = max(m.Hue-8, 1)
			}
			if k == ebiten.KeyArrowRight {
				m.Hue = min(m.Hue+8, 255)
			}
			if k == ebiten.KeyMinus {
				m.Saturation = max(m.Saturation-16, 1)
			}
			if k == ebiten.KeyEqual {
				m.Saturation = min(m.Saturation+16, 255)
			}
			if k == ebiten.KeyArrowDown {
				m.Lightness = max(m.Lightness-16, 1)
			}
			if k == ebiten.KeyArrowUp {
				m.Lightness = min(m.Lightness+16, 255)
			}
		}
	} else if shift {
		tile := m.ActionTile()
		if tile != nil {
			for _, k := range keys {
				if k == ebiten.KeyArrowLeft {
					cutImage := ebiten.NewImage(1, tileSize)
					draw.Draw(cutImage, cutImage.Bounds(), tile.Image, image.Pt(0, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, 0, tileSize-1, tileSize), tile.Image, image.Pt(1, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(tileSize-1, 0, tileSize, tileSize), cutImage, image.Pt(0, 0), draw.Src)
				}
				if k == ebiten.KeyArrowRight {
					cutImage := ebiten.NewImage(1, tileSize)
					draw.Draw(cutImage, cutImage.Bounds(), tile.Image, image.Pt(tileSize-1, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(1, 0, tileSize, tileSize), tile.Image, image.Pt(0, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, 0, 1, tileSize), cutImage, image.Pt(0, 0), draw.Src)
				}
				if k == ebiten.KeyArrowUp {
					cutImage := ebiten.NewImage(tileSize, 1)
					draw.Draw(cutImage, cutImage.Bounds(), tile.Image, image.Pt(0, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, 0, tileSize, tileSize-1), tile.Image, image.Pt(0, 1), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, tileSize-1, tileSize, tileSize), cutImage, image.Pt(0, 0), draw.Src)
				}
				if k == ebiten.KeyArrowDown {
					cutImage := ebiten.NewImage(tileSize, 1)
					draw.Draw(cutImage, cutImage.Bounds(), tile.Image, image.Pt(0, tileSize-1), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, 1, tileSize, tileSize), tile.Image, image.Pt(0, 0), draw.Src)
					draw.Draw(tile.Image, image.Rect(0, 0, tileSize, 1), cutImage, image.Pt(0, 0), draw.Src)
				}
			}
		}
	} else {
		for _, k := range keys {
			if m.steps == 0 {
				d := keyDirection(k)
				if d != image.Pt(0, 0) {
					dest = dest.Add(d)
				}
			}
		}
		// move doesn't consume update
		m.MoveTo(dest)

		for _, k := range keys {
			if k == ebiten.KeyX {
				tile := m.ActionTile()
				if tile != nil {
					p := m.Pos
					tile.Image.Set(p.X, p.Y, color.RGBA{})
				}
				*m.Dirty = true
				return UpdateHandled
			}
			if k == ebiten.KeyC {
				tile := m.ActionTile()
				if tile == nil {
					tile = m.NewTile()
				}
				p := m.Pos
				c, _ := tile.Image.At(p.X, p.Y).(color.RGBA)
				if c.A != 0 {
					h, s, l := RGBToHSL(c)
					m.Hue = int(h * 255)
					m.Saturation = int(s * 255)
					m.Lightness = int(l * 255)
				}
				return UpdateHandled
			}
			if k == ebiten.KeyV {
				*m.Dirty = true
				tile := m.ActionTile()
				if tile == nil {
					tile = m.NewTile()
				}
				p := m.Pos
				c := HSLToRGB(float64(m.Hue)/255, float64(m.Saturation)/255, float64(m.Lightness)/255)
				tile.Image.Set(p.X, p.Y, c)
				return UpdateHandled
			}
		}
	}
	return nil
}

func zoomModeTick(g *Game, w *Widget) {
	m := g.ZoomMode
	m.Step()
}

func zoomModePalleteDraw(g *Game, w *Widget) {
	m := g.ZoomMode
	screen := g.screen.SubImage(w.Bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Scale(2, 2)
	toScreen.Translate(float64(w.Bounds.Min.X), float64(w.Bounds.Min.Y))

	// draw colorpallete
	colorPickerSize := 32
	colorPalette := ebiten.NewImage(colorPickerSize, colorPickerSize)
	for h := range colorPickerSize {
		for l := range colorPickerSize {
			rgb := HSLToRGB(float64(h)/32, float64(m.Saturation)/256, float64(l)/32)
			colorPalette.Set(h, colorPickerSize-l-1, rgb)
		}
	}
	op := ebiten.DrawImageOptions{}
	op.GeoM.Concat(toScreen)
	screen.DrawImage(colorPalette, &op)

	// draw focus on color palette
	focus := ebiten.NewImage(5, 5)
	focusPts := []image.Point{{2, 0}, {2, 1}, {2, 3}, {2, 4}, {0, 2}, {1, 2}, {3, 2}, {4, 2}}
	for _, pt := range focusPts {
		focus.Set(pt.X, pt.Y, color.RGBA{R: 255, G: 255, A: 255})
	}
	op = ebiten.DrawImageOptions{}
	op.GeoM.Translate(-2, -2) // focus to origin
	op.GeoM.Translate(float64(m.Hue)/8, float64(255-m.Lightness-1)/8)
	op.GeoM.Concat(toScreen)
	screen.DrawImage(focus, &op)

	// draw picked color
	colorPicker := ebiten.NewImage(colorPickerSize, colorPickerSize)
	c := HSLToRGB(float64(m.Hue)/255, float64(m.Saturation)/255, float64(m.Lightness)/255)
	for h := 0; h < colorPickerSize; h += 1 {
		for s := 0; s < colorPickerSize; s += 1 {
			colorPicker.Set(h, colorPickerSize-s-1, c)
		}
	}
	op = ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, 64)
	op.GeoM.Concat(toScreen)
	screen.DrawImage(colorPicker, &op)
	if g.FocusWidget != g.ModeWidget {
		shadeImage(screen, color.RGBA{A: 128})
	}
}

func zoomModeTileUpdate(g *Game, w *Widget) error {
	m := g.ZoomMode
	cx, cy := ebiten.CursorPosition()
	bounds := w.Bounds.Inset(2)
	var c *image.Point
	if image.Pt(cx, cy).In(bounds) {
		cx -= bounds.Min.X
		cy -= bounds.Min.Y
		c = new(image.Pt(cx/zoomScale/2, cy/zoomScale/2))
	}
	if c != nil && inpututil.MouseButtonPressDuration(ebiten.MouseButtonLeft) != 0 {
		m.JumpTo(*c)
		*m.Dirty = true
		tile := m.ActionTile()
		if tile == nil {
			tile = m.NewTile()
		}
		p := m.Pos
		c := HSLToRGB(float64(m.Hue)/255, float64(m.Saturation)/255, float64(m.Lightness)/255)
		tile.Image.Set(p.X, p.Y, c)
		return UpdateHandled
	}
	return nil
}

func zoomModeTileDraw(g *Game, w *Widget) {
	m := g.ZoomMode
	bounds := w.Bounds.Inset(2)
	screen := g.screen.SubImage(bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Scale(2, 2)
	toScreen.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))

	// draw zoomed tile pixels
	tile := m.ActionTile()
	if tile != nil {
		op := ebiten.DrawImageOptions{}
		op.GeoM.Scale(zoomScale, zoomScale)
		op.GeoM.Concat(toScreen)
		screen.DrawImage(tile.Image, &op)
	}

	// draw cursor
	cursorImage := ebiten.NewImage(zoomScale, zoomScale)
	c := color.RGBA{R: 192, G: 192, B: 64, A: 128}
	drawOutline(cursorImage, cursorImage.Bounds(), 1, c)
	op := ebiten.DrawImageOptions{}
	op.Blend = ebiten.BlendSourceOver
	dir := m.Pos.Sub(m.OldPos)
	x := float64(m.OldPos.X) + float64(dir.X)*float64(m.steps)/maxSteps
	y := float64(m.OldPos.Y) + float64(dir.Y)*float64(m.steps)/maxSteps
	op.GeoM.Translate(x*zoomScale, y*zoomScale)
	op.GeoM.Concat(toScreen)
	screen.DrawImage(cursorImage, &op)

	// draw outline of zoomed tile
	drawOutline(g.screen, w.Bounds, 2, color.White)
	if g.FocusWidget != g.ModeWidget {
		shadeImage(screen, color.RGBA{A: 128})
	}
}
