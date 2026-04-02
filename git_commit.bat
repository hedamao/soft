@echo off
set GIT="F:\Program Files\Git\cmd\git.exe"

echo === Git Status ===
%GIT% status --short

echo.
echo === Adding cmdrunner/ ===
%GIT% add cmdrunner/

echo.
echo === Committing ===
%GIT% commit -m "feat: 添加 macOS 悬浮命令执行器 (CmdRunner)

- 使用 Go + Fyne 框架实现的跨平台 GUI 应用
- 支持最高层级悬浮窗口（CGO 调用 Cocoa API）
- 屏幕切换时保持窗口固定位置
- 命令输入和输出显示
- 循环执行和间隔时间设置
- 背景透明度和字体颜色调节
- 支持窗口拖动和调整大小
- 打包为独立 .app 应用，无运行时依赖
- 包含构建脚本和说明文档"

echo.
echo === Pushing to remote ===
%GIT% push

echo.
echo === Latest commits ===
%GIT% log --oneline -3

echo.
echo === Done ===
pause