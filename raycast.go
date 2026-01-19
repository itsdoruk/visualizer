package main

import "math"

type Ray struct {
	Angle    float64
	Dist     float64
	HitSide  int
	WallType int
	MapX     int
	MapY     int
	WallX    float64 // 0..1 texture coordinate across face
	DoorOpen float64 // for door offset shading
}

// castRay: grid DDA with fish-eye-corrected perpendicular distance.
func castRay(w *World, ox, oy, rayAngle float64) Ray {
	dirX := math.Cos(rayAngle)
	dirY := math.Sin(rayAngle)

	mapX, mapY := int(ox), int(oy)
	deltaDistX := 1e30
	deltaDistY := 1e30
	if dirX != 0 {
		deltaDistX = math.Abs(1 / dirX)
	}
	if dirY != 0 {
		deltaDistY = math.Abs(1 / dirY)
	}

	var stepX, stepY int
	var sideDistX, sideDistY float64
	if dirX < 0 {
		stepX = -1
		sideDistX = (ox - float64(mapX)) * deltaDistX
	} else {
		stepX = 1
		sideDistX = (float64(mapX) + 1 - ox) * deltaDistX
	}
	if dirY < 0 {
		stepY = -1
		sideDistY = (oy - float64(mapY)) * deltaDistY
	} else {
		stepY = 1
		sideDistY = (float64(mapY) + 1 - oy) * deltaDistY
	}

	hitSide := 0
	wallType := 0
	doorOpen := 0.0
	const maxSteps = 96
	for i := 0; i < maxSteps; i++ {
		if sideDistX < sideDistY {
			sideDistX += deltaDistX
			mapX += stepX
			hitSide = 0
		} else {
			sideDistY += deltaDistY
			mapY += stepY
			hitSide = 1
		}
		if w.solid(mapX, mapY) {
			wallType = w.cell(mapX, mapY)
			if d := w.doorAt(mapX, mapY); d != nil {
				doorOpen = d.Open
			}
			break
		}
	}

	var perp float64
	if hitSide == 0 {
		perp = (float64(mapX) - ox + (1-float64(stepX))/2) / dirX
	} else {
		perp = (float64(mapY) - oy + (1-float64(stepY))/2) / dirY
	}
	perp = math.Abs(perp)
	if perp < 1e-6 {
		perp = 1e-6
	}

	// Texture X across the hit face.
	var wallX float64
	if hitSide == 0 {
		wallX = oy + perp*dirY
	} else {
		wallX = ox + perp*dirX
	}
	wallX -= math.Floor(wallX)

	return Ray{
		Angle: rayAngle, Dist: perp, HitSide: hitSide,
		WallType: wallType, MapX: mapX, MapY: mapY,
		WallX: wallX, DoorOpen: doorOpen,
	}
}
