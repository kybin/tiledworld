package main

import (
	"encoding/gob"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	tileSize  = 16
	zoomScale = 8
	// maxSteps defines how many visual steps the cursor will have when its position changed.
	maxSteps = 3
)

var (
	faceSource *text.GoTextFaceSource
)

func init() {
	f, err := os.Open("data/font/PixelOperator.ttf")
	if err != nil {
		log.Fatal(err)
	}
	s, err := text.NewGoTextFaceSource(f)
	if err != nil {
		log.Fatal(err)
	}
	faceSource = s
}

type Game struct {
	MenuBarWidget                *Widget
	ModeWidget                   *Widget
	FocusWidget                  *Widget
	MenuBar                      *MenuBar
	NormalMode                   *NormalMode
	WorldMode                    *NormalMode
	CharMode                     *NormalMode
	ZoomMode                     *ZoomMode
	SaveFile                     string
	Dirty                        *bool
	askingQuitWithUnsavedChanges bool
	worldStopped                 bool
	Bounds                       image.Rectangle
	Widget                       *Widget
	screen                       *ebiten.Image
}

func (g *Game) Update() error {
	err := g.Widget.UpdateRecursive(g)
	if err != nil && err != UpdateHandled {
		return err
	}
	g.Widget.TickRecursive(g)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Clear()
	g.screen = screen
	g.Widget.DrawRecursive(g)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 640, 480
}

func (g *Game) save() {
	f, err := os.Create("save")
	if err == nil {
		enc := gob.NewEncoder(f)
		data := &SaveData{
			WorldData: g.WorldMode.World.ToData(),
			CharData:  g.CharMode.World.ToData(),
		}
		if err := enc.Encode(data); err != nil {
			log.Fatalf("save data: %v", err)
		}
		f.Close()
	}
}

func gameUpdate(g *Game, w *Widget) error {
	keys := inpututil.AppendPressedKeys(nil)
	ctrl := false
	for _, k := range keys {
		if k == ebiten.KeyControl {
			ctrl = true
		}
	}
	if g.askingQuitWithUnsavedChanges {
		if inpututil.IsKeyJustPressed(ebiten.KeyY) {
			return ebiten.Termination
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyN) {
			g.askingQuitWithUnsavedChanges = false
			return UpdateHandled
		}
		return UpdateHandled
	}
	if ctrl && inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if *g.Dirty {
			g.askingQuitWithUnsavedChanges = true
			return UpdateHandled
		}
		return ebiten.Termination
	}
	if ctrl && inpututil.IsKeyJustPressed(ebiten.KeyS) {
		g.save()
		*g.Dirty = false
		return UpdateHandled
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if g.NormalMode == g.WorldMode {
			g.NormalMode = g.CharMode
			return UpdateHandled
		}
		g.NormalMode = g.WorldMode
		return UpdateHandled
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		normalModeWidget := g.ModeWidget.Child("normal")
		zoomModeWidget := g.ModeWidget.Child("zoom")
		if g.ModeWidget.ActiveChild == normalModeWidget {
			if g.NormalMode.Layer().Type() != LayerTypeImage {
				return UpdateHandled
			}
			g.ModeWidget.ActiveChild = zoomModeWidget
		} else {
			g.ModeWidget.ActiveChild = normalModeWidget
		}
		g.FocusWidget = g.ModeWidget
		return UpdateHandled
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		menuWidget := g.Widget.Child("body/menu")
		if g.FocusWidget == g.ModeWidget {
			g.FocusWidget = menuWidget
		} else {
			g.FocusWidget = g.ModeWidget
		}
	}
	return nil
}

func gameNotifierDraw(g *Game, w *Widget) {
	screen := g.screen.SubImage(w.Bounds).(*ebiten.Image)
	toScreen := ebiten.GeoM{}
	toScreen.Translate(float64(w.Bounds.Min.X), float64(w.Bounds.Min.Y))
	if g.askingQuitWithUnsavedChanges {
		screen.Fill(color.RGBA{R: 32, G: 32, B: 32, A: 255})
		top := text.DrawOptions{
			LayoutOptions: text.LayoutOptions{
				SecondaryAlign: text.AlignEnd,
			},
		}
		top.GeoM.Translate(10, float64(w.Bounds.Size().Y)-10)
		top.GeoM.Concat(toScreen)
		top.ColorM.Scale(1, 1, 1, 1)
		text.Draw(
			screen,
			fmt.Sprintf("Want to quit without save your changes? (y/n)"),
			&text.GoTextFace{
				Source: faceSource,
				Size:   16,
			},
			&top,
		)
	}
}

func decodePng(fname string) (image.Image, error) {
	f, err := os.Open(fname)
	if err != nil {
		return nil, fmt.Errorf("open file: %v", err)
	}
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode png: %v", err)
	}
	return img, nil
}

func main() {
	// get World from save data if exists
	dirty := false
	menuBar := &MenuBar{
		Tiles: make([]*ImageTile, 0),
	}
	icons := []string{
		"data/icon/map.png",
		"data/icon/self.png",
		"data/icon/portal.png",
	}
	for _, fname := range icons {
		icon, err := decodePng(fname)
		if err != nil {
			log.Fatalf("load icon: %v", err)
		}
		menuBar.Tiles = append(menuBar.Tiles, &ImageTile{
			Image: ebiten.NewImageFromImage(icon),
		})
	}
	worldMode := &NormalMode{
		Dirty:   &dirty,
		Playing: true,
	}
	worldMode.WorldView = &WorldView{
		Camera: NewCamera(pt(0, 0), pt(12, 8)),
	}
	worldMode.WorldView.Camera.FollowMargin = 2
	worldMode.World = NewWorld(image.Point{})
	charMode := &NormalMode{
		Dirty: &dirty,
	}
	charMode.WorldView = &WorldView{
		Camera: NewCamera(pt(0, 0), pt(2, 2)),
	}
	charMode.World = NewWorld(image.Pt(2, 2))
	game := &Game{
		Bounds:     image.Rect(0, 0, 640, 480),
		MenuBar:    menuBar,
		NormalMode: worldMode,
		WorldMode:  worldMode,
		CharMode:   charMode,
		ZoomMode: &ZoomMode{
			Saturation: 255,
			Lightness:  128,
			Dirty:      &dirty,
		},
		Dirty: &dirty,
	}
	game.ZoomMode.CurrentNormalMode = &game.NormalMode
	gob.Register(SaveData{})
	saved := &SaveData{}
	f, err := os.Open("save")
	if err == nil {
		defer f.Close()
		dec := gob.NewDecoder(f)
		err = dec.Decode(saved)
		if err != nil {
			log.Fatalf("load data: %v", err)
		}
		game.WorldMode.World.FromData(saved.WorldData)
		game.CharMode.World.FromData(saved.CharData)
	}
	game.Widget = &Widget{
		Update: gameUpdate,
		Children: []*Widget{
			&Widget{
				Name: "body",
				Pin:  WidgetPinTop,
				Size: image.Pt(0, -32),
				Children: []*Widget{
					&Widget{
						Name:   "menu",
						Update: menuBarUpdate,
						Draw:   menuBarDraw,
						Pin:    WidgetPinTopLeft,
						Offset: image.Pt(10, 10),
						Size:   image.Pt(12*tileSize, tileSize).Mul(2).Add(image.Pt(4, 4)),
					},
					&Widget{
						Name: "mode",
						Children: []*Widget{
							&Widget{
								Name:   "normal",
								Update: normalModeUpdate,
								Tick:   normalModeTick,
								Children: []*Widget{
									&Widget{
										Name:   "world",
										Update: worldViewUpdate,
										Draw:   worldViewDraw,
										Pin:    WidgetPinTopLeft,
										Offset: image.Pt(10, tileSize*2+25),
										Size:   image.Pt(12*tileSize, 8*tileSize).Mul(2).Add(image.Pt(4, 4)),
									},
									&Widget{
										Name:   "activetile",
										Draw:   activeTileLayersDraw,
										Pin:    WidgetPinTopLeft,
										Offset: image.Pt(12*tileSize, 0).Mul(2).Add(image.Pt(25, tileSize*2+25)),
										Size:   image.Pt(tileSize, 8*tileSize).Mul(2).Add(image.Pt(4, 4)),
									},
									&Widget{
										Name:   "analyzer",
										Draw:   normalModeAnalyzerDraw,
										Pin:    WidgetPinTopRight,
										Offset: image.Pt(-10, 10),
										Size:   image.Pt(200, 200),
									},
									&Widget{
										Name:   "slots",
										Draw:   normalModeSlotsDraw,
										Pin:    WidgetPinBottom,
										Offset: image.Pt(0, -10),
										Size:   image.Pt(0, 100),
									},
								},
							},
							&Widget{
								Name: "zoom",
								Block: func(g *Game, w *Widget) bool {
									return g.ModeWidget != w
								},
								Update: zoomModeUpdate,
								Tick:   zoomModeTick,
								Children: []*Widget{
									&Widget{
										Name:   "pallete",
										Draw:   zoomModePalleteDraw,
										Pin:    WidgetPinTopLeft,
										Offset: image.Pt(10, tileSize*2+25),
									},
									&Widget{
										Name:   "tile",
										Update: zoomModeTileUpdate,
										Draw:   zoomModeTileDraw,
										Pin:    WidgetPinCenter,
										Size:   image.Pt(zoomScale*tileSize, zoomScale*tileSize).Mul(2).Add(image.Pt(4, 4)),
									},
								},
							},
						},
					},
				},
			}, &Widget{
				Name: "notifier",
				Draw: gameNotifierDraw,
				Pin:  WidgetPinBottom,
				Size: image.Pt(0, 32),
			},
		},
	}
	game.Widget.Build(nil)
	game.MenuBarWidget = game.Widget.Child("body/menu")
	game.ModeWidget = game.Widget.Child("body/mode")
	game.ModeWidget.ActiveChild = game.ModeWidget.Child("normal")
	game.FocusWidget = game.ModeWidget
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowResizable(true)
	ebiten.SetWindowTitle("Tiled World")
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetScreenFilterEnabled(false)
	ebiten.SetTPS(20)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
