package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type NormalMode struct {
	Mover
	bounds    image.Rectangle
	World     *World
	WorldView *WorldView
	CurLayer  int
	// scrollBottom is the lowest layer index shown in the active tile panel.
	scrollBottom int
	Playing      bool
	// ExclusiveMode limits viewing and editing to the current layer.
	ExclusiveMode bool
	copyTilePos   image.Point
	PosSlots      [5]*image.Point
	Dirty         *bool
}

func (m *NormalMode) SetBounds(b image.Rectangle) {
	m.bounds = b
}

func (m *NormalMode) Bounds() image.Rectangle {
	return m.bounds
}

// ActiveLayers returns the layers affected by viewing and editing.
// When ExclusiveMode is true, it returns only the current layer.
func (m *NormalMode) ActiveLayers() []Layer {
	if m.ExclusiveMode {
		return []Layer{m.Layer()}
	}
	return m.World.AllLayers()
}

func (m *NormalMode) Layer() Layer {
	return m.World.Layer(m.CurLayer)
}

func (m *NormalMode) ClearTile() {
	for _, l := range m.ActiveLayers() {
		l.ClearTile(m.Pos)
	}
}

func (m *NormalMode) TilesAt(p image.Point) []*ImageTile {
	tiles := make([]*ImageTile, 0, len(m.World.ImageLayers))
	for _, l := range m.World.ImageLayers {
		t := l.TileAt(p)
		tiles = append(tiles, t)
	}
	return tiles
}

func (m *NormalMode) LayerUp() {
	m.CurLayer++
	n := len(m.World.ImageLayers) - 1
	if m.CurLayer > n {
		m.CurLayer = n
	}
}

func (m *NormalMode) LayerDown() {
	m.CurLayer--
	n := -len(m.World.InteractionLayers)
	if m.CurLayer < n {
		m.CurLayer = n
	}
}

func (m *NormalMode) CopyPos() {
	m.copyTilePos = m.Pos
}

func (m *NormalMode) PastePos() {
	for _, l := range m.ActiveLayers() {
		l.DuplicateTile(m.copyTilePos, m.Pos)
	}
}

func (m *NormalMode) PasteTile(t *ImageTile) {
	for _, l := range m.ActiveLayers() {
		imgLayer, ok := l.(*ImageLayer)
		if !ok {
			continue
		}
		imgLayer.PutTile(m.Pos, t)
	}
}

func (m *NormalMode) MakeTileUnique() {
	for _, l := range m.ActiveLayers() {
		l.MakeTileUnique(m.Pos)
	}
}

func normalModeUpdate(g *Game, w *Widget) error {
	if g.FocusWidget != g.ModeWidget {
		return nil
	}
	m := g.NormalMode
	keys := inpututil.AppendPressedKeys(nil)
	ctrl := false
	alt := false
	for _, k := range keys {
		if k == ebiten.KeyControl {
			ctrl = true
		}
		if k == ebiten.KeyAlt {
			alt = true
		}
	}
	slotKeys := []ebiten.Key{
		ebiten.Key1, // slot0
		ebiten.Key2,
		ebiten.Key3,
		ebiten.Key4,
		ebiten.Key5,
	}
	dest := m.Pos
	for _, k := range keys {
		if m.steps == 0 {
			d := keyDirection(k)
			if d != image.Pt(0, 0) {
				dest = dest.Add(d)
			}
		}
	}
	if m.World.Size.X != 0 {
		dest.X = min(dest.X, m.World.Size.X-1)
		dest.X = max(dest.X, 0)
	}
	if m.World.Size.Y != 0 {
		dest.Y = min(dest.Y, m.World.Size.Y-1)
		dest.Y = max(dest.Y, 0)
	}
	// move doesn't comsume update
	// Allow moving freely when already inside a blocked tile.
	if m.Playing && !m.World.IsBlocked(m.Pos) && m.World.IsBlocked(dest) {
		m.FaceTo(dest)
	} else {
		m.MoveTo(dest)
	}
	// handle other operations
	for _, k := range keys {
		if k == ebiten.KeyMinus {
			if !inpututil.IsKeyJustPressed(k) {
				continue
			}
			if alt {
				m.CurLayer = m.World.AddInteractionLayer()
			} else {
				m.LayerDown()
			}
			return UpdateHandled
		}
		if k == ebiten.KeyEqual {
			if !inpututil.IsKeyJustPressed(k) {
				continue
			}
			if alt {
				m.CurLayer = m.World.AddImageLayer()
			} else {
				m.LayerUp()
			}
			return UpdateHandled
		}
		if k == ebiten.KeyE {
			if inpututil.IsKeyJustPressed(ebiten.KeyE) {
				m.ExclusiveMode = !m.ExclusiveMode
			}
			return UpdateHandled
		}
		if k == ebiten.KeyF5 || (ctrl && k == ebiten.KeyR) {
			if inpututil.IsKeyJustPressed(k) {
				m.Playing = !m.Playing
			}
			return UpdateHandled
		}
		for i, sk := range slotKeys {
			if k != sk {
				continue
			}
			if alt {
				p := m.Pos
				m.PosSlots[i] = &p
			} else {
				from := m.PosSlots[i]
				if from != nil {
					for _, l := range m.World.AllLayers() {
						l.DuplicateTile(*from, m.Pos)
					}
				}
			}
			return UpdateHandled
		}
		if k == ebiten.KeyX {
			m.ClearTile()
			*m.Dirty = true
			return UpdateHandled
		}
		if k == ebiten.KeyC {
			m.CopyPos()
			return UpdateHandled
		}
		if k == ebiten.KeyV {
			m.PastePos()
			*m.Dirty = true
			return UpdateHandled
		}
		if k == ebiten.KeyD {
			m.MakeTileUnique()
			return UpdateHandled
		}
		if k == ebiten.KeyB {
			if !inpututil.IsKeyJustPressed(k) {
				continue
			}
			l, ok := m.Layer().(*InteractionLayer)
			if !ok {
				return UpdateHandled
			}
			t := l.TileAt(m.Pos)
			if t == nil {
				t = l.NewTile(m.Pos)
			}
			t.Block = !t.Block
			*m.Dirty = true
			return UpdateHandled
		}
		if k == ebiten.KeyP {
			err := os.Mkdir("screenshot", 0755)
			if err != nil && !os.IsExist(err) {
				return fmt.Errorf("make screenshot directory: %v", err)
			}
			root, err := os.OpenRoot("screenshot")
			if err != nil {
				return fmt.Errorf("open screenshot directory: %v", err)
			}
			if ctrl {
				err := func() error {
					r := m.WorldView.Camera.Rect()
					screenshot := image.NewRGBA(image.Rect(int(r.Min.X), int(r.Min.Y), int(r.Max.X)*tileSize, int(r.Max.Y)*tileSize))
					f, err := root.Create("camera.png")
					if err != nil {
						return fmt.Errorf("create screenshot file: %v", err)
					}
					f.Close()
					imgLayer, ok := m.Layer().(*ImageLayer)
					if ok {
						for p, t := range imgLayer.Map {
							tmin := p.Mul(tileSize)
							tmax := p.Add(image.Pt(1, 1)).Mul(tileSize)
							draw.Draw(screenshot, image.Rect(tmin.X, tmin.Y, tmax.X, tmax.Y), t.Image, image.Pt(0, 0), draw.Src)
						}
					}
					err = png.Encode(f, screenshot)
					if err != nil {
						return fmt.Errorf("png encode: %v", err)
					}
					return nil
				}()
				if err != nil {
					return err
				}
				return UpdateHandled
			}
			err = func() error {
				f, err := root.Create("tile.png")
				if err != nil {
					return fmt.Errorf("create tile image: %v", err)
				}
				defer f.Close()
				b := image.Rect(0, 0, tileSize, tileSize)
				tileImg := image.NewRGBA(b)
				for _, l := range m.World.AllLayers() {
					img := l.ImageAt(m.Pos)
					if img != nil {
						draw.Draw(tileImg, b, img, image.Pt(0, 0), draw.Over)
					}
				}
				err = png.Encode(f, tileImg)
				if err != nil {
					return fmt.Errorf("png encode: %v", err)
				}
				return nil
			}()
			if err != nil {
				return err
			}
			return UpdateHandled
		}
	}
	return nil
}

func normalModeTick(g *Game, w *Widget) {
	m := g.NormalMode
	m.Step()
	v := g.NormalMode.WorldView
	// Points in World actually have size 1x1.
	// Which the point represents top-left corner.
	// Follow bottom-right corner as well.
	v.Camera.Follow(g.NormalMode.VisualPos())
	v.Camera.Follow(g.NormalMode.VisualPos().Add(pt(1, 1)))
}

func normalModeSlotsDraw(g *Game, w *Widget) {
	m := g.NormalMode
	screen := g.screen.SubImage(w.Bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Translate(float64(w.Bounds.Min.X), float64(w.Bounds.Min.Y))

	slotPad := 20
	slotSize := tileSize*2 + 2 // +2 for outline
	slotsWidth := slotSize*len(m.PosSlots) + slotPad*(len(m.PosSlots)-1)
	sz := w.Bounds.Size()
	midX := sz.X/2 + 1
	midY := sz.Y/2 + 1
	slotsOrigin := image.Pt(midX-slotsWidth/2, midY-slotSize/2)
	slotImage := ebiten.NewImage(slotSize, slotSize)
	c := color.RGBA{R: 192, G: 192, B: 192, A: 255}
	at := image.Pt(slotsOrigin.X, slotsOrigin.Y)
	for i, pos := range m.PosSlots {
		// draw slot image itself
		slotImage.Clear()
		if pos != nil {
			for _, l := range m.World.AllLayers() {
				img := l.ImageAt(*pos)
				if img != nil {
					op := ebiten.DrawImageOptions{}
					op.GeoM.Scale(2, 2)
					op.GeoM.Translate(1, 1) // for outline
					slotImage.DrawImage(img, &op)
				}
			}
		}
		drawOutline(slotImage, slotImage.Bounds(), 1, c)

		// draw slot image at an appropriate position
		op := ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(at.X)+1, float64(at.Y)+1)
		op.GeoM.Concat(toScreen)
		screen.DrawImage(slotImage, &op)

		// draw slot number
		top := text.DrawOptions{}
		top.GeoM.Translate(float64(at.X)+2, float64(at.Y)+1)
		top.GeoM.Concat(toScreen)
		top.ColorM.Scale(1, 1, 1, 0.5)
		text.Draw(
			screen,
			strconv.Itoa(i+1),
			&text.GoTextFace{
				Source: faceSource,
				Size:   16,
			},
			&top,
		)
		at = at.Add(image.Pt(slotSize+slotPad, 0))
	}
}

func normalModeAnalyzerDraw(g *Game, w *Widget) {
	m := g.NormalMode
	screen := g.screen.SubImage(w.Bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Translate(float64(w.Bounds.Min.X), float64(w.Bounds.Min.Y))
	top := text.DrawOptions{
		LayoutOptions: text.LayoutOptions{
			LineSpacing:  20,
			PrimaryAlign: text.AlignEnd,
		},
	}
	top.ColorM.Scale(1, 1, 1, 0.5)
	top.GeoM.Translate(float64(w.Bounds.Size().X), 0) // to match text.AlignEnd
	top.GeoM.Concat(toScreen)
	text.Draw(
		screen,
		strings.Join([]string{
			fmt.Sprintf("Playing (F5/Ctrl+R): %v", m.Playing),
			fmt.Sprintf("Exclusive View (E): %v", m.ExclusiveMode),
			fmt.Sprintf("Current Layer: %v (%s)", m.CurLayer, m.Layer().Type()),
			fmt.Sprintf("Position: (%v, %v)", m.Pos.X, m.Pos.Y),
		}, "\n"),
		&text.GoTextFace{
			Source: faceSource,
			Size:   16,
		},
		&top,
	)
}

// WorldView implements UpdateDrawer
type WorldView struct {
	Camera    *Camera
	cursorPos *image.Point
}

func worldViewUpdate(g *Game, w *Widget) error {
	if g.FocusWidget != g.ModeWidget {
		return nil
	}
	m := g.NormalMode
	v := g.NormalMode.WorldView
	cx, cy := ebiten.CursorPosition()
	bounds := w.Bounds.Inset(2)
	camSize := image.Point{}
	camOff := image.Point{}
	if m.World.Size.X != 0 {
		camSize.X = m.World.Size.X * tileSize * 2
		camOff.X = max(0, bounds.Size().X-camSize.X) / 2
	}
	if m.World.Size.Y != 0 {
		camSize.Y = m.World.Size.Y * tileSize * 2
		camOff.Y = max(0, bounds.Size().Y-camSize.Y) / 2
	}
	if camOff.X > 0 {
		bounds.Max.X = bounds.Min.X + camSize.X
	}
	if camOff.Y > 0 {
		bounds.Max.Y = bounds.Min.Y + camSize.Y
	}
	if camOff.X > 0 || camOff.Y > 0 {
		bounds = bounds.Add(camOff)
	}
	if !image.Pt(cx, cy).In(bounds) {
		v.cursorPos = nil
	} else {
		relP := image.Pt(cx, cy).Sub(bounds.Min)
		rx := relP.X / tileSize / 2
		ry := relP.Y / tileSize / 2
		v.cursorPos = &image.Point{X: int(rx) + int(math.Round(v.Camera.Origin.X)), Y: int(ry) + int(math.Round(v.Camera.Origin.Y))}
	}
	if !m.Playing && v.cursorPos != nil && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.NormalMode.MoveTo(*v.cursorPos)
		return UpdateHandled
	}
	return nil
}

func worldViewDraw(g *Game, w *Widget) {
	v := g.NormalMode.WorldView
	m := g.NormalMode
	c := color.RGBA{R: 192, G: 192, B: 192, A: 255}
	drawOutline(g.screen, w.Bounds, 2, c)
	bounds := w.Bounds.Inset(2)
	screen := g.screen.SubImage(bounds).(*ebiten.Image)
	camSize := image.Point{}
	camOff := image.Point{}
	if m.World.Size.X != 0 {
		camSize.X = m.World.Size.X * tileSize * 2
		camOff.X = max(0, bounds.Size().X-camSize.X) / 2
	}
	if m.World.Size.Y != 0 {
		camSize.Y = m.World.Size.Y * tileSize * 2
		camOff.Y = max(0, bounds.Size().Y-camSize.Y) / 2
	}
	// camera bounded by World
	if camOff.X > 0 {
		bounds.Max.X = bounds.Min.X + camSize.X
	}
	if camOff.X > 0 {
		bounds.Max.Y = bounds.Min.Y + camSize.Y
	}
	if camOff.X > 0 || camOff.Y > 0 {
		bounds = bounds.Add(camOff)
		drawOutline(g.screen, bounds, 2, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	}
	toScreen := ebiten.GeoM{}
	toScreen.Scale(2, 2)
	toScreen.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
	camRect := v.Camera.Rect()
	for _, l := range m.ActiveLayers() {
		if m.Playing && l.Type() == LayerTypeInteraction {
			continue
		}
		for j := int(camRect.Min.Y) - 1; j < int(camRect.Max.Y)+1; j++ {
			for i := int(camRect.Min.X) - 1; i < int(camRect.Max.X)+1; i++ {
				img := l.ImageAt(image.Pt(i, j))
				if img == nil {
					continue
				}
				op := ebiten.DrawImageOptions{}
				op.GeoM.Translate((float64(i)-float64(camRect.Min.X))*tileSize, (float64(j)-float64(camRect.Min.Y))*tileSize)
				op.GeoM.Concat(toScreen)
				screen.DrawImage(img, &op)
			}
		}
	}
	// draw cursor
	cursorImage := ebiten.NewImage(tileSize, tileSize)
	c = color.RGBA{R: 192, G: 192, B: 64, A: 128}
	drawOutline(cursorImage, cursorImage.Bounds(), 1, c)
	op := ebiten.DrawImageOptions{}
	op.Blend = ebiten.BlendSourceOver
	vp := m.VisualPos()
	op.GeoM.Translate(float64(vp.X-camRect.Min.X)*tileSize, float64(vp.Y-camRect.Min.Y)*tileSize)
	op.GeoM.Concat(toScreen)
	screen.DrawImage(cursorImage, &op)
	if m.Playing {
		// (0, 0): down, (1, 0): up
		// (0, 1): left, (1, 1): right
		imgPos := image.Pt(0, 0)
		if m.Direction.Y > 0 {
			imgPos = image.Pt(0, 0)
		} else if m.Direction.Y < 0 {
			imgPos = image.Pt(1, 0)
		}
		if m.Direction.X > 0 {
			imgPos = image.Pt(0, 1)
		} else if m.Direction.X < 0 {
			imgPos = image.Pt(1, 1)
		}
		drawOverOp := ebiten.DrawImageOptions{
			Blend: ebiten.BlendSourceOver,
		}
		charImg := ebiten.NewImage(tileSize, tileSize)
		for _, l := range g.CharMode.World.AllLayers() {
			img := l.ImageAt(image.Pt(imgPos.X, imgPos.Y))
			if img == nil {
				continue
			}
			charImg.DrawImage(img, &drawOverOp)
		}
		drawAtCursorOp := drawOverOp
		drawAtCursorOp.GeoM.Translate(float64(vp.X-camRect.Min.X)*tileSize, float64(vp.Y-camRect.Min.Y)*tileSize)
		drawAtCursorOp.GeoM.Concat(toScreen)
		screen.DrawImage(charImg, &drawAtCursorOp)
	}
	// draw hover cursor
	if v.cursorPos != nil {
		cursorImage := ebiten.NewImage(tileSize, tileSize)
		c = color.RGBA{R: 192, G: 192, B: 192, A: 32}
		drawOutline(cursorImage, cursorImage.Bounds(), 1, c)
		op := ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendSourceOver
		// cursorPos is a relative position to camRect
		p := v.cursorPos
		op.GeoM.Translate((float64(p.X)-float64(camRect.Min.X))*tileSize, (float64(p.Y)-float64(camRect.Min.Y))*tileSize)
		op.GeoM.Concat(toScreen)
		screen.DrawImage(cursorImage, &op)
	}
	// draw copy cursor
	if m.copyTilePos.In(camRect.ImageRectangle()) {
		cursorImage.Clear()
		c = color.RGBA{R: 64, G: 64, B: 192, A: 128}
		drawOutline(cursorImage, cursorImage.Bounds(), 1, c)
		op := ebiten.DrawImageOptions{}
		op.Blend = ebiten.BlendSourceOver
		op.GeoM.Translate((float64(m.copyTilePos.X)-float64(camRect.Min.X))*tileSize, (float64(m.copyTilePos.Y)-float64(camRect.Min.Y))*tileSize)
		op.GeoM.Concat(toScreen)
		screen.DrawImage(cursorImage, &op)
	}
	// draw all matching cursor
	cursorImage.Clear()
	c = color.RGBA{R: 32, G: 32, B: 32, A: 32}
	drawOutline(cursorImage, cursorImage.Bounds(), 1, c)
	imgLayer, ok := m.Layer().(*ImageLayer)
	if ok {
		for _, p := range imgLayer.TilePoses(imgLayer.TileAt(m.Pos)) {
			if !p.In(camRect.ImageRectangle()) {
				continue
			}
			op := ebiten.DrawImageOptions{}
			op.Blend = ebiten.BlendSourceOver
			op.GeoM.Translate((float64(p.X)-float64(camRect.Min.X))*tileSize, (float64(p.Y)-float64(camRect.Min.Y))*tileSize)
			op.GeoM.Concat(toScreen)
			screen.DrawImage(cursorImage, &op)
		}
	}

	if g.FocusWidget != g.ModeWidget {
		shadeImage(screen, color.RGBA{A: 128})
	}
}

// activeTileLayersDraw draws the 8-slot layer preview panel for the current tile.
func activeTileLayersDraw(g *Game, w *Widget) {
	m := g.NormalMode
	c := color.RGBA{R: 192, G: 192, B: 192, A: 255}
	drawOutline(g.screen, w.Bounds, 2, c)
	bounds := w.Bounds.Inset(2)
	screen := g.screen.SubImage(bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Scale(2, 2)
	toScreen.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
	// Keep an 8-slot window [bottom..top] with a 2-slot margin around CurLayer.
	// scrollBottom starts at 0 (0..7); CurLayer=0 shifts it down to -2 (-2..5).
	numSlots := 8
	margin := 2
	bottom := m.scrollBottom
	top := bottom + numSlots - 1
	if m.CurLayer < bottom+margin {
		bottom = m.CurLayer - margin
		top = bottom + numSlots - 1
	}
	if m.CurLayer > top-margin {
		top = m.CurLayer + margin
		bottom = top - (numSlots - 1)
	}
	m.scrollBottom = bottom
	p := m.VisualPos()
	x1, x2 := int(math.Floor(p.X)), int(math.Ceil(p.X))
	y1, y2 := int(math.Floor(p.Y)), int(math.Ceil(p.Y))
	// Slot 0 is at the bottom and slot 7 is at the top, matching layer order.
	drawLayer := func(layer int, l Layer) {
		slot := layer - bottom
		if slot < 0 || slot >= numSlots {
			return
		}
		yOffset := numSlots - 1 - slot
		tileBounds := image.Rect(0, 0, tileSize*2, tileSize*2).Add(image.Pt(0, yOffset*tileSize*2)).Add(bounds.Min)
		tileImg := screen.SubImage(tileBounds).(*ebiten.Image)
		for y := y1; y <= y2; y++ {
			for x := x1; x <= x2; x++ {
				img := l.ImageAt(image.Pt(x, y))
				if img == nil {
					continue
				}
				op := ebiten.DrawImageOptions{}
				op.GeoM.Translate(0, float64(yOffset*tileSize))
				op.GeoM.Translate((float64(x)-p.X)*tileSize, (float64(y)-p.Y)*tileSize)
				op.GeoM.Concat(toScreen)
				tileImg.DrawImage(img, &op)
			}
		}
	}
	for i, l := range m.World.ImageLayers {
		drawLayer(i, l)
	}
	for i, l := range m.World.InteractionLayers {
		drawLayer(-1-i, l)
	}
	// draw cursor
	cursorSlot := m.CurLayer - bottom
	cursorYOffset := numSlots - 1 - cursorSlot
	cursorBounds := image.Rect(0, 0, tileSize*2, tileSize*2).Add(image.Pt(0, cursorYOffset*tileSize*2)).Add(bounds.Min)
	c = color.RGBA{R: 192, G: 192, B: 64, A: 128}
	drawOutline(screen, cursorBounds, 2, c)
	if g.FocusWidget != g.ModeWidget {
		shadeImage(screen, color.RGBA{A: 128})
	}
}
