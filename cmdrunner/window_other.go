//go:build !darwin
// +build !darwin

package main

import (
	"fyne.io/fyne/v2"
)

// applyMacOSWindowSettings 在非 macOS 平台上什么都不做
func applyMacOSWindowSettings(window fyne.Window) {
	// 仅 macOS 支持特殊窗口层级设置
}