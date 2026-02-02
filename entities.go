package main

import (
	"math"
	"math/rand"
)

type EnemyKind int

const (
	EnemyGrunt EnemyKind = iota
	EnemyScout
	EnemyBrute
)

type EnemyState int

const (
	EnemyIdle EnemyState = iota
	EnemyChase
	EnemyAttack
	EnemyHurt
	EnemyDead
)

type Enemy struct {
	X, Y      float64
	Kind      EnemyKind
	HP        int
	MaxHP     int
	Speed     float64
	Damage    int
	Radius    float64
	State     EnemyState
	Alive     bool
	AttackCD  float64
	HurtTimer float64
	Anim      float64
	Sight     float64
	Score     int
	Glyph     rune
	Color     int
}

func newEnemy(x, y float64, kind EnemyKind) Enemy {
	e := Enemy{X: x, Y: y, Kind: kind, Alive: true, State: EnemyIdle, Radius: 0.28}
	switch kind {
	case EnemyScout:
		e.HP, e.MaxHP = 40, 40
		e.Speed = 2.6
		e.Damage = 6
		e.Sight = 10
		e.Score = 150
		e.Glyph = 's'
		e.Color = 214
	case EnemyBrute:
		e.HP, e.MaxHP = 140, 140
		e.Speed = 1.35
		e.Damage = 18
		e.Sight = 8
		e.Score = 400
		e.Glyph = 'E'
		e.Color = 160
		e.Radius = 0.35
	default: // grunt
		e.HP, e.MaxHP = 70, 70
		e.Speed = 1.9
		e.Damage = 10
		e.Sight = 9
		e.Score = 200
		e.Glyph = 'e'
		e.Color = 203
	}
	return e
}

func (e *Enemy) spriteRune() rune {
	if !e.Alive || e.State == EnemyDead {
		return '%'
	}
	if e.State == EnemyHurt {
		return '*'
	}
	if e.State == EnemyAttack {
		return '¥'
	}
	switch e.Kind {
	case EnemyScout:
		return 's'
	case EnemyBrute:
		return 'E'
	default:
		return 'e'
	}
}

func (e *Enemy) takeDamage(amount int) (died bool, score int) {
	if !e.Alive {
		return false, 0
	}
	e.HP -= amount
	e.HurtTimer = 0.18
	e.State = EnemyHurt
	if e.HP <= 0 {
		e.HP = 0
		e.Alive = false
		e.State = EnemyDead
		return true, e.Score
	}
	return false, 0
}

func hasLineOfSight(w *World, x0, y0, x1, y1 float64) bool {
	dx := x1 - x0
	dy := y1 - y0
	steps := int(math.Ceil(math.Hypot(dx, dy) * 4))
	if steps < 1 {
		return true
	}
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := x0 + dx*t
		y := y0 + dy*t
		if w.blocksSight(int(x), int(y)) {
			return false
		}
	}
	return true
}

func updateEnemies(enemies []Enemy, w *World, px, py float64, dt float64, rng *rand.Rand) (playerDamage int) {
	for i := range enemies {
		e := &enemies[i]
		if !e.Alive {
			e.Anim += dt
			continue
		}
		e.Anim += dt
		if e.HurtTimer > 0 {
			e.HurtTimer -= dt
		}
		if e.AttackCD > 0 {
			e.AttackCD -= dt
		}

		d := dist(e.X, e.Y, px, py)
		see := d < e.Sight && hasLineOfSight(w, e.X, e.Y, px, py)

		switch e.State {
		case EnemyHurt:
			if e.HurtTimer <= 0 {
				if see {
					e.State = EnemyChase
				} else {
					e.State = EnemyIdle
				}
			}
		case EnemyIdle:
			if see {
				e.State = EnemyChase
			} else if rng.Float64() < dt*0.3 {
				// idle wander nudge
				a := rng.Float64() * 2 * math.Pi
				nx := e.X + math.Cos(a)*e.Speed*dt*0.4
				ny := e.Y + math.Sin(a)*e.Speed*dt*0.4
				if w.wallPassableForMove(nx, e.Y, e.Radius) {
					e.X = nx
				}
				if w.wallPassableForMove(e.X, ny, e.Radius) {
					e.Y = ny
				}
			}
		case EnemyChase:
			if !see && d > e.Sight*1.3 {
				e.State = EnemyIdle
				break
			}
			if d < 0.85 {
				e.State = EnemyAttack
				break
			}
			ang := angleTo(e.X, e.Y, px, py)
			// slight path jitter
			ang += (rng.Float64() - 0.5) * 0.2
			step := e.Speed * dt
			nx := e.X + math.Cos(ang)*step
			ny := e.Y + math.Sin(ang)*step
			if w.wallPassableForMove(nx, e.Y, e.Radius) {
				e.X = nx
			} else {
				// try slide
				nx2 := e.X + math.Cos(ang+0.7)*step
				if w.wallPassableForMove(nx2, e.Y, e.Radius) {
					e.X = nx2
				}
			}
			if w.wallPassableForMove(e.X, ny, e.Radius) {
				e.Y = ny
			} else {
				ny2 := e.Y + math.Sin(ang-0.7)*step
				if w.wallPassableForMove(e.X, ny2, e.Radius) {
					e.Y = ny2
				}
			}
		case EnemyAttack:
			if d > 1.1 {
				e.State = EnemyChase
				break
			}
			if e.AttackCD <= 0 {
				playerDamage += e.Damage
				e.AttackCD = 0.7
				if e.Kind == EnemyBrute {
					e.AttackCD = 0.95
				}
				if e.Kind == EnemyScout {
					e.AttackCD = 0.5
				}
			}
		}
	}
	return playerDamage
}
