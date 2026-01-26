package main

import "math"

// Tile kinds.
const (
	TileEmpty  = 0
	TileBrick  = 1
	TileStone  = 2
	TilePillar = 3
	TileTech   = 4
	TileBlood  = 5
	TileDoor   = 8 // closed door (solid); opens into Door entity
	TileLocked = 9 // needs key
	TileExit   = 7 // level exit trigger (walk-on)
)

type Door struct {
	X, Y     int
	Open     float64 // 0 closed .. 1 fully open
	Opening  bool
	Closing  bool
	Locked   bool
	Speed    float64
}

type PickupKind int

const (
	PickupHealth PickupKind = iota
	PickupAmmo
	PickupKey
	PickupArmor
	PickupScore
	PickupShotgun
)

type Pickup struct {
	X, Y   float64
	Kind   PickupKind
	Alive  bool
	Bob    float64
	Value  int
}

type World struct {
	Width, Height int
	Cells         [][]int
	Doors         []Door
	Pickups       []Pickup
	Name          string
	SpawnX        float64
	SpawnY        float64
	SpawnAngle    float64
}

func (w *World) solid(x, y int) bool {
	if x < 0 || y < 0 || x >= w.Width || y >= w.Height {
		return true
	}
	c := w.Cells[y][x]
	if c == TileEmpty || c == TileExit {
		return false
	}
	if c == TileDoor || c == TileLocked {
		d := w.doorAt(x, y)
		if d != nil && d.Open > 0.85 {
			return false
		}
		return true
	}
	return c != 0
}

func (w *World) blocksSight(x, y int) bool {
	return w.solid(x, y)
}

func (w *World) cell(x, y int) int {
	if x < 0 || y < 0 || x >= w.Width || y >= w.Height {
		return TileBrick
	}
	return w.Cells[y][x]
}

func (w *World) doorAt(x, y int) *Door {
	for i := range w.Doors {
		if w.Doors[i].X == x && w.Doors[i].Y == y {
			return &w.Doors[i]
		}
	}
	return nil
}

func (w *World) updateDoors(dt float64) {
	for i := range w.Doors {
		d := &w.Doors[i]
		if d.Opening {
			d.Open += d.Speed * dt
			if d.Open >= 1 {
				d.Open = 1
				d.Opening = false
			}
		} else if d.Closing {
			d.Open -= d.Speed * dt
			if d.Open <= 0 {
				d.Open = 0
				d.Closing = false
			}
		}
	}
}

func (w *World) tryUseDoor(px, py, angle float64, hasKey bool) (msg string, usedKey bool) {
	// Probe a short distance in front of the player.
	fx := px + math.Cos(angle)*1.15
	fy := py + math.Sin(angle)*1.15
	mx, my := int(fx), int(fy)
	d := w.doorAt(mx, my)
	if d == nil {
		// also check adjacent cell under feet+forward
		mx, my = int(px+math.Cos(angle)*0.7), int(py+math.Sin(angle)*0.7)
		d = w.doorAt(mx, my)
	}
	if d == nil {
		return "", false
	}
	if d.Locked {
		if !hasKey {
			return "LOCKED — find a key", false
		}
		d.Locked = false
		w.Cells[d.Y][d.X] = TileDoor
		d.Opening = true
		d.Closing = false
		return "Unlocked door", true
	}
	if d.Open < 0.1 {
		d.Opening = true
		d.Closing = false
		return "Door opens", false
	}
	d.Closing = true
	d.Opening = false
	return "Door closes", false
}

func (w *World) wallPassableForMove(x, y float64, radius float64) bool {
	minX := int(math.Floor(x - radius))
	maxX := int(math.Floor(x + radius))
	minY := int(math.Floor(y - radius))
	maxY := int(math.Floor(y + radius))
	for cy := minY; cy <= maxY; cy++ {
		for cx := minX; cx <= maxX; cx++ {
			if !w.solid(cx, cy) {
				continue
			}
			closestX := clamp(x, float64(cx), float64(cx+1))
			closestY := clamp(y, float64(cy), float64(cy+1))
			ddx, ddy := x-closestX, y-closestY
			if ddx*ddx+ddy*ddy < radius*radius {
				return false
			}
		}
	}
	return true
}
