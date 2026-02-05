package main

import (
	"os"
	"sync"
	"time"
)

// Lightweight terminal “audio”: BEL beeps with rate limiting. No external deps.
type SFX struct {
	mu   sync.Mutex
	last time.Time
}

func (s *SFX) beep(minGap time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if now.Sub(s.last) < minGap {
		return
	}
	s.last = now
	_, _ = os.Stdout.Write([]byte{7})
}

func (g *Game) sfxShoot()  { g.SFX.beep(40 * time.Millisecond) }
func (g *Game) sfxHurt()   { g.SFX.beep(120 * time.Millisecond) }
func (g *Game) sfxPickup() { g.SFX.beep(80 * time.Millisecond) }
func (g *Game) sfxDoor()   { g.SFX.beep(100 * time.Millisecond) }
