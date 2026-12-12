//go:build windows

package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

var (
	gdi               = windows.NewLazySystemDLL("gdi32.dll")
	createSolidBrush  = gdi.NewProc("CreateSolidBrush")
	createPen         = gdi.NewProc("CreatePen")
	selectObject      = gdi.NewProc("SelectObject")
	roundRect         = gdi.NewProc("RoundRect")
	setTextColor      = gdi.NewProc("SetTextColor")
	setBackgroundMode = gdi.NewProc("SetBkMode")
	fillRect          = user32.NewProc("FillRect")
	getClientRect     = user32.NewProc("GetClientRect")
	getWindowText     = user32.NewProc("GetWindowTextW")
	drawText          = user32.NewProc("DrawTextW")
	drawFocusRect     = user32.NewProc("DrawFocusRect")
)

type rect struct{ Left, Top, Right, Bottom int32 }
type drawItem struct {
	Type, ID, Item, Action, State uint32
	Window, DC                    uintptr
	Bounds                        rect
	Data                          uintptr
}

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }
func rounded(dc uintptr, r rect, fill, border uintptr, radius uintptr) {
	brush, _, _ := createSolidBrush.Call(fill)
	pen, _, _ := createPen.Call(0, 1, border)
	oldBrush, _, _ := selectObject.Call(dc, brush)
	oldPen, _, _ := selectObject.Call(dc, pen)
	roundRect.Call(dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), radius, radius)
	selectObject.Call(dc, oldPen)
	selectObject.Call(dc, oldBrush)
	deleteObject.Call(pen)
	deleteObject.Call(brush)
}
func (ui *clientUI) paintBackground(dc uintptr) {
	var bounds rect
	getClientRect.Call(ui.window, uintptr(unsafe.Pointer(&bounds)))
	fillRect.Call(dc, uintptr(unsafe.Pointer(&bounds)), ui.canvasBrush)
	rounded(dc, rect{24, 106, 594, 236}, rgb(255, 255, 255), rgb(227, 232, 229), 24)
}
func (ui *clientUI) colorControl(dc, control uintptr) uintptr {
	setBackgroundMode.Call(dc, 1)
	setTextColor.Call(dc, rgb(90, 105, 97))
	if control == ui.state {
		setTextColor.Call(dc, ui.stateColor)
	}
	if control == ui.state || control == ui.detail {
		return ui.panelBrush
	}
	return ui.canvasBrush
}
func (ui *clientUI) drawButton(pointer uintptr) bool {
	if pointer == 0 {
		return false
	}
	// Windows owns this DRAWITEMSTRUCT for the duration of WM_DRAWITEM.
	// Decode the native ABI word; it never stores a Go-managed pointer.
	item := *(**drawItem)(unsafe.Pointer(&pointer))
	if item.Type != 4 {
		return false
	}
	primary := len(ui.buttons) > 1 && item.Window == ui.buttons[1]
	fill, border, ink := rgb(255, 255, 255), rgb(212, 221, 215), rgb(32, 39, 37)
	if primary {
		fill, border, ink = rgb(18, 122, 101), rgb(18, 122, 101), rgb(255, 255, 255)
	}
	if item.State&4 != 0 {
		fill, border, ink = rgb(235, 239, 236), rgb(227, 232, 229), rgb(133, 145, 138)
	} else if item.State&1 != 0 {
		if primary {
			fill = rgb(14, 101, 84)
		} else {
			fill = rgb(234, 245, 239)
		}
	}
	rounded(item.DC, item.Bounds, fill, border, 18)
	var caption [256]uint16
	getWindowText.Call(item.Window, uintptr(unsafe.Pointer(&caption[0])), uintptr(len(caption)))
	old, _, _ := selectObject.Call(item.DC, ui.fonts[0])
	defer selectObject.Call(item.DC, old)
	setBackgroundMode.Call(item.DC, 1)
	setTextColor.Call(item.DC, ink)
	drawText.Call(item.DC, uintptr(unsafe.Pointer(&caption[0])), ^uintptr(0), uintptr(unsafe.Pointer(&item.Bounds)), 0x25)
	if item.State&0x10 != 0 {
		r := item.Bounds
		r.Left += 4
		r.Top += 4
		r.Right -= 4
		r.Bottom -= 4
		drawFocusRect.Call(item.DC, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
