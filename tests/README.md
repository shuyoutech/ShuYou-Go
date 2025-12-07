# 测试

本目录用于存放测试文件。

## 运行测试

```bash
# 运行所有测试
make test

# 运行特定包的测试
go test ./internal/service/...

# 运行测试并查看覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 测试结构

建议按照以下结构组织测试：

```
tests/
├── unit/          # 单元测试
├── integration/   # 集成测试
└── e2e/          # 端到端测试
```

## 测试最佳实践

1. 测试文件命名：`*_test.go`
2. 测试函数命名：`TestXxx`
3. 使用表驱动测试
4. 使用 mock 进行依赖隔离
5. 保持测试独立，不依赖执行顺序

