//go:build darwin
// +build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#include <Foundation/Foundation.h>
#include <AppKit/AppKit.h>

// 设置窗口为最高层级，在所有窗口之上（包括全屏应用）
void setWindowLevelAlwaysOnTop(void* nsWindowPtr) {
    if (nsWindowPtr == NULL) return;
    NSWindow* window = (NSWindow*)nsWindowPtr;
    
    // NSScreenSaverWindowLevel (1000) 高于全屏应用
    [window setLevel:NSScreenSaverWindowLevel];
    
    // 设置窗口行为：可以加入所有空间，固定位置，辅助全屏
    NSWindowCollectionBehavior behavior =
        [window collectionBehavior] |
        NSWindowCollectionBehaviorCanJoinAllSpaces |
        NSWindowCollectionBehaviorStationary |
        NSWindowCollectionBehaviorFullScreenAuxiliary |
        NSWindowCollectionBehaviorIgnoresCycle;
    
    [window setCollectionBehavior:behavior];
    
    // 确保窗口没有标题栏样式（无边框）
    [window setStyleMask:[window styleMask] | NSWindowStyleMaskBorderless];
    
    // 使窗口透明
    [window setOpaque:NO];
    [window setBackgroundColor:[NSColor clearColor]];
    
    // 确保窗口可见
    [window orderFrontRegardless];
}

*/
import "C"
import (
	"fyne.io/fyne/v2/driver"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
)

// applyMacOSWindowSettings 应用 macOS 特定的窗口设置
func applyMacOSWindowSettings(window fyne.Window) {
	nativeWin, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}

	go func() {
		// 等待窗口完全创建
		time.Sleep(800 * time.Millisecond)

		nativeWin.RunNative(func(context any) {
			macCtx, ok := context.(driver.MacWindowContext)
			if !ok || macCtx.NSWindow == 0 {
				return
			}

			C.setWindowLevelAlwaysOnTop(unsafe.Pointer(macCtx.NSWindow))
		})
	}()
}
