package main

import (
	"fmt"
	"math"
)

func (g *Game) drawHUD() {
	fb := g.FB
	p := g.Player
	wpn := p.currentWeapon()

	// Top status bar
	line := fmt.Sprintf(" %s  FPS:%4.0f  HP:%3d  ARM:%3d  AMMO:%3d  KEY:%d  SCR:%6d  [%s]  L%d/%d ",
		g.World.Name, g.FPS, p.HP, p.Armor, p.Ammo, p.Keys, p.Score, wpn.Name, g.LevelIdx+1, len(g.Levels))
	fb.writeString(0, 0, truncate(line, fb.W), 229)

	// HP bar bottom-left
	barY := fb.H - 2
	fb.writeString(1, barY, "HP ", 196)
	drawBar(fb, 4, barY, 16, p.HP, p.MaxHP, 196, 52)
	fb.writeString(22, barY, "ARM ", 39)
	drawBar(fb, 26, barY, 12, p.Armor, 100, 39, 17)

	// Crosshair
	cx, cy := fb.W/2, fb.H/2
	fb.put(cx, cy, '+', 255)
	fb.put(cx-2, cy, '─', 245)
	fb.put(cx+2, cy, '─', 245)
	fb.put(cx, cy-1, '│', 245)
	fb.put(cx, cy+1, '│', 245)

	// Compass
	compass := compassString(p.Angle)
	fb.writeString(fb.W/2-len(compass)/2, 1, compass, 81)

	// Controls hint
	hint := " WASD move  J/L turn  SPACE fire  1-3 weapon  E use  M map  P pause  Q quit "
	if fb.W > len(hint) {
		fb.writeString(0, fb.H-1, truncate(hint, fb.W), 240)
	}
}

func drawBar(fb *Framebuffer, x, y, width, val, maxv, fill, empty int) {
	if maxv <= 0 {
		maxv = 1
	}
	filled := int(float64(width) * float64(val) / float64(maxv))
	for i := 0; i < width; i++ {
		if i < filled {
			fb.put(x+i, y, '█', fill)
		} else {
			fb.put(x+i, y, '░', empty)
		}
	}
}

func compassString(angle float64) string {
	// Angle 0 = +X (East), π/2 = +Y (South on row-major maps).
	order := []string{"E", "SE", "S", "SW", "W", "NW", "N", "NE"}
	idx := int(math.Floor((normAngle(angle)+math.Pi/8)/(math.Pi/4))) % 8
	if idx < 0 {
		idx += 8
	}
	cur := order[idx]
	return fmt.Sprintf("[%s %s %s]", order[(idx+7)%8], cur, order[(idx+1)%8])
}

func (g *Game) drawMessages() {
	if g.Player.Msg == "" || g.Player.MsgTimer <= 0 {
		return
	}
	fb := g.FB
	s := " * " + g.Player.Msg + " * "
	fb.writeString(fb.W/2-len([]rune(s))/2, 2, s, 220)
}

func (g *Game) drawMinimap() {
	if !g.ShowMap && g.Mode == ModePlay {
		// corner mini
		g.blitMap(g.FB.W-g.World.Width-2, 2, false)
		return
	}
	if g.ShowMap {
		// centered overlay map
		ox := (g.FB.W - g.World.Width) / 2
		oy := (g.FB.H - g.World.Height) / 2
		g.blitMap(ox, oy, true)
	}
}

func (g *Game) blitMap(ox, oy int, overlay bool) {
	fb := g.FB
	w := &g.World
	if ox < 0 {
		ox = 0
	}
	if oy < 0 {
		oy = 0
	}
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			sx, sy := ox+x, oy+y
			if sx < 0 || sy < 0 || sx >= fb.W || sy >= fb.H {
				continue
			}
			c := w.Cells[y][x]
			var ch rune
			var col int
			switch {
			case c == TileEmpty:
				ch, col = '·', 236
			case c == TileExit:
				ch, col = 'X', 82
			case c == TileDoor:
				ch, col = 'D', 136
			case c == TileLocked:
				ch, col = 'L', 178
			default:
				ch, col = '#', 245
			}
			if overlay && c == TileEmpty {
				fb.put(sx, sy, ch, col)
			} else if !overlay {
				fb.put(sx, sy, ch, col)
			} else {
				fb.put(sx, sy, ch, col)
			}
		}
	}
	// enemies
	for i := range g.Enemies {
		e := &g.Enemies[i]
		if !e.Alive {
			continue
		}
		fb.put(ox+int(e.X), oy+int(e.Y), e.Glyph, e.Color)
	}
	// FOV ticks
	for _, da := range []float64{-g.Player.FOV / 2, 0, g.Player.FOV / 2} {
		ang := g.Player.Angle + da
		for d := 0.4; d < 4; d += 0.4 {
			mx := int(g.Player.X + math.Cos(ang)*d)
			my := int(g.Player.Y + math.Sin(ang)*d)
			if mx < 0 || my < 0 || mx >= w.Width || my >= w.Height {
				break
			}
			if w.solid(mx, my) {
				break
			}
			sx, sy := ox+mx, oy+my
			if fb.Glyph[clampi(sy, 0, fb.H-1)][clampi(sx, 0, fb.W-1)] == '·' || overlay {
				fb.put(sx, sy, '-', 178)
			}
		}
	}
	fb.put(ox+int(g.Player.X), oy+int(g.Player.Y), '@', 196)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func (g *Game) drawTitle(fb *Framebuffer) {
	fb.clear()
	title := []string{
		`  █████╗ ███████╗ ██████╗██╗██╗     ██╗      ██████╗  █████╗ ███████╗████████╗ `,
		` ██╔══██╗██╔════╝██╔════╝██║██║     ██║     ██╔══██╗██╔══██╗██╔════╝╚══██╔══╝ `,
		` ███████║███████╗██║     ██║██║     ██║     ██████╔╝███████║███████╗   ██║    `,
		` ██╔══██║╚════██║██║     ██║██║     ██║     ██╔══██╗██╔══██║╚════██║   ██║    `,
		` ██║  ██║███████║╚██████╗██║███████╗███████╗██║  ██║██║  ██║███████║   ██║    `,
		` ╚═╝  ╚═╝╚══════╝ ╚═════╝╚═╝╚══════╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝   ╚═╝    `,
	}
	sub := "TERMINAL RAYCAST ENGINE  ·  stdlib only  ·  60 FPS DDA"
	menu := []string{
		"  [ ENTER ]  Start mission",
		"  [   H   ]  How to play",
		"  [   Q   ]  Quit",
		"",
		"  Levels: Catacombs → Foundry → Spire",
		"  Fight grunts, scouts, brutes. Open doors. Find the exit.",
	}
	startY := fb.H/2 - 8
	if startY < 1 {
		startY = 1
	}
	for i, line := range title {
		x := fb.W/2 - len([]rune(line))/2
		fb.writeString(x, startY+i, truncate(line, fb.W), 81)
	}
	fb.writeString(fb.W/2-len(sub)/2, startY+7, sub, 245)
	for i, line := range menu {
		fb.writeString(fb.W/2-20, startY+9+i, line, 229)
	}
	if g.Help {
		help := []string{
			" WASD move / strafe     J L or arrows turn     SPACE shoot ",
			" 1 fist  2 pistol  3 shotgun     E open doors / unlock     ",
			" M fullscreen map     P pause     R restart (on death)     ",
			" Pick up + health  = ammo  K keys  R armor  S shotgun       ",
		}
		for i, line := range help {
			fb.writeString(fb.W/2-len(line)/2, startY+16+i, line, 158)
		}
	}
}

func (g *Game) drawVictory(fb *Framebuffer) {
	fb.clear()
	lines := []string{
		"╔══════════════════════════════════════╗",
		"║          COMPLEX PURGED              ║",
		"║                                      ║",
		fmt.Sprintf("║     FINAL SCORE: %-8d            ║", g.Player.Score),
		"║                                      ║",
		"║     ENTER — play again    Q — quit   ║",
		"╚══════════════════════════════════════╝",
	}
	for i, line := range lines {
		fb.writeString(fb.W/2-len([]rune(line))/2, fb.H/2-3+i, line, 82)
	}
}
