# 项目结构说明

## 目录结构

```
ShuYou-Go/
├── cmd/                    # 应用程序入口
│   ├── server/            # 服务器主程序
│   │   └── main.go        # 主程序入口
│   └── migrate/           # 数据库迁移工具
│       └── main.go        # 迁移程序入口
│
├── internal/              # 私有应用代码（不对外暴露）
│   ├── api/               # API 层
│   │   ├── middleware/   # 中间件
│   │   │   ├── cors.go           # CORS 跨域
│   │   │   ├── jwt.go            # JWT 认证
│   │   │   ├── logger.go         # 请求日志
│   │   │   ├── recovery.go       # 错误恢复
│   │   │   ├── request_id.go     # 请求 ID
│   │   │   └── error_handler.go  # 错误处理
│   │   ├── v1/            # API 版本 1
│   │   │   ├── dto/       # 数据传输对象
│   │   │   │   ├── base_dto.go   # 基础 DTO
│   │   │   │   └── user_dto.go   # 用户 DTO
│   │   │   ├── handler/   # HTTP 处理器
│   │   │   │   ├── base_handler.go  # 基础处理器
│   │   │   │   └── user_handler.go   # 用户处理器
│   │   │   └── router.go  # 路由定义
│   │   └── router.go      # 主路由
│   │
│   ├── config/            # 配置管理
│   │   └── config.go      # 配置加载和解析
│   │
│   ├── constant/          # 常量定义
│   │   └── constant.go    # 业务常量
│   │
│   ├── model/             # 数据模型
│   │   ├── base_model.go  # 基础模型
│   │   ├── user.go        # 用户模型
│   │   └── role.go        # 角色模型
│   │
│   ├── repository/        # 数据访问层
│   │   ├── base_repository.go  # 基础仓储
│   │   └── user_repository.go  # 用户仓储
│   │
│   ├── service/           # 业务逻辑层
│   │   ├── base_service.go     # 基础服务
│   │   └── user_service.go     # 用户服务
│   │
│   └── utils/             # 工具函数
│       ├── database.go    # 数据库工具
│       ├── jwt.go         # JWT 工具
│       ├── pagination.go  # 分页工具
│       ├── hash.go        # 哈希工具
│       ├── string.go      # 字符串工具
│       ├── time.go        # 时间工具
│       └── validator.go   # 验证工具
│
├── pkg/                   # 可被外部应用使用的库代码
│   ├── errors/            # 错误处理
│   │   └── errors.go      # 错误定义
│   ├── logger/            # 日志包
│   │   └── logger.go      # 日志初始化
│   ├── response/          # 响应封装
│   │   └── response.go     # 统一响应格式
│   └── validator/         # 验证器
│       └── validator.go   # 参数验证
│
├── configs/               # 配置文件
│   ├── config.yaml        # 主配置文件
│   └── config.dev.yaml    # 开发环境配置
│
├── migrations/            # 数据库迁移文件
│   └── README.md
│
├── scripts/               # 脚本文件
│   ├── build.sh          # 构建脚本
│   ├── init.sh           # 初始化脚本
│   ├── update_deps.sh    # 更新依赖脚本
│   └── check_deps.sh     # 检查依赖脚本
│
├── tests/                 # 测试文件
│   ├── integration/      # 集成测试
│   ├── unit/             # 单元测试
│   └── README.md
│
├── web/                   # 前端静态文件（可选）
│   ├── static/           # 静态资源
│   ├── templates/        # 模板文件
│   └── README.md
│
├── docs/                  # 文档
│   ├── API.md            # API 文档
│   ├── ARCHITECTURE.md   # 架构文档
│   └── PROJECT_STRUCTURE.md  # 项目结构文档
│
├── logs/                  # 日志目录（自动生成）
│
├── .gitignore            # Git 忽略文件
├── go.mod                # Go 模块定义
├── go.sum                # Go 依赖校验
├── Makefile              # 构建脚本
└── README.md             # 项目说明
```

## 层次说明

### 1. cmd/ - 应用程序入口
- `server/main.go`: 主程序入口，负责初始化配置、数据库、路由等
- `migrate/main.go`: 数据库迁移工具入口

### 2. internal/ - 私有应用代码

#### api/ - API 层
- **middleware/**: 中间件集合
  - `cors.go`: 跨域处理
  - `jwt.go`: JWT 认证
  - `logger.go`: 请求日志记录
  - `recovery.go`: 错误恢复
  - `request_id.go`: 请求 ID 生成
  - `error_handler.go`: 统一错误处理

- **v1/**: API 版本 1
  - `dto/`: 数据传输对象，定义请求和响应结构
  - `handler/`: HTTP 处理器，处理具体的业务逻辑
  - `router.go`: 路由注册

#### config/ - 配置管理
- 使用 Viper 加载和管理配置
- 支持多环境配置（开发、生产等）

#### model/ - 数据模型
- 定义数据库表结构
- 使用 GORM 标签定义字段属性

#### repository/ - 数据访问层
- 封装数据库操作
- 提供数据查询、增删改查等方法

#### service/ - 业务逻辑层
- 实现业务逻辑
- 调用 repository 进行数据操作
- 处理业务规则和验证

#### utils/ - 工具函数
- 通用工具函数集合
- 数据库连接、JWT、分页、哈希等工具

### 3. pkg/ - 可复用的库代码
- **errors/**: 错误定义和处理
- **logger/**: 日志初始化和管理
- **response/**: 统一响应格式
- **validator/**: 参数验证

## 设计原则

1. **分层架构**: 严格按照 Controller -> Service -> Repository -> Model 的分层
2. **依赖注入**: 通过构造函数注入依赖
3. **单一职责**: 每个模块只负责自己的职责
4. **接口抽象**: 使用接口定义契约，便于测试和扩展
5. **错误处理**: 统一的错误处理和响应格式

## 技术栈

- **Web 框架**: Gin
- **ORM**: GORM
- **配置管理**: Viper
- **日志**: Zap + Lumberjack
- **JWT**: golang-jwt/jwt
- **参数验证**: go-playground/validator
- **数据库**: MySQL / PostgreSQL

## 开发规范

1. 所有导出函数和类型都需要注释
2. 错误处理要明确，不要忽略错误
3. 使用统一的响应格式
4. 遵循 Go 代码规范（gofmt, golint）
5. 编写单元测试和集成测试
