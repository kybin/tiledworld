package main

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

func keyDirection(k ebiten.Key) image.Point {
	switch k {
	case ebiten.KeyArrowUp:
		return image.Pt(0, -1)
	case ebiten.KeyArrowDown:
		return image.Pt(0, 1)
	case ebiten.KeyArrowLeft:
		return image.Pt(-1, 0)
	case ebiten.KeyArrowRight:
		return image.Pt(1, 0)
	}
	return image.Pt(0, 0)
}

type Mover struct {
	Pos       image.Point
	OldPos    image.Point
	Direction image.Point
	steps     int
}

// FaceTo sets the facing direction toward p.
func (m *Mover) FaceTo(p image.Point) {
	if p == m.Pos {
		return
	}
	dir := p.Sub(m.Pos)
	if dir.X > 1 {
		dir.X = 1
	} else if dir.X < -1 {
		dir.X = -1
	}
	if dir.Y > 1 {
		dir.Y = 1
	} else if dir.Y < -1 {
		dir.Y = -1
	}
	m.Direction = dir
}

func (m *Mover) MoveTo(p image.Point) {
	if m.steps != 0 {
		return
	}
	m.FaceTo(p)
	m.OldPos = m.Pos
	m.Pos = p
}

func (m *Mover) JumpTo(p image.Point) {
	m.steps = 0
	m.MoveTo(p)
	m.OldPos = m.Pos
}

func (m *Mover) Step() {
	if m.Pos == m.OldPos {
		return
	}
	m.steps += 1
	if m.steps >= maxSteps {
		m.OldPos = m.Pos
		m.steps = 0
	}
}

func (m *Mover) VisualPos() point {
	dir := m.Pos.Sub(m.OldPos)
	return point{
		float64(m.OldPos.X) + float64(dir.X)*float64(m.steps)/maxSteps,
		float64(m.OldPos.Y) + float64(dir.Y)*float64(m.steps)/maxSteps,
	}
}
