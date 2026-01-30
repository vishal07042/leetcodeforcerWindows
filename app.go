package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	showWindow               = user32.NewProc("ShowWindow")
	enumWindows              = user32.NewProc("EnumWindows")
	getIsWindowVisible       = user32.NewProc("IsWindowVisible")
	getWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	getClassName             = user32.NewProc("GetClassNameW")
	getWindowText            = user32.NewProc("GetWindowTextW")
	getWindowTextLength      = user32.NewProc("GetWindowTextLengthW")
)

const SW_MINIMIZE = 6

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// LockSystem forces the window to be fullscreen and always on top
func (a *App) LockSystem() {
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowFullscreen(a.ctx)
}

// UnlockSystem releases the lock
func (a *App) UnlockSystem() {
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	runtime.WindowUnfullscreen(a.ctx)
}

// GoToBackground hides the app to allow solving
func (a *App) GoToBackground() {
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	runtime.WindowMinimise(a.ctx)
}

// BringToFront restores the app when focus is lost or solving is cancelled
func (a *App) BringToFront() {
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowFullscreen(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
}

// LaunchKiosk opens the URL in a detailed "App" mode using system Edge (Windows)
func (a *App) LaunchKiosk(url string) {
	// Try Edge first
	exec.Command("cmd", "/c", "start", "msedge", "--app="+url).Run()
}

// MinimizeOthers minimizes distractors strictly
func (a *App) MinimizeOthers() {
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		// 1. Only visible windows
		ret, _, _ := getIsWindowVisible.Call(hwnd)
		if ret == 0 {
			return 1
		}

		// 2. Get Window Title (Fast native call)
		titleLen, _, _ := getWindowTextLength.Call(hwnd)
		if titleLen == 0 {
			return 1
		}

		buf := make([]uint16, titleLen+1)
		getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), titleLen+1)
		title := strings.ToLower(syscall.UTF16ToString(buf))

		// 3. Get Class Name (To avoid minimizing taskbar/shell/desktop)
		classBuf := make([]uint16, 256)
		getClassName.Call(hwnd, uintptr(unsafe.Pointer(&classBuf[0])), 256)
		className := syscall.UTF16ToString(classBuf)

		// 4. Stricter Filter Logic
		// Allow our app, LeetCode windows, and essential system UI
		isSafe := strings.Contains(title, "leetcode") ||
			strings.Contains(title, "leetcodeforcer") ||
			className == "Shell_TrayWnd" ||
			className == "WorkerW" ||
			className == "Progman" ||
			className == "cursor" // Optionally allow File Explorer if needed, but for now we are strict.

		if !isSafe {
			fmt.Printf("[FORCER] Minimizing window: \"%s\" (Class: %s)\n", title, className)
			showWindow.Call(hwnd, SW_MINIMIZE)
		} else {
			// Optional: Log the safe ones too if you want to see them
			// fmt.Printf("[FORCER] Keeping window safe: \"%s\"\n", title)
		}

		return 1
	})

	enumWindows.Call(cb, 0)
}
