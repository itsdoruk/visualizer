package main

import (
	"math"
	"sort"
)

func (g *Game) render() {
	fb := g.FB
	fb.clear()
	w, h := fb.W, fb.H
	horizon := h / 2
	p := g.Player

	// Flash overlays baked into clear color via post; walls first.
	for col := 0; col < w; col++ {
		t := float64(col)/float64(w) - 0.5
		rayAngle := p.Angle + t*p.FOV
		ray := castRay(&g.World, p.X, p.Y, rayAngle)
		fb.Depth[col] = ray.Dist

		lineH := int(float64(h) / ray.Dist * (0.9 + 0.1*float64(ray.WallType%3)))
		if ray.WallType == TileDoor || ray.WallType == TileLocked {
			// Sliding door visual: shrink height as it opens.
			lineH = int(float64(lineH) * (1.0 - ray.DoorOpen*0.85))
		}
		if lineH < 1 {
			lineH = 1
		}
		drawStart := horizon - lineH/2
		drawEnd := horizon + lineH/2
		if drawStart < 0 {
			drawStart = 0
		}
		if drawEnd >= h {
			drawEnd = h - 1
		}

		for y := 0; y < drawStart; y++ {
			ch := ceilingGlyph(col, y, g.FrameN)
			fb.put(col, y, ch, 238)
		}

		for y := drawStart; y <= drawEnd; y++ {
			texY := (float64(y-drawStart)+0.5) / float64(lineH)
			if drawStart == 0 && lineH > h {
				// When wall taller than screen, remap texY from full projected strip.
				fullStart := horizon - lineH/2
				texY = (float64(y-fullStart) + 0.5) / float64(lineH)
			}
			ch, colr := wallTex(ray.WallType, ray.HitSide, ray.WallX, texY, ray.Dist)
			fb.put(col, y, ch, colr)
		}

		for y := drawEnd + 1; y < h; y++ {
			fy := float64(y-horizon) / float64(h-horizon+1)
			ch, colr := floorGlyph(fy)
			fb.put(col, y, ch, colr)
		}
	}

	g.renderSprites()
	g.drawWeapon()
	g.drawHUD()
	g.drawMinimap()
	g.drawMessages()

	if g.Player.HurtFlash > 0 {
		g.tintEdges(196, 0.35)
	}
	if g.Player.Muzzle > 0 {
		g.muzzleFlash()
	}
	if g.Mode == ModePause {
		g.drawCenterBanner("PAUSED — press P to resume", 229)
	}
	if g.Mode == ModeDead {
		g.drawCenterBanner("YOU DIED — press R to restart level", 196)
	}
	if g.Mode == ModeWin {
		g.drawCenterBanner("SECTOR CLEAR — press ENTER for next", 82)
	}
}

func (g *Game) renderSprites() {
	fb := g.FB
	p := g.Player
	sprites := collectSprites(g)
	if len(sprites) == 0 {
		return
	}

	dirX, dirY := math.Cos(p.Angle), math.Sin(p.Angle)
	// Camera plane perpendicular to direction, scaled by FOV.
	planeScale := math.Tan(p.FOV / 2)
	planeX, planeY := -dirY*planeScale, dirX*planeScale

	for i := range sprites {
		s := &sprites[i]
		relX := s.X - p.X
		relY := s.Y - p.Y
		// Inverse camera matrix
		invDet := 1.0 / (planeX*dirY - dirX*planeY)
		transformX := invDet * (dirY*relX - dirX*relY)
		transformY := invDet * (-planeY*relX + planeX*relY) // depth
		s.Depth = transformY
		if transformY <= 0.05 {
			s.Alive = false
			continue
		}
		s.ScreenX = int((float64(fb.W) / 2) * (1 + transformX/transformY))
		spriteH := int(math.Abs(float64(fb.H)/transformY) * s.Scale)
		s.DrawStart = fb.H/2 - spriteH/2
		s.DrawEnd = fb.H/2 + spriteH/2
	}

	sort.Slice(sprites, func(i, j int) bool {
		return sprites[i].Depth > sprites[j].Depth
	})

	for i := range sprites {
		s := &sprites[i]
		if !s.Alive || s.Depth <= 0.05 {
			continue
		}
		spriteH := s.DrawEnd - s.DrawStart
		if spriteH < 1 {
			continue
		}
		spriteW := spriteH // square billboard
		startX := s.ScreenX - spriteW/2
		endX := s.ScreenX + spriteW/2
		for stripe := startX; stripe < endX; stripe++ {
			if stripe < 0 || stripe >= fb.W {
				continue
			}
			if s.Depth >= fb.Depth[stripe] {
				continue
			}
			for y := s.DrawStart; y < s.DrawEnd; y++ {
				if y < 0 || y >= fb.H {
					continue
				}
				// Draw solid silhouette with glyph on center columns.
				ch := s.Glyph
				if stripe != s.ScreenX && spriteW > 2 {
					ty := float64(y-s.DrawStart) / float64(spriteH)
					if ty < 0.15 || ty > 0.9 {
						ch = '·'
					} else {
						ch = '▒'
					}
				}
				fb.put(stripe, y, ch, s.Color)
			}
			// Update depth so closer sprites occlude
			fb.Depth[stripe] = s.Depth
		}
	}
}

func (g *Game) drawWeapon() {
	fb := g.FB
	wpn := g.Player.currentWeapon()
	art := weaponArt(wpn.ID, g.Player.Muzzle > 0)
	baseY := fb.H - len(art) - 1
	baseX := fb.W/2 - len([]rune(art[0]))/2
	col := 250
	if g.Player.Muzzle > 0 {
		col = 228
	}
	for row, line := range art {
		for i, r := range []rune(line) {
			if r != ' ' {
				fb.put(baseX+i, baseY+row, r, col)
			}
		}
	}
}

func weaponArt(id WeaponID, firing bool) []string {
	switch id {
	case WeaponShotgun:
		if firing {
			return []string{
				"    * *    ",
				"   =====   ",
				"  |=====|  ",
				"  |  U  |  ",
				" /|_____|\\ ",
			}
		}
		return []string{
			"           ",
			"   =====   ",
			"  |=====|  ",
			"  |  U  |  ",
			" /|_____|\\ ",
		}
	case WeaponFist:
		return []string{
			"           ",
			"    ###    ",
			"   #####   ",
			"   ## ##   ",
			"    # #    ",
		}
	default:
		if firing {
			return []string{
				"     *     ",
				"    ===    ",
				"    | |    ",
				"    | |    ",
				"   /___\\   ",
			}
		}
		return []string{
			"           ",
			"    ===    ",
			"    | |    ",
			"    | |    ",
			"   /___\\   ",
		}
	}
}

func (g *Game) tintEdges(color int, strength float64) {
	fb := g.FB
	band := int(float64(fb.H) * 0.12 * strength * 4)
	if band < 1 {
		band = 1
	}
	for y := 0; y < band && y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			if fb.Glyph[y][x] == ' ' {
				fb.put(x, y, '░', color)
			}
		}
	}
	for y := fb.H - band; y < fb.H; y++ {
		if y < 0 {
			continue
		}
		for x := 0; x < fb.W; x++ {
			if fb.Glyph[y][x] == ' ' {
				fb.put(x, y, '░', color)
			}
		}
	}
}

func (g *Game) muzzleFlash() {
	fb := g.FB
	cx, cy := fb.W/2, fb.H*2/3
	for dy := -2; dy <= 2; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if dx*dx+dy*dy < 8 {
				fb.put(cx+dx, cy+dy, '*', 228)
			}
		}
	}
}

func (g *Game) drawCenterBanner(text string, col int) {
	fb := g.FB
	y := fb.H / 2
	x := fb.W/2 - len([]rune(text))/2
	pad := 2
	width := len([]rune(text)) + pad*2
	for i := 0; i < width; i++ {
		fb.put(x-pad+i, y-1, '─', col)
		fb.put(x-pad+i, y+1, '─', col)
	}
	fb.writeString(x, y, text, col)
}
