#!/bin/bash

# 项目初始化脚本

echo "开始初始化 ShuYou-Go 项目..."

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go"
    exit 1
fi

# 安装依赖
echo "安装依赖..."
go mod download
go mod tidy

# 创建必要的目录
echo "创建必要的目录..."
mkdir -p logs
mkdir -p bin
mkdir -p migrations

# 设置执行权限
chmod +x scripts/*.sh

echo "项目初始化完成！"
echo "运行 'make run' 启动项目"
echo "运行 'make migrate' 执行数据库迁移"

