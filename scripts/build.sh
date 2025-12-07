#!/bin/bash

# 构建脚本

echo "开始构建项目..."

# 设置构建变量
APP_NAME="shuyou-go"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(date +"%Y-%m-%d %H:%M:%S")
COMMIT_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# 构建
go build -ldflags "\
    -X 'main.Version=${VERSION}' \
    -X 'main.BuildTime=${BUILD_TIME}' \
    -X 'main.CommitSHA=${COMMIT_SHA}' \
    " -o bin/${APP_NAME} cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "构建成功: bin/${APP_NAME}"
    echo "版本: ${VERSION}"
    echo "提交: ${COMMIT_SHA}"
else
    echo "构建失败"
    exit 1
fi

