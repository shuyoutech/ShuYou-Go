# 图片处理 API 使用示例

## 接口地址

- **URL**: `POST /api/v1/image/resize`
- **Content-Type**: `multipart/form-data`

## 请求参数

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| image | file | 是 | 图片文件，支持格式: jpg, jpeg, png, gif, bmp |
| width | int | 是 | 目标宽度，范围: 1-10000 |
| height | int | 是 | 目标高度，范围: 1-10000 |
| mode | string | 否 | 缩放模式: fit(默认，保持比例), fill(填充裁剪), stretch(拉伸) |
| quality | int | 否 | 图片质量，范围: 1-100，默认: 90（仅对 JPEG 有效） |

## 使用 curl 命令示例

### 基本用法

```bash
curl -X POST "http://localhost:8080/api/v1/image/resize" \
  -F "image=@/Users/yangchao/Documents/图片集合/girl.png" \
  -F "width=800" \
  -F "height=600"
```

### 完整参数示例

```bash
curl -X POST "http://localhost:8080/api/v1/image/resize" \
  -F "image=@/Users/yangchao/Documents/图片集合/girl.png" \
  -F "width=800" \
  -F "height=600" \
  -F "mode=fit" \
  -F "quality=90"
```

### 使用 fill 模式（填充裁剪）

```bash
curl -X POST "http://localhost:8080/api/v1/image/resize" \
  -F "image=@/path/to/image.jpg" \
  -F "width=800" \
  -F "height=800" \
  -F "mode=fill"
```

### 使用 stretch 模式（拉伸）

```bash
curl -X POST "http://localhost:8080/api/v1/image/resize" \
  -F "image=@/path/to/image.jpg" \
  -F "width=800" \
  -F "height=600" \
  -F "mode=stretch"
```

## 响应格式

### 成功响应

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "base64_json": "iVBORw0KGgoAAAANSUhEUgAA...",
    "size": 123456,
    "format": "png"
  }
}
```

### 错误响应

```json
{
  "code": 400,
  "message": "参数错误: Key: 'ImageResizeRequest.Width' Error:Field validation for 'Width' failed on the 'required' tag"
}
```

## 注意事项

1. **文件格式**: 虽然扩展名可能是 `.png`，但实际文件格式必须匹配。如果文件是 WebP 格式但扩展名是 `.png`，会返回格式不匹配的错误。

2. **文件大小**: 建议文件大小不超过 10MB，具体限制取决于服务器配置。

3. **WebP 格式**: 当前不支持 WebP 格式，如果上传的是 WebP 文件，请先转换为 PNG、JPEG、GIF 或 BMP 格式。

4. **参数绑定**: 所有参数（width, height, mode, quality）都需要通过 form-data 传递，不能使用 JSON 格式。

## 常见错误

### 1. 缺少必需参数

```json
{
  "code": 400,
  "message": "参数错误: Key: 'ImageResizeRequest.Width' Error:Field validation for 'Width' failed on the 'required' tag"
}
```

**解决方法**: 确保在 curl 命令中包含 `-F "width=800"` 和 `-F "height=600"` 参数。

### 2. 文件格式不匹配

```json
{
  "code": 400,
  "message": "文件格式不匹配：扩展名为 .png，但实际文件格式为 webp。请上传正确格式的图片文件"
}
```

**解决方法**: 检查文件的实际格式，确保与扩展名匹配，或将文件转换为正确的格式。

### 3. 图片解码失败

```json
{
  "code": 400,
  "message": "图片解码失败: image: unknown format。文件大小: 30052 字节，扩展名: .png，文件头: 524946465c750000。请确保图片格式正确且文件未损坏"
}
```

**解决方法**: 
- 检查文件是否损坏
- 确认文件格式是否正确
- 如果文件头显示是 WebP 格式，请转换为支持的格式
