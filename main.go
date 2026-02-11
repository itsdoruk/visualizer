package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	targetFPS   = 60
	frameBudget = time.Second / targetFPS
)

func main() {
	if !isatty(int(os.Stdin.Fd())) {
		fmt.Fprintln(os.Stderr, "ascii-raycast: needs an interactive terminal")
		os.Exit(1)
	}

	saved, err := enableRawMode()
	if err != nil {
		fmt.Fprintln(os.Stderr, "raw mode:", err)
		os.Exit(1)
	}
	defer func() {
		restoreTerminal(saved)
		_, _ = fmt.Fprint(os.Stdout, ansiShow+ansiReset+"\n")
	}()

	g := NewGame()
	defer func() { g.Running = false }()

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigc
		g.Running = false
	}()

	_, _ = g.FB.Out.WriteString(ansiHide + ansiClear + ansiHome)
	_ = g.FB.Out.Flush()
	g.startInput()

	ticker := time.NewTicker(frameBudget)
	defer ticker.Stop()

	last := time.Now()
	var fpsAccum time.Duration
	var fpsFrames int

	for g.Running {
		<-ticker.C
		now := time.Now()
		dt := now.Sub(last)
		last = now
		if dt > 100*time.Millisecond {
			dt = 100 * time.Millisecond
		}
		g.FrameDt = dt
		g.FrameN++

		fpsAccum += dt
		fpsFrames++
		if fpsAccum >= time.Second {
			g.FPS = float64(fpsFrames) / fpsAccum.Seconds()
			fpsAccum = 0
			fpsFrames = 0
		}

		g.resizeIfNeeded()
		g.pollInput(dt.Seconds())
		if !g.Running {
			break
		}
		g.update(dt.Seconds())

		switch g.Mode {
		case ModeTitle:
			g.drawTitle(g.FB)
		case ModeVictory:
			g.drawVictory(g.FB)
		default:
			if len(g.World.Cells) > 0 {
				g.render()
			} else {
				g.drawTitle(g.FB)
			}
		}
		g.FB.present()
	}
}
