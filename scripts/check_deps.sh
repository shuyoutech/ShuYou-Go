#!/bin/bash

# 检查依赖更新
echo "检查可更新的依赖..."

go list -u -m all

echo ""
echo "使用以下命令更新依赖："
echo "  go get -u ./..."
echo "  或运行: ./scripts/update_deps.sh"


