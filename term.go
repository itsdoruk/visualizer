package main

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

const (
	defaultW = 120
	defaultH = 40
)

type winsize struct {
	Row, Col       uint16
	Xpixel, Ypixel uint16
}

func termSize() (w, h int) {
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(syscall.Stdout),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 || ws.Col == 0 || ws.Row == 0 {
		return defaultW, defaultH
	}
	return int(ws.Col), int(ws.Row)
}

func enableRawMode() (saved string, err error) {
	get := exec.Command("stty", "-g")
	get.Stdin = os.Stdin
	out, err := get.Output()
	if err != nil {
		return "", err
	}
	saved = strings.TrimSpace(string(out))
	cmd := exec.Command("stty", "raw", "-echo", "min", "1", "time", "0")
	cmd.Stdin = os.Stdin
	return saved, cmd.Run()
}

func restoreTerminal(saved string) {
	if saved == "" {
		cmd := exec.Command("stty", "sane")
		cmd.Stdin = os.Stdin
		_ = cmd.Run()
		return
	}
	cmd := exec.Command("stty", saved)
	cmd.Stdin = os.Stdin
	_ = cmd.Run()
}

func isatty(fd int) bool {
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	return errno == 0
}
