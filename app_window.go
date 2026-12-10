package main

import (
	"context"
	"fmt"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"sshtunnel/internal/config"
)

// CloseRequest is sent to the UI with the "app:close-requested" event.
type CloseRequest struct {
	// Unsaved is true when a dialog holds unsaved input.
	Unsaved bool `json:"unsaved"`
	// Action is the remembered close action: "ask", "tray" or "exit".
	Action string `json:"action"`
	// TrayAvailable reports whether the window can be hidden to the tray.
	TrayAvailable bool `json:"trayAvailable"`
}

func (a *App) settings() config.AppSettings {
	if a.configMgr == nil {
		return config.AppSettings{CloseAction: config.CloseAsk}
	}
	return a.configMgr.GetSettings()
}

// startHidden reports whether the window should start hidden in the tray.
func (a *App) startHidden() bool {
	return traySupported && goruntime.GOOS == "windows" && a.settings().StartMinimized
}

// SetUnsavedChanges is called by the UI whenever a dialog becomes dirty/clean.
func (a *App) SetUnsavedChanges(unsaved bool) {
	a.unsaved.Store(unsaved)
}

// TrayAvailable reports whether a system tray icon is active.
func (a *App) TrayAvailable() bool {
	return a.tray.ready.Load()
}

// HideToTray hides the window to the system tray. When no tray is available
// it minimizes the window instead and returns false.
func (a *App) HideToTray() bool {
	if !a.tray.ready.Load() {
		runtime.WindowMinimise(a.ctx)
		return false
	}
	a.hidden.Store(true)
	runtime.WindowHide(a.ctx)
	return true
}

// ShowWindow restores the window from the tray (or from minimized).
func (a *App) ShowWindow() {
	a.hidden.Store(false)
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	// Bring it to the foreground.
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	runtime.EventsEmit(a.ctx, "app:shown")
}

// ExitApp stops every tunnel and quits the application.
func (a *App) ExitApp() {
	a.quitConfirmed.Store(true)
	if a.tunnelMgr != nil {
		a.tunnelMgr.StopAll()
	}
	runtime.Quit(a.ctx)
}

// SetCloseAction remembers what the window close button should do.
func (a *App) SetCloseAction(action string) error {
	if a.configMgr == nil {
		return fmt.Errorf("config not available")
	}
	s := a.configMgr.GetSettings()
	s.CloseAction = config.NormalizeCloseAction(action)
	return a.configMgr.UpdateSettings(s)
}

func (a *App) emitCloseRequest(req CloseRequest) {
	a.ShowWindow()
	runtime.EventsEmit(a.ctx, "app:close-requested", req)
}

// beforeClose runs when the window close button is pressed. Returning true
// keeps the app running.
func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitConfirmed.Load() {
		return false
	}
	action := a.settings().CloseAction
	unsaved := a.unsaved.Load()
	if !unsaved {
		switch action {
		case config.CloseTray:
			a.HideToTray()
			return true
		case config.CloseExit:
			a.quitConfirmed.Store(true)
			return false // shutdown() stops all tunnels
		}
	}
	a.emitCloseRequest(CloseRequest{Unsaved: unsaved, Action: action, TrayAvailable: a.TrayAvailable()})
	return true
}

// requestQuitFromTray handles "Quit" in the tray menu.
func (a *App) requestQuitFromTray() {
	if !a.unsaved.Load() {
		a.ExitApp()
		return
	}
	a.emitCloseRequest(CloseRequest{Unsaved: true, Action: config.CloseExit, TrayAvailable: a.TrayAvailable()})
}

// windowTick runs once per second: it moves a minimized window to the tray
// when "Minimize to tray" is enabled and keeps the tray tooltip current.
func (a *App) windowTick() {
	if a.tunnelMgr != nil {
		n := a.tunnelMgr.RunningCount()
		if n == 0 {
			a.setTrayTooltip("SSH Tunnel Manager — no active tunnels")
		} else {
			a.setTrayTooltip(fmt.Sprintf("SSH Tunnel Manager — %d active tunnel(s)", n))
		}
	}
	if a.hidden.Load() || !a.tray.ready.Load() || !a.settings().MinimizeToTray {
		return
	}
	if runtime.WindowIsMinimised(a.ctx) {
		a.hidden.Store(true)
		runtime.WindowHide(a.ctx)
	}
}
