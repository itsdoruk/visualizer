package main

import "math"

const playerRadius = 0.22

type WeaponID int

const (
	WeaponFist WeaponID = iota
	WeaponPistol
	WeaponShotgun
)

type Weapon struct {
	ID       WeaponID
	Name     string
	Damage   int
	Spread   float64 // radians half-spread
	Pellets  int
	Range    float64
	Cooldown float64
	AmmoUse  int
	Owned    bool
}

type Player struct {
	X, Y      float64
	Angle     float64
	FOV       float64
	MoveSpeed float64
	RotSpeed  float64

	HP       int
	MaxHP    int
	Armor    int
	Ammo     int
	Keys     int
	Score    int
	Weapon   WeaponID
	Weapons  [3]Weapon
	FireCD   float64
	HurtFlash float64
	Muzzle    float64
	Msg       string
	MsgTimer  float64
}

func newPlayer(x, y, angle float64) Player {
	p := Player{
		X: x, Y: y, Angle: angle,
		FOV:       66 * math.Pi / 180,
		MoveSpeed: 3.4,
		RotSpeed:  2.6,
		HP:        100,
		MaxHP:     100,
		Ammo:      40,
		Weapon:    WeaponPistol,
	}
	p.Weapons[WeaponFist] = Weapon{ID: WeaponFist, Name: "FIST", Damage: 18, Spread: 0.05, Pellets: 1, Range: 1.1, Cooldown: 0.35, AmmoUse: 0, Owned: true}
	p.Weapons[WeaponPistol] = Weapon{ID: WeaponPistol, Name: "PISTOL", Damage: 22, Spread: 0.02, Pellets: 1, Range: 16, Cooldown: 0.28, AmmoUse: 1, Owned: true}
	p.Weapons[WeaponShotgun] = Weapon{ID: WeaponShotgun, Name: "SHOTGUN", Damage: 14, Spread: 0.18, Pellets: 6, Range: 9, Cooldown: 0.75, AmmoUse: 1, Owned: false}
	return p
}

func (p *Player) setMsg(s string) {
	p.Msg = s
	p.MsgTimer = 2.2
}

func (p *Player) tick(dt float64) {
	if p.FireCD > 0 {
		p.FireCD -= dt
	}
	if p.HurtFlash > 0 {
		p.HurtFlash -= dt
	}
	if p.Muzzle > 0 {
		p.Muzzle -= dt
	}
	if p.MsgTimer > 0 {
		p.MsgTimer -= dt
		if p.MsgTimer <= 0 {
			p.Msg = ""
		}
	}
}

func (p *Player) takeDamage(amount int) {
	if amount <= 0 {
		return
	}
	if p.Armor > 0 {
		soak := amount * 2 / 3
		if soak > p.Armor {
			soak = p.Armor
		}
		p.Armor -= soak
		amount -= soak
	}
	p.HP -= amount
	if p.HP < 0 {
		p.HP = 0
	}
	p.HurtFlash = 0.25
}

func (p *Player) heal(amount int) {
	p.HP += amount
	if p.HP > p.MaxHP {
		p.HP = p.MaxHP
	}
}

func (p *Player) addArmor(amount int) {
	p.Armor += amount
	if p.Armor > 100 {
		p.Armor = 100
	}
}

func (p *Player) tryMove(w *World, dx, dy float64) {
	nx, ny := p.X+dx, p.Y+dy
	if w.wallPassableForMove(nx, p.Y, playerRadius) {
		p.X = nx
	}
	if w.wallPassableForMove(p.X, ny, playerRadius) {
		p.Y = ny
	}
}

func (p *Player) currentWeapon() *Weapon {
	return &p.Weapons[p.Weapon]
}
