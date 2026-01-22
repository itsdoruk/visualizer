package main

import (
	"bufio"
	"os"
	"strings"
)

type Framebuffer struct {
	W, H  int
	Glyph [][]rune
	Color [][]int // 256-color index; -1 = default/reset
	Depth []float64
	Out   *bufio.Writer
}

func newFramebuffer(w, h int) *Framebuffer {
	fb := &Framebuffer{W: w, H: h, Out: bufio.NewWriterSize(os.Stdout, 512*1024)}
	fb.alloc()
	return fb
}

func (fb *Framebuffer) alloc() {
	fb.Glyph = make([][]rune, fb.H)
	fb.Color = make([][]int, fb.H)
	fb.Depth = make([]float64, fb.W)
	for y := 0; y < fb.H; y++ {
		fb.Glyph[y] = make([]rune, fb.W)
		fb.Color[y] = make([]int, fb.W)
	}
}

func (fb *Framebuffer) resize(w, h int) {
	if w == fb.W && h == fb.H {
		return
	}
	fb.W, fb.H = w, h
	fb.alloc()
	_, _ = fb.Out.WriteString(ansiClear)
}

func (fb *Framebuffer) clear() {
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			fb.Glyph[y][x] = ' '
			fb.Color[y][x] = -1
		}
	}
	for x := 0; x < fb.W; x++ {
		fb.Depth[x] = 1e9
	}
}

func (fb *Framebuffer) put(x, y int, ch rune, col int) {
	if x < 0 || y < 0 || x >= fb.W || y >= fb.H {
		return
	}
	fb.Glyph[y][x] = ch
	fb.Color[y][x] = col
}

func (fb *Framebuffer) putDepth(x, y int, ch rune, col int, depth float64) {
	if x < 0 || y < 0 || x >= fb.W || y >= fb.H {
		return
	}
	if depth >= fb.Depth[x] {
		return
	}
	fb.Glyph[y][x] = ch
	fb.Color[y][x] = col
}

func (fb *Framebuffer) writeString(x, y int, s string, col int) {
	runes := []rune(s)
	for i, r := range runes {
		fb.put(x+i, y, r, col)
	}
}

func (fb *Framebuffer) present() {
	var b strings.Builder
	b.Grow(fb.W * fb.H * 10)
	b.WriteString(ansiHome)
	prev := -999
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			c := fb.Color[y][x]
			if c != prev {
				b.WriteString(ansiReset)
				if c >= 0 {
					b.WriteString(fg(c))
				}
				prev = c
			}
			b.WriteRune(fb.Glyph[y][x])
		}
		if y < fb.H-1 {
			b.WriteString("\r\n")
		}
	}
	b.WriteString(ansiReset)
	_, _ = fb.Out.WriteString(b.String())
	_ = fb.Out.Flush()
}
