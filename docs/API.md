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

### 图片处理相关

#### 调整图片尺寸（返回图片）

- **URL**: `/api/v1/image/resize`
- **方法**: `POST`
- **认证**: 不需要
- **Content-Type**: `multipart/form-data`

**请求参数**:
- `image` (file, required): 图片文件，支持格式: jpg, jpeg, png, gif, bmp, webp
- `width` (int, required): 目标宽度，范围: 1-10000
- `height` (int, required): 目标高度，范围: 1-10000
- `mode` (string, optional): 缩放模式
  - `fit` (默认): 保持比例，可能留白
  - `fill`: 填充，可能裁剪
  - `stretch`: 拉伸填充
- `quality` (int, optional): 图片质量，范围: 1-100，默认: 90（仅对 JPEG 有效）

**响应**: 直接返回处理后的图片文件

**使用示例**:
```bash
curl -X POST "http://localhost:8080/api/v1/image/resize" \
  -F "image=@/path/to/image.jpg" \
  -F "width=800" \
  -F "height=600" \
  -F "mode=fit" \
  -F "quality=90" \
  --output resized_image.jpg
```

#### 调整图片尺寸（返回 JSON）

- **URL**: `/api/v1/image/resize/json`
- **方法**: `POST`
- **认证**: 不需要
- **Content-Type**: `multipart/form-data`

**请求参数**: 同 `/api/v1/image/resize`

**响应示例**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "url": "",
    "width": 800,
    "height": 600,
    "size": 123456,
    "format": "jpeg",
    "original": {
      "width": 1920,
      "height": 1080,
      "size": 456789
    }
  }
}
```

**使用示例**:
```bash
curl -X POST "http://localhost:8080/api/v1/image/resize/json" \
  -F "image=@/path/to/image.jpg" \
  -F "width=800" \
  -F "height=600" \
  -F "mode=fit"
```

## 状态码说明

- `200`: 成功
- `400`: 请求参数错误
- `401`: 未授权（需要登录）
- `403`: 禁止访问
- `404`: 资源不存在
- `500`: 服务器内部错误

