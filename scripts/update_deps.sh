#!/bin/bash

# 更新所有依赖到最新版本
echo "正在更新 Go 依赖..."

# 更新所有依赖
go get -u ./...

# 整理依赖
go mod tidy

# 显示更新后的依赖
echo "依赖更新完成！"
go list -m all


