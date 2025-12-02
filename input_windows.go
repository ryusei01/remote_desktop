// +build windows

package main

import (
	"log"
	"syscall"

	"github.com/kbinani/screenshot"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procKeybd_event  = user32.NewProc("keybd_event")
)

const (
	MOUSEEVENTF_MOVE        = 0x0001
	MOUSEEVENTF_LEFTDOWN    = 0x0002
	MOUSEEVENTF_LEFTUP      = 0x0004
	MOUSEEVENTF_RIGHTDOWN   = 0x0008
	MOUSEEVENTF_RIGHTUP     = 0x0010
	MOUSEEVENTF_MIDDLEDOWN  = 0x0020
	MOUSEEVENTF_MIDDLEUP    = 0x0040
	MOUSEEVENTF_WHEEL       = 0x0800
	MOUSEEVENTF_HWHEEL      = 0x01000
	MOUSEEVENTF_ABSOLUTE    = 0x8000
	WHEEL_DELTA             = 120
)

func handleInputEvent(event InputEvent) {
	// 画面サイズ取得
	bounds := screenshot.GetDisplayBounds(0)
	screenWidth := bounds.Dx()
	screenHeight := bounds.Dy()

	// 相対座標を絶対座標に変換
	absX := int(event.X * float64(screenWidth))
	absY := int(event.Y * float64(screenHeight))

	switch event.Type {
	case "click":
		moveMouse(absX, absY)
		switch event.Button {
		case "right":
			clickMouse(MOUSEEVENTF_RIGHTDOWN, MOUSEEVENTF_RIGHTUP)
		case "middle":
			clickMouse(MOUSEEVENTF_MIDDLEDOWN, MOUSEEVENTF_MIDDLEUP)
		default:
			clickMouse(MOUSEEVENTF_LEFTDOWN, MOUSEEVENTF_LEFTUP)
		}
		log.Printf("🖱️  Click at (%d, %d) button=%s", absX, absY, event.Button)

	case "move":
		moveMouse(absX, absY)

	case "drag":
		moveMouse(absX, absY)
		mouseEvent(MOUSEEVENTF_LEFTDOWN, 0, 0, 0)
		// ドラッグ状態は次のmoveイベントまで保持される想定

	case "scroll":
		// スクロール量を調整
		scrollX := int(event.DeltaX * WHEEL_DELTA)
		scrollY := int(event.DeltaY * WHEEL_DELTA)

		if scrollY != 0 {
			mouseEvent(MOUSEEVENTF_WHEEL, 0, 0, uintptr(scrollY))
		}
		if scrollX != 0 {
			mouseEvent(MOUSEEVENTF_HWHEEL, 0, 0, uintptr(scrollX))
		}
		log.Printf("🖱️  Scroll deltaX=%d deltaY=%d", scrollX, scrollY)

	case "key":
		if event.Key != "" {
			// 簡易版：英数字のみ対応
			keyPress(event.Key)
			log.Printf("⌨️  Key pressed: %s", event.Key)
		}

	default:
		log.Printf("⚠️  Unknown event type: %s", event.Type)
	}
}

func moveMouse(x, y int) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func clickMouse(downEvent, upEvent uintptr) {
	mouseEvent(downEvent, 0, 0, 0)
	mouseEvent(upEvent, 0, 0, 0)
}

func mouseEvent(flags, dx, dy, data uintptr) {
	procMouseEvent.Call(flags, dx, dy, data, 0)
}

func keyPress(key string) {
	// 簡易版：主要なキーのみマッピング
	var vk byte

	if len(key) == 1 {
		// 文字キー
		c := key[0]
		if c >= 'a' && c <= 'z' {
			vk = byte(c - 'a' + 0x41) // A-Z
		} else if c >= 'A' && c <= 'Z' {
			vk = byte(c) // A-Z
		} else if c >= '0' && c <= '9' {
			vk = byte(c) // 0-9
		}
	} else {
		// 特殊キー
		switch key {
		case "enter":
			vk = 0x0D
		case "space":
			vk = 0x20
		case "escape":
			vk = 0x1B
		case "backspace":
			vk = 0x08
		case "tab":
			vk = 0x09
		}
	}

	if vk != 0 {
		procKeybd_event.Call(uintptr(vk), 0, 0, 0)                // キー押下
		procKeybd_event.Call(uintptr(vk), 0, 0x0002, 0)           // キー解放
	}
}
