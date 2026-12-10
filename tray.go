//go:build windows || linux

package main

import (
	_ "embed"
	goruntime "runtime"
	"sync/atomic"
	"time"

	"github.com/energye/systray"
)

//go:embed build/windows/icon.ico
var trayIconICO []byte

// trayState tracks the system tray icon. The tray runs its own message loop on
// a dedicated, locked OS thread so it never competes with the Wails/WebView2
// UI thread.
type trayState struct {
	ready   atomic.Bool
	done    chan struct{}
	tooltip atomic.Value // string
}

const traySupported = true

func (a *App) startTray() {
	a.tray.done = make(chan struct{})
	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()
		systray.Run(a.onTrayReady, func() {
			a.tray.ready.Store(false)
			close(a.tray.done)
		})
	}()
}

func (a *App) onTrayReady() {
	if goruntime.GOOS == "windows" {
		systray.SetIcon(trayIconICO)
	} else {
		systray.SetIcon(icon) // PNG works for StatusNotifierItem on Linux
	}
	systray.SetTitle("SSH Tunnel Manager")
	systray.SetTooltip("SSH Tunnel Manager")

	// Left click / double click restore the window; right click shows the menu.
	systray.SetOnClick(func(systray.IMenu) { a.ShowWindow() })
	systray.SetOnDClick(func(systray.IMenu) { a.ShowWindow() })

	show := systray.AddMenuItem("Show SSH Tunnel Manager", "Restore the window")
	show.Click(a.ShowWindow)
	systray.AddSeparator()
	startAll := systray.AddMenuItem("Start all tunnels", "Start every tunnel")
	startAll.Click(func() { _ = a.StartAllTunnels() })
	stopAll := systray.AddMenuItem("Stop all tunnels", "Stop every running tunnel")
	stopAll.Click(a.StopAllTunnels)
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "Stop all tunnels and exit")
	quit.Click(a.requestQuitFromTray)

	a.tray.ready.Store(true)
}

// setTrayTooltip updates the tray tooltip only when it changes.
func (a *App) setTrayTooltip(text string) {
	if !a.tray.ready.Load() {
		return
	}
	if prev, _ := a.tray.tooltip.Load().(string); prev == text {
		return
	}
	a.tray.tooltip.Store(text)
	systray.SetTooltip(text)
}

func (a *App) stopTray() {
	if a.tray.done == nil {
		return
	}
	systray.Quit()
	// Give the tray a moment to remove its icon so no "ghost" icon remains.
	select {
	case <-a.tray.done:
	case <-time.After(500 * time.Millisecond):
	}
}
