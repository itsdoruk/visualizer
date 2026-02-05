package main

import (
	"math"
	"math/rand"
)

type HitScanResult struct {
	HitEnemy int // -1 none
	Dist     float64
	MapX     int
	MapY     int
	HitWall  bool
}

func hitscan(w *World, enemies []Enemy, ox, oy, angle, maxDist float64) HitScanResult {
	res := HitScanResult{HitEnemy: -1, Dist: maxDist}
	dirX, dirY := math.Cos(angle), math.Sin(angle)

	// Step along ray; check walls via DDA-ish sampling + enemy radii.
	const step = 0.08
	steps := int(maxDist / step)
	for i := 1; i <= steps; i++ {
		x := ox + dirX*float64(i)*step
		y := oy + dirY*float64(i)*step
		mx, my := int(x), int(y)
		if w.solid(mx, my) {
			res.HitWall = true
			res.Dist = float64(i) * step
			res.MapX, res.MapY = mx, my
			break
		}
		for ei := range enemies {
			e := &enemies[ei]
			if !e.Alive {
				continue
			}
			if dist2(x, y, e.X, e.Y) <= e.Radius*e.Radius {
				res.HitEnemy = ei
				res.Dist = float64(i) * step
				return res
			}
		}
	}
	return res
}

func (g *Game) fireWeapon(rng *rand.Rand) {
	p := &g.Player
	wpn := p.currentWeapon()
	if p.FireCD > 0 {
		return
	}
	if wpn.AmmoUse > 0 && p.Ammo < wpn.AmmoUse {
		p.setMsg("Out of ammo")
		return
	}
	p.FireCD = wpn.Cooldown
	p.Ammo -= wpn.AmmoUse
	if p.Ammo < 0 {
		p.Ammo = 0
	}
	p.Muzzle = 0.08
	g.sfxShoot()

	kills := 0
	damageDealt := 0
	for i := 0; i < wpn.Pellets; i++ {
		spread := (rng.Float64()*2 - 1) * wpn.Spread
		ang := p.Angle + spread
		hit := hitscan(&g.World, g.Enemies, p.X, p.Y, ang, wpn.Range)
		if hit.HitEnemy >= 0 {
			died, sc := g.Enemies[hit.HitEnemy].takeDamage(wpn.Damage)
			damageDealt += wpn.Damage
			if died {
				p.Score += sc
				kills++
				g.spawnGibs(g.Enemies[hit.HitEnemy].X, g.Enemies[hit.HitEnemy].Y, rng)
			} else {
				g.spawnSparks(g.Enemies[hit.HitEnemy].X, g.Enemies[hit.HitEnemy].Y, rng)
			}
		} else if hit.HitWall {
			g.spawnSparks(p.X+math.Cos(ang)*hit.Dist, p.Y+math.Sin(ang)*hit.Dist, rng)
		}
	}
	switch {
	case kills > 1:
		p.setMsg("MULTI-KILL +" + itoaScore(kills))
	case kills == 1:
		p.setMsg("Enemy down")
	case damageDealt > 0:
		p.setMsg("Hit")
	}
}

func itoaScore(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (g *Game) collectPickups() {
	p := &g.Player
	for i := range g.World.Pickups {
		pk := &g.World.Pickups[i]
		if !pk.Alive {
			continue
		}
		if dist2(p.X, p.Y, pk.X, pk.Y) > 0.45*0.45 {
			continue
		}
		switch pk.Kind {
		case PickupHealth:
			if p.HP >= p.MaxHP {
				continue
			}
			p.heal(pk.Value)
			p.setMsg("+" + itoaScore(pk.Value) + " HP")
		case PickupAmmo:
			p.Ammo += pk.Value
			if p.Ammo > 200 {
				p.Ammo = 200
			}
			p.setMsg("+" + itoaScore(pk.Value) + " ammo")
		case PickupKey:
			p.Keys += pk.Value
			p.setMsg("Key acquired")
		case PickupArmor:
			p.addArmor(pk.Value)
			p.setMsg("+" + itoaScore(pk.Value) + " armor")
		case PickupScore:
			p.Score += pk.Value
			p.setMsg("+" + itoaScore(pk.Value) + " score")
		case PickupShotgun:
			p.Weapons[WeaponShotgun].Owned = true
			p.Weapon = WeaponShotgun
			p.Ammo += 8
			p.setMsg("SHOTGUN acquired")
		}
		pk.Alive = false
		g.sfxPickup()
	}
}

type Particle struct {
	X, Y    float64
	VX, VY  float64
	Life    float64
	MaxLife float64
	Glyph   rune
	Color   int
	Alive   bool
}

func (g *Game) spawnSparks(x, y float64, rng *rand.Rand) {
	for i := 0; i < 5; i++ {
		a := rng.Float64() * 2 * math.Pi
		sp := 1.5 + rng.Float64()*2.5
		g.Particles = append(g.Particles, Particle{
			X: x, Y: y,
			VX: math.Cos(a) * sp, VY: math.Sin(a) * sp,
			Life: 0.25 + rng.Float64()*0.2, MaxLife: 0.45,
			Glyph: '*', Color: 228, Alive: true,
		})
	}
}

func (g *Game) spawnGibs(x, y float64, rng *rand.Rand) {
	for i := 0; i < 10; i++ {
		a := rng.Float64() * 2 * math.Pi
		sp := 0.8 + rng.Float64()*2.2
		g.Particles = append(g.Particles, Particle{
			X: x, Y: y,
			VX: math.Cos(a) * sp, VY: math.Sin(a) * sp,
			Life: 0.4 + rng.Float64()*0.5, MaxLife: 0.9,
			Glyph: ':', Color: 160, Alive: true,
		})
	}
}

func (g *Game) updateParticles(dt float64) {
	n := 0
	for i := range g.Particles {
		p := &g.Particles[i]
		if !p.Alive {
			continue
		}
		p.Life -= dt
		if p.Life <= 0 {
			p.Alive = false
			continue
		}
		p.X += p.VX * dt
		p.Y += p.VY * dt
		p.VX *= 0.92
		p.VY *= 0.92
		g.Particles[n] = *p
		n++
	}
	g.Particles = g.Particles[:n]
}
