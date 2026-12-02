//go:build windows

package main

import (
	"math"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

var (
	user32DLL   = syscall.NewLazyDLL("user32.dll")
	dwmapiDLL   = syscall.NewLazyDLL("dwmapi.dll")
	kernel32DLL = syscall.NewLazyDLL("kernel32.dll")

	procEnumWindows            = user32DLL.NewProc("EnumWindows")
	procGetWindowThreadProcID  = user32DLL.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible        = user32DLL.NewProc("IsWindowVisible")
	procGetWindow              = user32DLL.NewProc("GetWindow")
	procGetWindowLongPtrW      = user32DLL.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW      = user32DLL.NewProc("SetWindowLongPtrW")
	procCallWindowProcW        = user32DLL.NewProc("CallWindowProcW")
	procIsZoomed               = user32DLL.NewProc("IsZoomed")
	procScreenToClient         = user32DLL.NewProc("ScreenToClient")
	procGetWindowRect          = user32DLL.NewProc("GetWindowRect")
	procGetClientRect          = user32DLL.NewProc("GetClientRect")
	procSetWindowPos           = user32DLL.NewProc("SetWindowPos")
	procGetDpiForWindow        = user32DLL.NewProc("GetDpiForWindow")
	procGetSystemMetricsForDpi = user32DLL.NewProc("GetSystemMetricsForDpi")
	procGetCurrentProcessId    = kernel32DLL.NewProc("GetCurrentProcessId")
	procDwmSetWindowAttribute  = dwmapiDLL.NewProc("DwmSetWindowAttribute")
)

const (
	winGWOwner                 = 4
	winGWLPWndProc             = ^uintptr(3)  // -4
	winGWLStyle                = ^uintptr(15) // -16
	winWSChild                 = 0x40000000
	winWSCaption               = 0x00C00000
	winDWMWAWindowCornerPref   = 33
	winDWMWCPRound             = 2
	winWMNCCalcSize            = 0x0083
	winWMNCHitTest             = 0x0084
	winWMNCDestroy             = 0x0082
	winWMStyleChanged          = 0x007D
	winWMDWMCompositionChanged = 0x031E
	winHTClient                = 1
	winHTCaption               = 2
	winHTLeft                  = 10
	winHTRight                 = 11
	winHTTop                   = 12
	winHTBottom                = 15
	winHTBottomLeft            = 16
	winHTBottomRight           = 17
	winSMCyFrame               = 33
	winSMCxPaddedBorder        = 92
	swpNoSize                  = 0x0001
	swpNoMove                  = 0x0002
	swpNoZOrder                = 0x0004
	swpNoActivate              = 0x0010
	swpFrameChanged            = 0x0020
	// topResizeBorderPt keeps a slim 4pt resize edge at the very top of the window
	// so the rest of the 48pt title bar responds immediately to drag & double-click.
	topResizeBorderPt = 4.0
	// edgeResizeBorderPt is the inner client resize strip along the left/right/bottom
	// edges now that the client area extends all the way to the window edges.
	edgeResizeBorderPt = 6.0
	captionHeightPt    = 48.0
)

type winPoint struct {
	X, Y int32
}

type winRect struct {
	Left, Top, Right, Bottom int32
}

// winNCCalcSizeParams is Win32's NCCALCSIZE_PARAMS (only rgrc[0] is used).
type winNCCalcSizeParams struct {
	rgrc  [3]winRect
	lppos uintptr
}

var (
	windowHookMu    sync.Mutex
	hookedHWND      atomic.Uintptr
	origWndProc     atomic.Uintptr
	enumMu          sync.Mutex
	enumTargetPID   uintptr
	enumFoundHWND   uintptr
	wndProcOnce     sync.Once
	wndProcCallback uintptr
	enumWinCallback = syscall.NewCallback(enumMainWindowProc)
)

func getWndProcCallback() uintptr {
	wndProcOnce.Do(func() {
		wndProcCallback = syscall.NewCallback(aimiWindowProc)
	})
	return wndProcCallback
}

// installNativeWindowChrome enforces Windows 11 rounded window corners
// (DWMWCP_ROUND), extends the client area flush to all four window edges (no
// residual non-client border strips), and narrows the top HTTOP resize edge so
// the 48pt title bar responds smoothly to drag and double-click maximize.
func installNativeWindowChrome(cx *core.Scope) {
	if !desktop.IsAvailable(cx) {
		return
	}

	var tryAttach func(attemptsLeft int)
	tryAttach = func(attemptsLeft int) {
		hwnd := findMainWindowHWND()
		if hwnd == 0 {
			if attemptsLeft > 0 {
				cx.AfterFunc(40*time.Millisecond, func() { tryAttach(attemptsLeft - 1) })
			}
			return
		}
		attachWindowChrome(hwnd)
	}

	// Attach right after initial SetTitleBar, and re-apply once the window settles.
	cx.AfterFunc(20*time.Millisecond, func() { tryAttach(25) })
	cx.AfterFunc(300*time.Millisecond, func() {
		if hwnd := findMainWindowHWND(); hwnd != 0 {
			applyWindowRoundedCorners(hwnd)
		}
	})
}

func enumMainWindowProc(hwnd uintptr, _ uintptr) uintptr {
	var winPID uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&winPID)))
	if uintptr(winPID) != enumTargetPID {
		return 1
	}
	if vis, _, _ := procIsWindowVisible.Call(hwnd); vis == 0 {
		return 1
	}
	if owner, _, _ := procGetWindow.Call(hwnd, winGWOwner); owner != 0 {
		return 1
	}
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, winGWLStyle)
	if style&winWSChild != 0 || style&winWSCaption == 0 {
		return 1
	}
	enumFoundHWND = hwnd
	return 0
}

func findMainWindowHWND() uintptr {
	pid, _, _ := procGetCurrentProcessId.Call()
	enumMu.Lock()
	defer enumMu.Unlock()
	enumTargetPID = pid
	enumFoundHWND = 0
	procEnumWindows.Call(enumWinCallback, 0)
	return enumFoundHWND
}

func attachWindowChrome(hwnd uintptr) {
	windowHookMu.Lock()
	needFrameRefresh := false
	if hookedHWND.Load() != hwnd {
		cb := getWndProcCallback()
		prev, _, _ := procSetWindowLongPtrW.Call(hwnd, winGWLPWndProc, cb)
		if prev != 0 && prev != cb {
			origWndProc.Store(prev)
			hookedHWND.Store(hwnd)
			needFrameRefresh = true
		}
	}
	windowHookMu.Unlock()

	applyWindowRoundedCorners(hwnd)
	// Release the mutex before SetWindowPos because SWP_FRAMECHANGED synchronously
	// sends WM_NCCALCSIZE into aimiWindowProc on this thread.
	if needFrameRefresh {
		procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0,
			swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged)
	}
}

func applyWindowRoundedCorners(hwnd uintptr) {
	if hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return
	}
	pref := int32(winDWMWCPRound)
	procDwmSetWindowAttribute.Call(hwnd, winDWMWAWindowCornerPref, uintptr(unsafe.Pointer(&pref)), 4)
}

func aimiWindowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	prev := origWndProc.Load()
	if prev == 0 {
		return 0
	}

	switch msg {
	case winWMNCDestroy:
		windowHookMu.Lock()
		if hookedHWND.Load() == hwnd {
			procSetWindowLongPtrW.Call(hwnd, winGWLPWndProc, prev)
			hookedHWND.Store(0)
			origWndProc.Store(0)
		}
		windowHookMu.Unlock()
		return callOrigWndProc(prev, hwnd, msg, wParam, lParam)

	case winWMStyleChanged, winWMDWMCompositionChanged:
		ret := callOrigWndProc(prev, hwnd, msg, wParam, lParam)
		applyWindowRoundedCorners(hwnd)
		return ret

	case winWMNCCalcSize:
		if wParam == 0 {
			return callOrigWndProc(prev, hwnd, msg, wParam, lParam)
		}
		// Capture the proposed outer window rect before NSGo's handler shrinks
		// the side and bottom borders via DefWindowProcW, then extend the client
		// area flush to all four edges (inset by frameThickness only when zoomed).
		params := (*winNCCalcSizeParams)(msgParamPointer(lParam))
		proposed := params.rgrc[0]
		_ = callOrigWndProc(prev, hwnd, msg, wParam, lParam)
		if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 {
			ft := resizeBorderPx(hwnd)
			proposed.Left += ft
			proposed.Top += ft
			proposed.Right -= ft
			proposed.Bottom -= ft
		}
		params.rgrc[0] = proposed
		return 0

	case winWMNCHitTest:
		ret := callOrigWndProc(prev, hwnd, msg, wParam, lParam)
		zoomed, _, _ := procIsZoomed.Call(hwnd)
		if zoomed != 0 {
			return ret
		}
		pt := winPoint{
			X: int32(int16(lParam & 0xffff)),
			Y: int32(int16((lParam >> 16) & 0xffff)),
		}
		procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		if ret == winHTTop && pt.Y >= topResizeBorderPx(hwnd) {
			// Below the slim top resize edge the whole 48pt bar drags & dblclick-maximizes.
			return winHTCaption
		}
		if ret == winHTClient {
			// The client now covers the whole window, so the side and bottom
			// resize borders are client pixels; restore edge resizing here.
			if code := clientEdgeHit(hwnd, pt); code != 0 {
				return code
			}
		}
		return ret
	}
	return callOrigWndProc(prev, hwnd, msg, wParam, lParam)
}

// clientEdgeHit returns the resize hit-test code for a client point within the
// side/bottom resize strip of a full-bleed client window, or 0. The top 48pt
// caption band stays clear so dragging and the window buttons remain unaffected.
func clientEdgeHit(hwnd uintptr, pt winPoint) uintptr {
	var client winRect
	if r, _, _ := procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client))); r == 0 {
		return 0
	}
	w := client.Right - client.Left
	h := client.Bottom - client.Top
	if w <= 0 || h <= 0 {
		return 0
	}
	border := edgeResizeBorderPx(hwnd)
	if pt.Y >= captionHeightPx(hwnd) {
		switch {
		case pt.X < border && pt.Y >= h-border*2:
			return winHTBottomLeft
		case pt.X < border:
			return winHTLeft
		case pt.X >= w-border && pt.Y >= h-border*2:
			return winHTBottomRight
		case pt.X >= w-border:
			return winHTRight
		}
	}
	if pt.Y >= h-border {
		switch {
		case pt.X < border*2:
			return winHTBottomLeft
		case pt.X >= w-border*2:
			return winHTBottomRight
		default:
			return winHTBottom
		}
	}
	return 0
}

func callOrigWndProc(prev, hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procCallWindowProcW.Call(prev, hwnd, uintptr(msg), wParam, lParam)
	return r
}

// msgParamPointer reinterprets a message lParam as a pointer. It is only used
// for WM_NCCALCSIZE's lParam, which Windows documents as a struct pointer; the
// round-trip through *uintptr keeps go vet's unsafeptr check quiet about the
// uintptr-sourced conversion.
func msgParamPointer(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func topResizeBorderPx(hwnd uintptr) int32 {
	px := dpiScaledPt(hwnd, topResizeBorderPt)
	if px < 4 {
		px = 4
	}
	return px
}

func edgeResizeBorderPx(hwnd uintptr) int32 {
	px := dpiScaledPt(hwnd, edgeResizeBorderPt)
	if px < 6 {
		px = 6
	}
	return px
}

func captionHeightPx(hwnd uintptr) int32 {
	return dpiScaledPt(hwnd, captionHeightPt)
}

// resizeBorderPx mirrors NSGo's frameThickness: SM_CYFRAME + SM_CXPADDEDBORDER
// at the window's DPI (used to inset maximized client rects back onto the monitor).
func resizeBorderPx(hwnd uintptr) int32 {
	dpi := dpiForWindow(hwnd)
	if procGetSystemMetricsForDpi.Find() != nil {
		return 8
	}
	frame, _, _ := procGetSystemMetricsForDpi.Call(winSMCyFrame, dpi)
	padded, _, _ := procGetSystemMetricsForDpi.Call(winSMCxPaddedBorder, dpi)
	b := int32(frame) + int32(padded)
	if b <= 0 {
		b = 8
	}
	return b
}

func dpiForWindow(hwnd uintptr) uintptr {
	if procGetDpiForWindow.Find() != nil {
		return 96
	}
	if v, _, _ := procGetDpiForWindow.Call(hwnd); v > 0 {
		return v
	}
	return 96
}

func dpiScaledPt(hwnd uintptr, pt float64) int32 {
	px := int32(math.Round(pt * float64(dpiForWindow(hwnd)) / 96.0))
	if px < 1 {
		px = 1
	}
	return px
}
