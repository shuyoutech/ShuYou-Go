# API 文档

## 基础信息

- 基础 URL: `http://localhost:8080`
- API 版本: `v1`
- 认证方式: Bearer Token

## 响应格式

### 成功响应

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

### 错误响应

```json
{
  "code": 400,
  "message": "错误信息"
}
```

## 接口列表

### 用户相关

#### 用户注册

- **URL**: `/api/v1/users/register`
- **方法**: `POST`
- **认证**: 不需要

**请求参数**:
```json
{
  "username": "string",
  "email": "string",
  "password": "string"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com"
  }
}
```

#### 用户登录

- **URL**: `/api/v1/users/login`
- **方法**: `POST`
- **认证**: 不需要

**请求参数**:
```json
{
  "username": "string",
  "password": "string"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "jwt_token_string",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com"
    }
  }
}
```

#### 获取用户信息

- **URL**: `/api/v1/users/profile`
- **方法**: `GET`
- **认证**: 需要

**请求头**:
```
Authorization: Bearer {token}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "test@example.com",
    "nickname": "测试用户"
  }
}
```

#### 更新用户信息

- **URL**: `/api/v1/users/profile`
- **方法**: `PUT`
- **认证**: 需要

**请求头**:
```
Authorization: Bearer {token}
```

**请求参数**:
```json
{
  "nickname": "string",
  "email": "string"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "testuser",
    "email": "newemail@example.com",
    "nickname": "新昵称"
  }
}
```

## 状态码说明

- `200`: 成功
- `400`: 请求参数错误
- `401`: 未授权（需要登录）
- `403`: 禁止访问
- `404`: 资源不存在
- `500`: 服务器内部错误

