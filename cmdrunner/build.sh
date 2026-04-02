#!/bin/bash
# 命令执行器 构建脚本 (适用于 macOS)
# 使用方法: chmod +x build.sh && ./build.sh

set -e

APP_NAME="CmdRunner"
VERSION="1.0.0"

echo "======================================="
echo "  $APP_NAME v$VERSION 构建脚本"
echo "======================================="

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go 1.21+"
    exit 1
fi

echo "Go 版本: $(go version)"

# 下载依赖
echo ""
echo "正在下载依赖..."
go mod tidy
go mod download

# 构建选项
echo ""
echo "请选择构建选项:"
echo "1. 构建 macOS .app 应用 (推荐)"
echo "2. 构建 macOS 二进制文件"
echo "3. 仅测试编译"

read -p "输入选项 [1/2/3]: " choice

case $choice in
    1)
        echo ""
        echo "正在构建 macOS .app 应用..."
        
        # 检查是否安装 fyne 工具
        if ! command -v fyne &> /dev/null; then
            echo "正在安装 fyne 打包工具..."
            go install fyne.io/fyne/v2/cmd/fyne@latest
        fi
        
        # 打包为 .app
        fyne package -os darwin -name "$APP_NAME" -icon "" -appID "com.cmdrunner.app"
        
        echo ""
        echo "构建完成!"
        echo "应用位置: $(pwd)/${APP_NAME}.app"
        echo ""
        echo "使用方法:"
        echo "  双击 ${APP_NAME}.app 运行"
        echo "  或拖拽到 /Applications 文件夹"
        ;;
    2)
        echo ""
        echo "正在构建 macOS 二进制文件..."
        
        # 静态编译，去除依赖
        CGO_ENABLED=1 go build -ldflags="-s -w" -o "${APP_NAME}" .
        
        echo ""
        echo "构建完成!"
        echo "二进制位置: $(pwd)/${APP_NAME}"
        echo ""
        echo "使用方法:"
        echo "  chmod +x ${APP_NAME}"
        echo "  ./${APP_NAME}"
        ;;
    3)
        echo ""
        echo "正在测试编译..."
        go build -v .
        echo "编译成功!"
        ;;
    *)
        echo "无效选项"
        exit 1
        ;;
esac

echo ""
echo "======================================="
echo "  构建完成!"
echo "======================================="