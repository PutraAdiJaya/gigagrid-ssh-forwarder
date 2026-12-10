//go:build !windows && !linux

package main

// On macOS the tray library must own the main thread, which Wails already
// uses, so the tray is disabled there and "minimize to tray" minimizes.

import "sync/atomic"

type trayState struct {
	ready atomic.Bool
}

const traySupported = false

func (a *App) startTray()              {}
func (a *App) stopTray()               {}
func (a *App) setTrayTooltip(_ string) {}
