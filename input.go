package main

import (
	"math"
	"os"
	"time"
)

func (g *Game) startInput() {
	go func() {
		buf := make([]byte, 64)
		for g.Running {
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				continue
			}
			for i := 0; i < n; i++ {
				b := buf[i]
				if b == 0x1b && i+2 < n && buf[i+1] == '[' {
					switch buf[i+2] {
					case 'D':
						g.pushKey('j')
					case 'C':
						g.pushKey('l')
					case 'A':
						g.pushKey('w')
					case 'B':
						g.pushKey('s')
					}
					i += 2
					continue
				}
				g.pushKey(b)
			}
		}
	}()
}

func (g *Game) pushKey(b byte) {
	select {
	case g.keys <- b:
	default:
	}
}

func (g *Game) pollInput(dt float64) {
	const stick = 140 * time.Millisecond
	now := time.Now()

	for {
		select {
		case k := <-g.keys:
			g.handleKey(k, now, stick)
		default:
			goto move
		}
	}
move:
	if g.Mode != ModePlay {
		return
	}
	p := &g.Player
	if now.Before(g.holdLeft) {
		p.Angle = normAngle(p.Angle - p.RotSpeed*dt)
	}
	if now.Before(g.holdRight) {
		p.Angle = normAngle(p.Angle + p.RotSpeed*dt)
	}
	sin, cos := math.Sin(p.Angle), math.Cos(p.Angle)
	dx, dy := 0.0, 0.0
	step := p.MoveSpeed * dt
	if now.Before(g.holdW) {
		dx += cos * step
		dy += sin * step
	}
	if now.Before(g.holdS) {
		dx -= cos * step
		dy -= sin * step
	}
	if now.Before(g.holdA) {
		dx += sin * step
		dy -= cos * step
	}
	if now.Before(g.holdD) {
		dx -= sin * step
		dy += cos * step
	}
	p.tryMove(&g.World, dx, dy)
}

func (g *Game) handleKey(k byte, now time.Time, stick time.Duration) {
	switch g.Mode {
	case ModeTitle:
		switch k {
		case '\r', '\n':
			g.loadLevel(0)
		case 'h', 'H':
			g.Help = !g.Help
		case 'q', 'Q', 0x1b, 3:
			g.Running = false
		}
		return
	case ModeVictory:
		switch k {
		case '\r', '\n':
			g.Player = Player{}
			g.loadLevel(0)
		case 'q', 'Q', 0x1b:
			g.Running = false
		}
		return
	case ModeDead:
		switch k {
		case 'r', 'R':
			g.restartLevel()
		case 'q', 'Q', 0x1b:
			g.Mode = ModeTitle
		}
		return
	case ModeWin:
		switch k {
		case '\r', '\n', ' ':
			next := g.LevelIdx + 1
			if next >= len(g.Levels) {
				g.Mode = ModeVictory
			} else {
				g.loadLevel(next)
			}
		case 'q', 'Q':
			g.Running = false
		}
		return
	case ModePause:
		switch k {
		case 'p', 'P', 0x1b:
			g.Mode = ModePlay
		case 'q', 'Q':
			g.Running = false
		}
		return
	}

	// ModePlay
	switch k {
	case 'q', 'Q', 3:
		g.Running = false
	case 0x1b:
		g.Mode = ModePause
	case 'p', 'P':
		g.Mode = ModePause
	case 'm', 'M':
		g.ShowMap = !g.ShowMap
	case 'w', 'W':
		g.holdW = now.Add(stick)
	case 's', 'S':
		g.holdS = now.Add(stick)
	case 'a', 'A':
		g.holdA = now.Add(stick)
	case 'd', 'D':
		g.holdD = now.Add(stick)
	case 'j', 'J':
		g.holdLeft = now.Add(stick)
	case 'l', 'L':
		g.holdRight = now.Add(stick)
	case ' ', 'f', 'F':
		g.fireWeapon(g.RNG)
	case 'e', 'E':
		msg, used := g.World.tryUseDoor(g.Player.X, g.Player.Y, g.Player.Angle, g.Player.Keys > 0)
		if used {
			g.Player.Keys--
		}
		if msg != "" {
			g.Player.setMsg(msg)
			g.sfxDoor()
		}
	case '1':
		if g.Player.Weapons[WeaponFist].Owned {
			g.Player.Weapon = WeaponFist
			g.Player.setMsg("FIST")
		}
	case '2':
		if g.Player.Weapons[WeaponPistol].Owned {
			g.Player.Weapon = WeaponPistol
			g.Player.setMsg("PISTOL")
		}
	case '3':
		if g.Player.Weapons[WeaponShotgun].Owned {
			g.Player.Weapon = WeaponShotgun
			g.Player.setMsg("SHOTGUN")
		} else {
			g.Player.setMsg("Shotgun not found")
		}
	}
}
