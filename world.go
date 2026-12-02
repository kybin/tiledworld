package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type Point3 struct {
	X, Y, Z int
}

type SaveData struct {
	WorldData *WorldData
	CharData  *WorldData
}

type WorldData struct {
	Map       map[Point3]int
	TileImage map[int]*image.RGBA
}

type World struct {
	// World bounds in tile unit.
	Camera *Camera
	// Size defines world size, world is infinite in direction where size is zero.
	// eg) Size.X = 0 means x direction of the world is infinite.
	Size   image.Point
	Layers []Layer
}

func NewWorld(size image.Point) *World {
	w := &World{
		Size:   size,
		Layers: []Layer{NewImageLayer()},
	}
	return w
}

// AddLayer appends a layer to the world and returns its index.
func (w *World) AddLayer(l Layer) int {
	w.Layers = append(w.Layers, l)
	return len(w.Layers) - 1
}

func (w *World) RemoveLayer(i int) error {
	if i < 0 {
		return fmt.Errorf("don't accept negative index: %v", i)
	}
	if i >= len(w.Layers) {
		return fmt.Errorf("index exceeded number of layers: %v", i)
	}
	if len(w.Layers) <= 1 {
		return fmt.Errorf("world should have at lease 1 layer")
	}
	w.Layers = append(w.Layers[:i], w.Layers[i+1:]...)
	return nil
}

// IsBlocked reports whether any interaction layer blocks movement at p.
func (w *World) IsBlocked(p image.Point) bool {
	for _, l := range w.Layers {
		il, ok := l.(*InteractionLayer)
		if !ok {
			continue
		}
		t := il.TileAt(p)
		if t != nil && t.Block {
			return true
		}
	}
	return false
}

func (w *World) ToData() *WorldData {
	d := &WorldData{
		Map:       make(map[Point3]int),
		TileImage: make(map[int]*image.RGBA),
	}
	tileID := make(map[*ImageTile]int)
	for i, l := range w.Layers {
		imgLayer, ok := l.(*ImageLayer)
		if !ok {
			continue
		}
		for p, tile := range imgLayer.Map {
			if tile == nil {
				log.Fatal("should not have nil in world map")
			}
			id := tileID[tile]
			if id == 0 {
				// unknown tile
				id = len(tileID) + 1
				tileID[tile] = id
				img := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
				tile.Image.ReadPixels(img.Pix)
				d.TileImage[id] = img
			}
			p3 := Point3{X: p.X, Y: p.Y, Z: i}
			d.Map[p3] = id
		}
	}
	return d
}

func (w *World) FromData(d *WorldData) {
	if d == nil {
		return
	}
	getTile := make(map[int]*ImageTile)
	for p3, id := range d.Map {
		for len(w.Layers)-1 < p3.Z {
			w.Layers = append(w.Layers, NewImageLayer())
		}
		t := getTile[id]
		if t == nil {
			img := d.TileImage[id]
			t = &ImageTile{}
			t.Image = ebiten.NewImage(tileSize, tileSize)
			t.Image.WritePixels(img.Pix)
			getTile[id] = t
		}
		p := image.Point{p3.X, p3.Y}
		imgLayer, ok := w.Layers[p3.Z].(*ImageLayer)
		if !ok {
			continue
		}
		imgLayer.Map[p] = t
	}
}

type LayerType string

const (
	LayerTypeImage       LayerType = "Image"
	LayerTypeInteraction LayerType = "Interaction"
)

type Layer interface {
	Type() LayerType
	ClearTile(p image.Point)
	DuplicateTile(from image.Point, to image.Point)
	MakeTileUnique(p image.Point)
	ImageAt(p image.Point) *ebiten.Image
}

type ImageLayer struct {
	Map map[image.Point]*ImageTile
}

func NewImageLayer() *ImageLayer {
	return &ImageLayer{
		Map: make(map[image.Point]*ImageTile),
	}
}

// Type returns the layer type for ImageLayer.
func (l *ImageLayer) Type() LayerType {
	return LayerTypeImage
}

func (l *ImageLayer) NewTile(p image.Point) *ImageTile {
	l.ClearTile(p)
	tile := &ImageTile{}
	tile.Image = ebiten.NewImage(tileSize, tileSize)
	l.Map[p] = tile
	return tile
}

func (l *ImageLayer) ClearTile(p image.Point) {
	delete(l.Map, p)
	// TODO: clear the tile when all its references are gone
}

func (l *ImageLayer) PutTile(p image.Point, t *ImageTile) {
	if t == nil {
		l.ClearTile(p)
		return
	}
	l.Map[p] = t
}

func (l *ImageLayer) DuplicateTile(from image.Point, to image.Point) {
	tile, ok := l.Map[from]
	if !ok {
		l.ClearTile(to)
		return
	}
	l.Map[to] = tile
}

func (l *ImageLayer) MakeTileUnique(p image.Point) {
	old, ok := l.Map[p]
	if !ok {
		return
	}
	tile := l.NewTile(p)
	draw.Draw(tile.Image, tile.Image.Bounds(), old.Image, image.Pt(0, 0), draw.Src)
}

func (l *ImageLayer) TileAt(p image.Point) *ImageTile {
	return l.Map[p]
}

func (l *ImageLayer) ImageAt(p image.Point) *ebiten.Image {
	t := l.Map[p]
	if t == nil {
		return nil
	}
	return t.Image
}

func (l *ImageLayer) TilePoses(tile *ImageTile) []image.Point {
	pts := make([]image.Point, 0)
	for pt, t := range l.Map {
		if tile == t {
			pts = append(pts, pt)
		}
	}
	return pts
}

type ImageTile struct {
	Image *ebiten.Image
}

type InteractionLayer struct {
	Map map[image.Point]*InteractionTile
}

func NewInteractionLayer() *InteractionLayer {
	return &InteractionLayer{
		Map: make(map[image.Point]*InteractionTile),
	}
}

// Type returns the layer type for InteractionLayer.
func (l *InteractionLayer) Type() LayerType {
	return LayerTypeInteraction
}

func (l *InteractionLayer) NewTile(p image.Point) *InteractionTile {
	l.ClearTile(p)
	tile := &InteractionTile{}
	l.Map[p] = tile
	return tile
}

func (l *InteractionLayer) ClearTile(p image.Point) {
	delete(l.Map, p)
}

func (l *InteractionLayer) PutTile(p image.Point, t *InteractionTile) {
	if t == nil {
		l.ClearTile(p)
		return
	}
	l.Map[p] = t
}

func (l *InteractionLayer) DuplicateTile(from image.Point, to image.Point) {
	tile, ok := l.Map[from]
	if !ok {
		l.ClearTile(to)
		return
	}
	l.Map[to] = tile
}

func (l *InteractionLayer) MakeTileUnique(p image.Point) {
	old, ok := l.Map[p]
	if !ok {
		return
	}
	copied := *old
	l.Map[p] = &copied
}

func (l *InteractionLayer) TileAt(p image.Point) *InteractionTile {
	return l.Map[p]
}

var blockTileImage *ebiten.Image

// ImageAt returns a translucent red tile image when the tile at p blocks movement.
func (l *InteractionLayer) ImageAt(p image.Point) *ebiten.Image {
	t := l.Map[p]
	if t == nil || !t.Block {
		return nil
	}
	if blockTileImage == nil {
		blockTileImage = ebiten.NewImage(tileSize, tileSize)
		blockTileImage.Fill(color.RGBA{R: 64, A: 64})
	}
	return blockTileImage
}

type InteractionTile struct {
	Block bool
}
