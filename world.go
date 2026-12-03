package main

import (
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
	ImageMap       map[Point3]int
	Image          map[int]image.RGBA
	InteractionMap map[Point3]int
	Interaction    map[int]InteractionTile
}

type World struct {
	// World bounds in tile unit.
	Camera *Camera
	// Size defines world size, world is infinite in direction where size is zero.
	// eg) Size.X = 0 means x direction of the world is infinite.
	Size              image.Point
	ImageLayers       []*ImageLayer
	InteractionLayers []*InteractionLayer
}

func NewWorld(size image.Point) *World {
	w := &World{
		Size:        size,
		ImageLayers: []*ImageLayer{NewImageLayer()},
	}
	return w
}

// AddImageLayer appends an image layer and returns its layer index.
func (w *World) AddImageLayer() int {
	w.ImageLayers = append(w.ImageLayers, NewImageLayer())
	return len(w.ImageLayers) - 1
}

// AddInteractionLayer appends an interaction layer and returns its layer index.
func (w *World) AddInteractionLayer() int {
	w.InteractionLayers = append(w.InteractionLayers, NewInteractionLayer())
	return -len(w.InteractionLayers)
}

// Layer returns the layer at signed index i.
// Non-negative indices select image layers; negative indices select interaction layers.
func (w *World) Layer(i int) Layer {
	if i >= 0 {
		return w.ImageLayers[i]
	}
	return w.InteractionLayers[-i-1]
}

// AllLayers returns all image layers followed by all interaction layers.
func (w *World) AllLayers() []Layer {
	layers := make([]Layer, 0, len(w.ImageLayers)+len(w.InteractionLayers))
	for _, l := range w.ImageLayers {
		layers = append(layers, l)
	}
	for _, l := range w.InteractionLayers {
		layers = append(layers, l)
	}
	return layers
}

// IsBlocked reports whether any interaction layer blocks movement at p.
func (w *World) IsBlocked(p image.Point) bool {
	for _, l := range w.InteractionLayers {
		t := l.TileAt(p)
		if t != nil && t.Block {
			return true
		}
	}
	return false
}

// ToData converts the world into a serializable WorldData snapshot.
func (w *World) ToData() *WorldData {
	d := &WorldData{
		ImageMap:       make(map[Point3]int),
		Image:          make(map[int]image.RGBA),
		InteractionMap: make(map[Point3]int),
		Interaction:    make(map[int]InteractionTile),
	}
	imageTileID := make(map[*ImageTile]int)
	for i, imgLayer := range w.ImageLayers {
		for p, tile := range imgLayer.Map {
			if tile == nil {
				log.Fatal("should not have nil in world map")
			}
			id := imageTileID[tile]
			if id == 0 {
				// unknown tile
				id = len(imageTileID) + 1
				imageTileID[tile] = id
				img := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
				tile.Image.ReadPixels(img.Pix)
				d.Image[id] = *img
			}
			p3 := Point3{X: p.X, Y: p.Y, Z: i}
			d.ImageMap[p3] = id
		}
	}
	interactionTileID := make(map[*InteractionTile]int)
	for i, interLayer := range w.InteractionLayers {
		for p, tile := range interLayer.Map {
			if tile == nil {
				log.Fatal("should not have nil in world map")
			}
			id := interactionTileID[tile]
			if id == 0 {
				id = len(interactionTileID) + 1
				interactionTileID[tile] = id
				d.Interaction[id] = *tile
			}
			p3 := Point3{X: p.X, Y: p.Y, Z: i}
			d.InteractionMap[p3] = id
		}
	}
	return d
}

// FromData loads image and interaction layers from WorldData into the world.
func (w *World) FromData(d *WorldData) {
	if d == nil {
		return
	}
	getImageTile := make(map[int]*ImageTile)
	for p3, id := range d.ImageMap {
		for len(w.ImageLayers)-1 < p3.Z {
			w.ImageLayers = append(w.ImageLayers, NewImageLayer())
		}
		t := getImageTile[id]
		if t == nil {
			img := d.Image[id]
			t = &ImageTile{}
			t.Image = ebiten.NewImage(tileSize, tileSize)
			t.Image.WritePixels(img.Pix)
			getImageTile[id] = t
		}
		p := image.Point{p3.X, p3.Y}
		w.ImageLayers[p3.Z].Map[p] = t
	}
	getInteractionTile := make(map[int]*InteractionTile)
	for p3, id := range d.InteractionMap {
		for len(w.InteractionLayers)-1 < p3.Z {
			w.InteractionLayers = append(w.InteractionLayers, NewInteractionLayer())
		}
		t := getInteractionTile[id]
		if t == nil {
			copied := d.Interaction[id]
			t = &copied
			getInteractionTile[id] = t
		}
		p := image.Point{p3.X, p3.Y}
		w.InteractionLayers[p3.Z].Map[p] = t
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
