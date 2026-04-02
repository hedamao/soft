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

// 获取 NSWindow 指针（通过遍历查找）
void* getMainWindow() {
    NSArray* windows = [[NSApplication sharedApplication] windows];
    if (windows.count > 0) {
        return [windows lastObject];
    }
    return NULL;
}
*/
import "C"
import (
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
)

// applyMacOSWindowSettings 应用 macOS 特定的窗口设置
func applyMacOSWindowSettings(window fyne.Window) {
	go func() {
		// 等待窗口完全创建
		time.Sleep(800 * time.Millisecond)
		
		// 获取窗口指针并设置层级
		nsWindow := C.getMainWindow()
		if nsWindow != nil {
			C.setWindowLevelAlwaysOnTop(unsafe.Pointer(nsWindow))
		}
	}()
}