package main

import (
	"math/rand"
	"time"
)

type Mode int

const (
	ModeTitle Mode = iota
	ModePlay
	ModePause
	ModeDead
	ModeWin
	ModeVictory
)

type Game struct {
	Mode     Mode
	Help     bool
	ShowMap  bool
	Running  bool
	Levels   []LevelDef
	LevelIdx int
	World    World
	Enemies  []Enemy
	Player   Player
	Particles []Particle
	FB       *Framebuffer
	RNG      *rand.Rand

	FPS     float64
	FrameDt time.Duration
	FrameN  uint64

	// input sticky holds
	holdW, holdA, holdS, holdD time.Time
	holdLeft, holdRight         time.Time
	keys                        chan byte
	SFX                         SFX
}

func NewGame() *Game {
	tw, th := termSize()
	if tw < 60 {
		tw = defaultW
	}
	if th < 20 {
		th = defaultH
	}
	g := &Game{
		Mode:    ModeTitle,
		Running: true,
		Levels:  allLevels(),
		FB:      newFramebuffer(tw, th),
		RNG:     rand.New(rand.NewSource(time.Now().UnixNano())),
		keys:    make(chan byte, 128),
	}
	return g
}

func (g *Game) loadLevel(idx int) {
	if idx < 0 || idx >= len(g.Levels) {
		g.Mode = ModeVictory
		return
	}
	g.LevelIdx = idx
	def := g.Levels[idx]
	world, enemies := buildWorld(def)
	g.World = world
	g.Enemies = enemies
	g.Particles = g.Particles[:0]
	// Preserve score/ammo/weapons across levels; refresh vitals partially.
	prev := g.Player
	g.Player = newPlayer(world.SpawnX, world.SpawnY, world.SpawnAngle)
	if idx > 0 {
		g.Player.Score = prev.Score
		g.Player.Ammo = prev.Ammo
		g.Player.Keys = 0
		g.Player.Armor = prev.Armor / 2
		g.Player.HP = clampi(prev.HP+20, 50, 100)
		g.Player.Weapons = prev.Weapons
		g.Player.Weapon = prev.Weapon
	}
	g.Player.setMsg(def.Intro)
	g.Mode = ModePlay
	g.ShowMap = false
}

func (g *Game) restartLevel() {
	score, ammo := g.Player.Score, g.Player.Ammo
	weapons := g.Player.Weapons
	wpn := g.Player.Weapon
	g.loadLevel(g.LevelIdx)
	g.Player.Score = score
	g.Player.Ammo = ammo
	g.Player.Weapons = weapons
	g.Player.Weapon = wpn
}

func (g *Game) update(dt float64) {
	switch g.Mode {
	case ModeTitle, ModeVictory, ModePause, ModeDead, ModeWin:
		return
	case ModePlay:
		// continue
	}

	g.Player.tick(dt)
	g.World.updateDoors(dt)
	for i := range g.World.Pickups {
		if g.World.Pickups[i].Alive {
			g.World.Pickups[i].Bob += dt * 3
		}
	}

	dmg := updateEnemies(g.Enemies, &g.World, g.Player.X, g.Player.Y, dt, g.RNG)
	if dmg > 0 {
		g.Player.takeDamage(dmg)
		g.Player.setMsg("Ouch! -" + itoaScore(dmg))
		g.sfxHurt()
	}
	g.collectPickups()
	g.updateParticles(dt)

	if g.Player.HP <= 0 {
		g.Mode = ModeDead
		g.Player.setMsg("You were torn apart")
		return
	}

	// Exit tile
	c := g.World.cell(int(g.Player.X), int(g.Player.Y))
	if c == TileExit {
		alive := 0
		for i := range g.Enemies {
			if g.Enemies[i].Alive {
				alive++
			}
		}
		if alive > 0 && g.LevelIdx < len(g.Levels)-1 {
			// Allow exit even with enemies, but bonus if cleared
			g.Player.Score += 200
		} else {
			g.Player.Score += 500
		}
		g.Mode = ModeWin
		g.Player.setMsg("Sector clear!")
	}
}

func (g *Game) resizeIfNeeded() {
	w, h := termSize()
	if w < 60 {
		w = defaultW
	}
	if h < 20 {
		h = defaultH
	}
	g.FB.resize(w, h)
}
