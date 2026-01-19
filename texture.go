package main

// Vertical wall "textures" — patterns sampled by (texX, texY) in 0..texSize.
const texSize = 16

var depthPalette = []rune{'█', '▓', '▒', '░', '│', '┆', '·'}

func wallTex(wallType, side int, texX, texY, dist float64) (rune, int) {
	ix := int(texX*texSize) & (texSize - 1)
	iy := int(texY*texSize) & (texSize - 1)

	var pattern int
	switch wallType {
	case TileStone:
		// large blocks
		pattern = ((ix / 4) + (iy / 4)) % 2
	case TilePillar:
		pattern = ix % 4
	case TileTech:
		pattern = (ix ^ iy) & 3
	case TileBlood:
		pattern = (ix*3 + iy*5) % 5
	case TileDoor, TileLocked:
		pattern = 10 + (ix+iy)%3
	default: // brick
		brickRow := iy / 3
		off := 0
		if brickRow%2 == 1 {
			off = 2
		}
		mortar := iy%3 == 0 || (ix+off)%4 == 0
		if mortar {
			pattern = 0
		} else {
			pattern = 1 + (ix+off)/4%2
		}
	}

	// Distance shade index.
	t := dist / 16.0
	if t > 1 {
		t = 1
	}
	idx := int(t * float64(len(depthPalette)-1))
	if side == 0 {
		idx++
	}
	if pattern == 0 {
		idx++
	}
	if wallType == TilePillar && idx > 0 {
		idx--
	}
	if wallType == TileDoor || wallType == TileLocked {
		idx = clampi(idx-1, 0, len(depthPalette)-1)
	}
	idx = clampi(idx, 0, len(depthPalette)-1)
	ch := depthPalette[idx]

	// Fine pattern overrides for near surfaces.
	if dist < 6 {
		switch wallType {
		case TileTech:
			if (ix+iy)%4 == 0 {
				ch = '╬'
			} else if ix%2 == 0 {
				ch = '║'
			}
		case TilePillar:
			if ix == 0 || ix == texSize-1 {
				ch = '▌'
			}
		case TileDoor:
			if ix == texSize/2 {
				ch = '║'
			} else {
				ch = '═'
			}
		case TileLocked:
			if ix == texSize/2 && iy > 4 && iy < 12 {
				ch = '╬'
			} else {
				ch = '═'
			}
		case TileBlood:
			if (ix*7+iy*3)%11 == 0 {
				ch = '░'
			}
		}
	}

	col := wallColor(wallType, side, dist, pattern)
	return ch, col
}

func wallColor(wallType, side int, dist float64, pattern int) int {
	base := 245
	switch wallType {
	case TileStone:
		base = 244
	case TilePillar:
		base = 180
	case TileTech:
		base = 73
	case TileBlood:
		base = 124
	case TileDoor:
		base = 136
	case TileLocked:
		base = 178
	default:
		base = 252
	}
	if side == 0 {
		base -= 6
	}
	if pattern == 0 {
		base -= 4
	}
	// Fog toward dark
	fog := int(dist * 2.5)
	base -= fog
	if base < 232 {
		base = 232
	}
	if base > 255 {
		base = 255
	}
	return base
}

func floorGlyph(fy float64) (rune, int) {
	switch {
	case fy < 0.20:
		return '·', 238
	case fy < 0.40:
		return '.', 240
	case fy < 0.60:
		return ':', 242
	case fy < 0.80:
		return ';', 244
	default:
		return '═', 245
	}
}

func ceilingGlyph(x, y int, frame uint64) rune {
	phase := frame / 18
	h := uint32(x*374761393 + y*668265263 + int(phase)*2654435761)
	h ^= h >> 13
	h *= 1274126177
	if h%101 == 0 {
		return '*'
	}
	if h%53 == 0 {
		return '·'
	}
	if h%29 == 0 {
		return '.'
	}
	return ' '
}
