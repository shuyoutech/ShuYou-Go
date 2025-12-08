# 项目初始化指南

## 前置要求

- Go 1.24 或更高版本
- MySQL数据库
- Git

## 初始化步骤

### 1. 安装依赖

```bash
# 下载依赖
go mod download

# 整理依赖
go mod tidy

# 或者使用 Makefile
make deps
```

### 2. 更新依赖到最新版本（可选）

```bash
# 使用 Makefile
make update-deps

# 或使用脚本
./scripts/update_deps.sh
```

### 3. 配置数据库

编辑 `configs/config.yaml` 或 `configs/config.dev.yaml`，配置数据库连接信息：

```yaml
database:
  driver: "mysql"  # 或 "postgres"
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "your_password"
  dbname: "shuyou_db"
  charset: "utf8mb4"
```

### 4. 运行数据库迁移

```bash
# 使用 Makefile
make migrate

# 或直接运行
go run cmd/migrate/main.go
```

### 5. 启动服务

```bash
# 使用 Makefile
make run

# 或直接运行
go run cmd/server/main.go
```

服务默认运行在 `:8080` 端口。

### 6. 验证服务

访问健康检查接口：

```bash
curl http://localhost:8080/health
```

应该返回：

```json
{"status":"ok"}
```

## 常用命令

### 构建项目

```bash
make build
```

构建后的可执行文件在 `bin/server`

### 运行测试

```bash
make test
```

### 格式化代码

```bash
make fmt
```

### 清理构建文件

```bash
make clean
```

## 项目结构

详细的项目结构说明请查看 [docs/PROJECT_STRUCTURE.md](docs/PROJECT_STRUCTURE.md)

## 开发规范

1. 所有代码需要遵循 Go 代码规范
2. 使用 `make fmt` 格式化代码
3. 提交前运行 `make test` 确保测试通过
4. 遵循项目的分层架构设计

## 依赖包说明

项目使用的主要依赖包：

- **gin-gonic/gin**: Web 框架
- **gorm.io/gorm**: ORM 框架
- **spf13/viper**: 配置管理
- **go.uber.org/zap**: 日志库
- **golang-jwt/jwt**: JWT 认证
- **go-playground/validator**: 参数验证

所有依赖包都已更新到最新稳定版本。

## 问题排查

### 依赖下载失败

如果遇到依赖下载失败，可以尝试：

```bash
# 设置 Go 代理（国内用户）
go env -w GOPROXY=https://goproxy.cn,direct

# 然后重新下载
go mod download
```

### 数据库连接失败

1. 检查数据库服务是否启动
2. 检查配置文件中的数据库连接信息
3. 检查数据库用户权限

### 端口被占用

修改 `configs/config.yaml` 中的 `server.addr` 配置，使用其他端口。



sudo tar -C /usr/local -xzf go1.25.5.linux-amd64.tar.gz
cd /usr/local/
vi ~/.bashrc   
export PATH=$PATH:/usr/local/go/bin
source ~/.bashrc
go version