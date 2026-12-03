package main

import (
	"bytes"
	"encoding/gob"
	"image"
	"image/color"
	"testing"
)

// TestWorldDataInteractionRoundTrip verifies that interaction layers survive a gob round-trip.
func TestWorldDataInteractionRoundTrip(t *testing.T) {
	// Build a world with two interaction layers and a shared tile.
	w := NewWorld(image.Pt(0, 0))
	w.AddInteractionLayer()
	w.AddInteractionLayer()
	shared := &InteractionTile{Block: true}
	w.InteractionLayers[0].PutTile(image.Pt(0, 0), shared)
	w.InteractionLayers[0].PutTile(image.Pt(1, 0), shared)
	w.InteractionLayers[1].PutTile(image.Pt(2, 3), &InteractionTile{Block: false})
	// Encode and decode through gob.
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(w.ToData())
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var data WorldData
	err = gob.NewDecoder(&buf).Decode(&data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Reload into a new world and verify layer count.
	got := NewWorld(image.Pt(0, 0))
	got.FromData(&data)
	if len(got.InteractionLayers) != 2 {
		t.Fatalf("layers: want 2, got %d", len(got.InteractionLayers))
	}
	// Verify shared tile pointer and Block flag on layer 0.
	t0 := got.InteractionLayers[0].TileAt(image.Pt(0, 0))
	t1 := got.InteractionLayers[0].TileAt(image.Pt(1, 0))
	if t0 == nil || t1 == nil {
		t.Fatalf("missing tiles on layer 0: %v, %v", t0, t1)
	}
	if t0 != t1 {
		t.Fatalf("shared tile split after reload")
	}
	if !t0.Block {
		t.Fatalf("block: want true, got false")
	}
	// Verify unblocked tile on layer 1.
	t2 := got.InteractionLayers[1].TileAt(image.Pt(2, 3))
	if t2 == nil || t2.Block {
		t.Fatalf("layer 1 tile: want unblocked, got %v", t2)
	}
}

// TestWorldDataImageRoundTrip verifies that WorldData image data survives a gob round-trip.
// It checks pixel values and shared tile restoration in FromData.
func TestWorldDataImageRoundTrip(t *testing.T) {
	// Build WorldData directly instead of calling ToData, because ToData calls
	// ebiten.Image.ReadPixels which panics outside ebiten.RunGame.
	img1 := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	wantColor := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	img1.SetRGBA(0, 0, wantColor)
	img2 := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	src := &WorldData{
		ImageMap: map[Point3]int{
			{X: 0, Y: 0, Z: 0}: 1,
			{X: 1, Y: 0, Z: 0}: 1,
			{X: 2, Y: 3, Z: 1}: 2,
		},
		Image: map[int]image.RGBA{
			1: *img1,
			2: *img2,
		},
	}
	// Encode and decode through gob.
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(src)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var data WorldData
	err = gob.NewDecoder(&buf).Decode(&data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// Verify decoded pixel color.
	decodedImg := data.Image[1]
	gotColor := decodedImg.RGBAAt(0, 0)
	if gotColor != wantColor {
		t.Fatalf("pixel: want %v, got %v", wantColor, gotColor)
	}
	// Reload into a new world and verify layer count.
	got := NewWorld(image.Pt(0, 0))
	got.FromData(&data)
	if len(got.ImageLayers) != 2 {
		t.Fatalf("layers: want 2, got %d", len(got.ImageLayers))
	}
	// Verify shared tile pointer on layer 0 and tile on layer 1.
	t0 := got.ImageLayers[0].TileAt(image.Pt(0, 0))
	t1 := got.ImageLayers[0].TileAt(image.Pt(1, 0))
	if t0 == nil || t1 == nil {
		t.Fatalf("missing tiles on layer 0: %v, %v", t0, t1)
	}
	if t0 != t1 {
		t.Fatalf("shared tile split after reload")
	}
	t2 := got.ImageLayers[1].TileAt(image.Pt(2, 3))
	if t2 == nil {
		t.Fatalf("missing tile on layer 1")
	}
}
