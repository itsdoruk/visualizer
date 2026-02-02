package main

import "math"

type Sprite struct {
	X, Y  float64
	Glyph rune
	Color int
	Scale float64 // height scale vs wall-at-distance-1
	Depth float64 // filled during project
	ScreenX int
	DrawStart int
	DrawEnd   int
	Alive bool
}

func collectSprites(g *Game) []Sprite {
	var out []Sprite
	for i := range g.Enemies {
		e := &g.Enemies[i]
		if !e.Alive && e.Anim > 2.5 {
			continue
		}
		col := e.Color
		ch := e.spriteRune()
		sc := 0.85
		if e.Kind == EnemyBrute {
			sc = 1.15
		}
		if e.Kind == EnemyScout {
			sc = 0.7
		}
		if !e.Alive {
			col = 240
			sc = 0.4
		}
		out = append(out, Sprite{X: e.X, Y: e.Y, Glyph: ch, Color: col, Scale: sc, Alive: true})
	}
	for i := range g.World.Pickups {
		pk := &g.World.Pickups[i]
		if !pk.Alive {
			continue
		}
		ch, col := pickupVisual(pk.Kind)
		bob := math.Sin(pk.Bob)*0.05
		out = append(out, Sprite{X: pk.X, Y: pk.Y + bob, Glyph: ch, Color: col, Scale: 0.45, Alive: true})
	}
	for i := range g.Particles {
		p := &g.Particles[i]
		if !p.Alive {
			continue
		}
		out = append(out, Sprite{X: p.X, Y: p.Y, Glyph: p.Glyph, Color: p.Color, Scale: 0.25, Alive: true})
	}
	return out
}

func pickupVisual(k PickupKind) (rune, int) {
	switch k {
	case PickupHealth:
		return '+', 196
	case PickupAmmo:
		return '=', 220
	case PickupKey:
		return 'K', 226
	case PickupArmor:
		return 'R', 39
	case PickupScore:
		return '$', 190
	case PickupShotgun:
		return 'S', 208
	default:
		return '?', 255
	}
}
