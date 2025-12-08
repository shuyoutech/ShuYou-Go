.PHONY: run build test clean migrate deps help

# 运行项目
run:
	@go run cmd/server/main.go

# 构建项目 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/shuyou-go cmd/server/main.go
build:
	@go build -o bin/shuyou-go cmd/server/main.go

# 运行测试
test:
	@go test -v ./...

# 清理
clean:
	@rm -rf bin/
	@rm -rf logs/

# 数据库迁移
migrate:
	@go run cmd/migrate/main.go

# 安装依赖
deps:
	@go mod download
	@go mod tidy

# 更新依赖到最新版本
update-deps:
	@go get -u ./...
	@go mod tidy

# 格式化代码
fmt:
	@go fmt ./...

# 代码检查
lint:
	@golangci-lint run

# 帮助信息
help:
	@echo "可用命令:"
	@echo "  make run      - 运行项目"
	@echo "  make build    - 构建项目"
	@echo "  make test     - 运行测试"
	@echo "  make clean     - 清理构建文件"
	@echo "  make deps     - 安装依赖"
	@echo "  make fmt      - 格式化代码"
	@echo "  make migrate  - 运行数据库迁移"

