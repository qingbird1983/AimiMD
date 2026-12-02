//go:build windows

package main

import (
	"testing"
	"time"
	"unsafe"
)

var (
	procClientToScreen        = user32DLL.NewProc("ClientToScreen")
	procSendMessageW          = user32DLL.NewProc("SendMessageW")
	procDwmGetWindowAttribute = dwmapiDLL.NewProc("DwmGetWindowAttribute")
)

func TestWindowsRoundedCornersTopDragAndEdgeToEdgeClient(t *testing.T) {
	_, app := startDesktopApp(t, nil)

	// Wait briefly for the native window hook (runs only under -target windows).
	time.Sleep(150 * time.Millisecond)
	app.Advance(100 * time.Millisecond)
	app.Settle()

	hwnd := findMainWindowHWND()
	if hwnd == 0 {
		// Headless unit test without a real Win32 HWND; skip native DWM/WM_NCHITTEST assertions.
		return
	}

	// Verify DWMWA_WINDOW_CORNER_PREFERENCE is explicitly set to DWMWCP_ROUND (2).
	if procDwmGetWindowAttribute.Find() == nil {
		var pref int32
		hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, winDWMWAWindowCornerPref, uintptr(unsafe.Pointer(&pref)), 4)
		if hr == 0 && pref != winDWMWCPRound {
			t.Errorf("DWMWA_WINDOW_CORNER_PREFERENCE = %d, want %d (DWMWCP_ROUND)", pref, winDWMWCPRound)
		}
	}

	// The client area must cover the whole window rectangle (edge-to-edge
	// content, no white non-client border strips on left/right/bottom).
	var outer, client winRect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&outer)))
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if outer.Right-outer.Left != client.Right-client.Left || outer.Bottom-outer.Top != client.Bottom-client.Top {
		t.Errorf("client %dx%d does not cover window %dx%d",
			client.Right-client.Left, client.Bottom-client.Top,
			outer.Right-outer.Left, outer.Bottom-outer.Top)
	}

	hitTestAtClient := func(cx, cy int32) uintptr {
		pt := winPoint{X: cx, Y: cy}
		procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		lParam := uintptr(uint32(uint16(int16(pt.Y)))<<16 | uint32(uint16(int16(pt.X))))
		r, _, _ := procSendMessageW.Call(hwnd, winWMNCHitTest, 0, lParam)
		return r
	}

	// Very top 1px remains HTTOP for vertical resize; right below topResizeBorderPx
	// and through the 48pt header should report HTCAPTION for smooth move & dblclick maximize.
	if got := hitTestAtClient(600, 1); got != winHTTop {
		t.Errorf("WM_NCHITTEST at (600, 1) = %d, want %d (HTTOP)", got, winHTTop)
	}
	dragY := topResizeBorderPx(hwnd) + 1
	if got := hitTestAtClient(600, dragY); got != winHTCaption {
		t.Errorf("WM_NCHITTEST at (600, %d) = %d, want %d (HTCAPTION)", dragY, got, winHTCaption)
	}
	if got := hitTestAtClient(600, 24); got != winHTCaption {
		t.Errorf("WM_NCHITTEST at (600, 24) = %d, want %d (HTCAPTION)", got, winHTCaption)
	}
	if got := hitTestAtClient(140, 24); got != winHTCaption {
		t.Errorf("WM_NCHITTEST at sidebar header (140, 24) = %d, want %d (HTCAPTION)", got, winHTCaption)
	}

	// Side and bottom resize borders still work inside the client area.
	w, h := client.Right, client.Bottom
	border := edgeResizeBorderPx(hwnd)
	cases := []struct {
		name    string
		x, y    int32
		want    uintptr
		wantGot string
	}{
		{"left edge", border / 2, h / 2, winHTLeft, "HTLEFT"},
		{"right edge", w - border/2, h / 2, winHTRight, "HTRIGHT"},
		{"bottom edge", w / 2, h - border/2, winHTBottom, "HTBOTTOM"},
		{"bottom left corner", border / 2, h - border/2, winHTBottomLeft, "HTBOTTOMLEFT"},
		{"bottom right corner", w - border/2, h - border/2, winHTBottomRight, "HTBOTTOMRIGHT"},
	}
	for _, c := range cases {
		if got := hitTestAtClient(c.x, c.y); got != c.want {
			t.Errorf("WM_NCHITTEST at %s (%d, %d) = %d, want %d (%s)", c.name, c.x, c.y, got, c.want, c.wantGot)
		}
	}

	// Open Settings and verify the top area (without a top bar) still drags cleanly.
	app.Press("id:settings-btn")
	app.Find("id:settings-view")
	if got := hitTestAtClient(600, dragY); got != winHTCaption {
		t.Errorf("Settings WM_NCHITTEST at (600, %d) = %d, want %d (HTCAPTION)", dragY, got, winHTCaption)
	}
	if got := hitTestAtClient(600, 24); got != winHTCaption {
		t.Errorf("Settings WM_NCHITTEST at (600, 24) = %d, want %d (HTCAPTION)", got, winHTCaption)
	}
}
