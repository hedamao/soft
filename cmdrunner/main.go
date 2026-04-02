package main

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Config 保存应用配置
type Config struct {
	command      string
	loop         bool
	interval     int
	opacity      float64
	fontColor    color.Color
	output       string
	showSettings bool
}

type cmdRunner struct {
	app       fyne.App
	window    fyne.Window
	config    *Config
	mu        sync.Mutex
	stopChan  chan struct{}
	isRunning atomic.Bool
	
	// UI组件引用
	outputText    *widget.Entry
	bgRect        *canvas.Rectangle
	settingsPanel *container.Scroll
	commandEntry  *widget.Entry
	statusLabel   *widget.Label
	opacityLabel  *widget.Label
}

func main() {
	runner := &cmdRunner{
		config: &Config{
			command:   "date",
			loop:      false,
			interval:  5,
			opacity:   0.85,
			fontColor: color.White,
			output:    "等待执行命令...",
		},
		stopChan: make(chan struct{}),
	}

	runner.app = app.NewWithID("com.cmdrunner.app")
	runner.window = runner.app.NewWindow("⚡ 命令执行器")

	// 设置窗口属性
	runner.window.Resize(fyne.NewSize(650, 500))
	runner.window.SetPadded(false)
	runner.window.SetCloseIntercept(func() {
		runner.stopLoop()
		runner.window.Close()
	})

	// 构建UI
	content := runner.buildUI()
	runner.window.SetContent(content)

	// macOS 特定设置
	if runtime.GOOS == "darwin" {
		applyMacOSWindowSettings(runner.window)
	}

	runner.window.ShowAndRun()
}

func (cr *cmdRunner) buildUI() *fyne.Container {
	// 背景矩形（支持透明度）
	cr.bgRect = canvas.NewRectangle(color.RGBA{30, 30, 30, uint8(cr.config.opacity * 255)})

	// 标题栏
	titleBar := cr.buildTitleBar()

	// 命令输入区
	cr.commandEntry = widget.NewEntry()
	cr.commandEntry.SetPlaceHolder("输入要执行的命令...")
	cr.commandEntry.SetText(cr.config.command)
	cr.commandEntry.OnSubmitted = func(s string) {
		cr.executeCommand(s)
	}

	// 命令输入行
	commandRow := container.NewBorder(
		nil, nil,
		widget.NewLabel("命令:"),
		container.NewHBox(
			widget.NewButton("▶ 执行", func() {
				cr.executeCommand(cr.commandEntry.Text)
			}),
		),
		cr.commandEntry,
	)

	// 控制栏
	cr.statusLabel = widget.NewLabel("● 就绪")
	loopCheck := widget.NewCheck("循环执行", func(checked bool) {
		cr.config.loop = checked
		if checked {
			cr.startLoop(cr.commandEntry.Text)
			cr.statusLabel.SetText("● 循环中")
		} else {
			cr.stopLoop()
			cr.statusLabel.SetText("● 已停止")
		}
	})

	intervalInput := widget.NewEntry()
	intervalInput.SetPlaceHolder("秒")
	intervalInput.SetText(strconv.Itoa(cr.config.interval))
	intervalInput.OnChanged = func(s string) {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			oldInterval := cr.config.interval
			cr.config.interval = v
			// 如果正在循环，重启定时器
			if cr.config.loop && cr.isRunning.Load() && v != oldInterval {
				cr.stopLoop()
				cr.startLoop(cr.commandEntry.Text)
			}
		}
	}

	controlBar := container.NewBorder(
		nil, nil,
		container.NewHBox(loopCheck, widget.NewLabel("间隔:"), intervalInput, widget.NewLabel("秒")),
		cr.statusLabel,
		layout.NewSpacer(),
	)

	// 输出区
	cr.outputText = widget.NewMultiLineEntry()
	cr.outputText.SetText(cr.config.output)
	cr.outputText.Wrapping = fyne.TextWrapWord
	cr.outputText.Disable()
	cr.outputText.TextStyle.Monospace = true

	outputLabel := widget.NewLabel("输出:")
	outputScroll := container.NewScroll(cr.outputText)

	// 设置面板
	cr.settingsPanel = cr.buildSettingsPanel()
	cr.settingsPanel.Hide()

	// 主内容布局
	mainContent := container.NewBorder(
		container.NewVBox(
			titleBar,
			commandRow,
			controlBar,
			widget.NewSeparator(),
			outputLabel,
		),
		nil,
		nil,
		nil,
		outputScroll,
	)

	// 组合层
	return container.NewStack(
		cr.bgRect,
		mainContent,
		cr.settingsPanel,
	)
}

func (cr *cmdRunner) buildTitleBar() *fyne.Container {
	titleLabel := widget.NewLabel("⚡ 命令执行器")
	titleLabel.TextStyle.Bold = true

	settingsBtn := widget.NewButton("⚙ 设置", func() {
		cr.config.showSettings = !cr.config.showSettings
		if cr.config.showSettings {
			cr.settingsPanel.Show()
		} else {
			cr.settingsPanel.Hide()
		}
	})

	minimizeBtn := widget.NewButton("─", func() {
		cr.window.Hide()
		// 3秒后自动显示，或者通过托盘图标恢复
		go func() {
			time.Sleep(3 * time.Second)
			cr.window.Show()
		}()
	})

	closeBtn := widget.NewButton("✕", func() {
		cr.stopLoop()
		cr.window.Close()
	})
	closeBtn.Importance = widget.DangerImportance

	return container.NewBorder(
		nil, nil,
		titleLabel,
		container.NewHBox(settingsBtn, minimizeBtn, closeBtn),
		layout.NewSpacer(),
	)
}

func (cr *cmdRunner) buildSettingsPanel() *container.Scroll {
	// 透明度滑块
	opacitySlider := widget.NewSlider(0.1, 1.0)
	opacitySlider.SetValue(cr.config.opacity)
	cr.opacityLabel = widget.NewLabel(fmt.Sprintf("%.0f%%", cr.config.opacity*100))
	
	opacitySlider.OnChanged = func(v float64) {
		cr.config.opacity = v
		cr.opacityLabel.SetText(fmt.Sprintf("%.0f%%", v*100))
		cr.updateBackground()
	}

	// 背景颜色预设
	bgColorBtns := []*widget.Button{
		cr.createBgColorBtn("深灰", color.RGBA{30, 30, 30, 255}),
		cr.createBgColorBtn("黑色", color.RGBA{0, 0, 0, 255}),
		cr.createBgColorBtn("深蓝", color.RGBA{20, 20, 60, 255}),
		cr.createBgColorBtn("深绿", color.RGBA{20, 60, 20, 255}),
	}

	// 字体颜色预设
	fontColorBtns := []*widget.Button{
		cr.createFontColorBtn("白色", color.White),
		cr.createFontColorBtn("黑色", color.Black),
		cr.createFontColorBtn("红色", color.RGBA{255, 59, 48, 255}),
		cr.createFontColorBtn("绿色", color.RGBA{52, 199, 89, 255}),
		cr.createFontColorBtn("蓝色", color.RGBA{0, 122, 255, 255}),
		cr.createFontColorBtn("黄色", color.RGBA{255, 204, 0, 255}),
		cr.createFontColorBtn("青色", color.RGBA{90, 200, 250, 255}),
		cr.createFontColorBtn("橙色", color.RGBA{255, 149, 0, 255}),
	}

	content := container.NewVBox(
		widget.NewCard("设置", "", container.NewVBox(
			container.NewVBox(
				container.NewBorder(
					nil, nil,
					widget.NewLabel("背景透明度:"),
					cr.opacityLabel,
					opacitySlider,
				),
				widget.NewLabel("背景颜色:"),
				container.NewGridWithColumns(4, bgColorBtns...),
				widget.NewLabel("字体颜色:"),
				container.NewGridWithColumns(4, fontColorBtns...),
			),
			widget.NewSeparator(),
			widget.NewButton("关闭", func() {
				cr.config.showSettings = false
				cr.settingsPanel.Hide()
			}),
		)),
	)

	return container.NewScroll(content)
}

func (cr *cmdRunner) createBgColorBtn(name string, c color.Color) *widget.Button {
	btn := widget.NewButton(name, func() {
		rgba := color.RGBA{R: c.(color.RGBA).R, G: c.(color.RGBA).G, B: c.(color.RGBA).B, A: uint8(cr.config.opacity * 255)}
		cr.bgRect.FillColor = rgba
		cr.bgRect.Refresh()
	})
	return btn
}

func (cr *cmdRunner) createFontColorBtn(name string, c color.Color) *widget.Button {
	btn := widget.NewButton(name, func() {
		cr.config.fontColor = c
		cr.outputText.Refresh()
	})
	return btn
}

func (cr *cmdRunner) updateBackground() {
	if cr.bgRect != nil {
		c := cr.bgRect.FillColor
		if rgba, ok := c.(color.RGBA); ok {
			cr.bgRect.FillColor = color.RGBA{
				R: rgba.R,
				G: rgba.G,
				B: rgba.B,
				A: uint8(cr.config.opacity * 255),
			}
			cr.bgRect.Refresh()
		}
	}
}

func (cr *cmdRunner) executeCommand(cmd string) {
	if cmd == "" {
		cr.appendOutput("请输入命令\n")
		return
	}

	cr.config.command = cmd
	cr.appendOutput(fmt.Sprintf("$ %s\n", cmd))

	go func() {
		output := runCommand(cmd)
		if output != "" {
			cr.appendOutput(output + "\n")
		}
		cr.appendOutput("---\n")
	}()
}

func (cr *cmdRunner) appendOutput(text string) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	cr.config.output += text
	cr.outputText.SetText(cr.config.output)
}

func (cr *cmdRunner) startLoop(cmd string) {
	if cr.isRunning.Load() {
		return
	}

	cr.isRunning.Store(true)
	cr.stopChan = make(chan struct{})

	go func() {
		ticker := time.NewTicker(time.Duration(cr.config.interval) * time.Second)
		defer ticker.Stop()

		// 立即执行一次
		cr.executeCommand(cmd)

		for {
			select {
			case <-cr.stopChan:
				return
			case <-ticker.C:
				if !cr.isRunning.Load() {
					return
				}
				cr.executeCommand(cmd)
			}
		}
	}()
}

func (cr *cmdRunner) stopLoop() {
	cr.isRunning.Store(false)
	select {
	case <-cr.stopChan:
	default:
		close(cr.stopChan)
	}
}

// runCommand 执行系统命令
func runCommand(cmd string) string {
	var stdout, stderr bytes.Buffer

	shell := strings.TrimSpace(os.Getenv("SHELL"))
	if shell == "" {
		switch runtime.GOOS {
		case "windows":
			shell = "cmd"
		case "darwin":
			shell = "/bin/zsh"
		default:
			shell = "/bin/bash"
		}
	}

	if runtime.GOOS != "windows" {
		if _, err := exec.LookPath(shell); err != nil {
			if runtime.GOOS == "darwin" {
				shell = "/bin/zsh"
			} else {
				shell = "/bin/sh"
			}
		}
	}

	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.Command("cmd", "/C", cmd)
	} else {
		c = exec.Command(shell, "-c", cmd)
	}
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()

	var result strings.Builder
	result.WriteString(stdout.String())
	if stderr.Len() > 0 {
		if result.Len() > 0 {
			result.WriteString("\n")
		}
		result.WriteString(fmt.Sprintf("[错误] %s", strings.TrimSpace(stderr.String())))
	}
	if err != nil && stdout.Len() == 0 && stderr.Len() == 0 {
		result.WriteString(fmt.Sprintf("[执行失败] %v", err))
	}

	return result.String()
}
