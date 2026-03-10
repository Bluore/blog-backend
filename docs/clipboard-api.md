# 云剪切板后端接口文档

## Base URL

```
http://localhost:9957/api/clipboard
```

## 通用说明

### 响应格式

所有接口统一返回 JSON 格式：

```json
{
  "success": true,
  "data": {},
  "total": 0
}
```

### HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| 200    | 请求成功 |
| 201    | 资源创建成功 |
| 400    | 请求参数错误 |
| 404    | 资源不存在 |
| 500    | 服务器内部错误 |

### 限制说明

| 类型 | 限制 |
|------|------|
| 文本内容 | 最大 100000 字符 |
| 文件大小 | 最大 50MB |

---

## 接口列表

---

### 1. 获取内容列表

```
GET /api/clipboard/items
```

**Query Parameters:**

| 参数   | 类型   | 必填 | 默认值 | 说明                   |
|--------|--------|------|--------|------------------------|
| seed   | string | 是   | -      | 种子名称               |
| limit  | number | 否   | 50     | 返回数量限制           |
| offset | number | 否   | 0      | 分页偏移               |

**请求示例:**

```bash
curl "http://localhost:9957/api/clipboard/items?seed=public&limit=10&offset=0"
```

**成功响应 (200):**

```json
{
  "success": true,
  "data": [
    {
      "id": "768ec097-c59a-4616-b4c1-b48cb8006b9b",
      "seed": "public",
      "type": "text",
      "content": "Hello World",
      "createdAt": "2026-03-10T23:02:25.610919501+08:00"
    },
    {
      "id": "e1db3ed8-7b26-4b9d-91e3-36538f6ecd21",
      "seed": "public",
      "type": "file",
      "content": "/uploads/8e845842-d008-4cb0-8468-04d4009bf188.txt",
      "filename": "test.txt",
      "createdAt": "2026-03-10T23:02:52.165166415+08:00"
    }
  ],
  "total": 2
}
```

**空列表响应 (200):**

```json
{
  "success": true,
  "data": [],
  "total": 0
}
```

**错误响应 - 缺少 seed 参数 (400):**

```json
{
  "success": false,
  "data": "Key: 'ListQuery.Seed' Error:Field validation for 'Seed' required"
}
```

---

### 2. 创建内容

```
POST /api/clipboard/items
```

支持两种 Content-Type：
- `application/json` - 文本内容
- `multipart/form-data` - 图片/文件

---

#### 2.1 创建文本内容

**Content-Type:** `application/json`

**Request Body:**

| 参数    | 类型   | 必填 | 说明                 |
|---------|--------|------|----------------------|
| seed    | string | 是   | 种子名称             |
| type    | string | 是   | 固定为 "text"        |
| content | string | 是   | 文本内容 (最大10万字符) |

**请求示例:**

```bash
curl -X POST "http://localhost:9957/api/clipboard/items" \
  -H "Content-Type: application/json" \
  -d '{"seed": "public", "type": "text", "content": "Hello World"}'
```

**成功响应 (201):**

```json
{
  "success": true,
  "data": {
    "id": "768ec097-c59a-4616-b4c1-b48cb8006b9b",
    "seed": "public",
    "type": "text",
    "content": "Hello World",
    "createdAt": "2026-03-10T23:02:25.610919501+08:00"
  }
}
```

**错误响应 - 参数验证失败 (400):**

```json
{
  "success": false,
  "data": "Key: 'CreateRequest.Type' Error:Field validation for 'Type' failed on the 'oneof=text image file' tag"
}
```

**错误响应 - 文本超长 (400):**

```json
{
  "success": false,
  "data": "text content exceeds maximum length of 100000 characters"
}
```

**错误响应 - JSON 解析失败 (400):**

```json
{
  "success": false,
  "data": "invalid character '!' in string escape code"
}
```

---

#### 2.2 创建文件/图片

**Content-Type:** `multipart/form-data`

**Form Data:**

| 参数   | 类型   | 必填 | 说明                     |
|--------|--------|------|--------------------------|
| seed   | string | 否   | 种子名称，默认 "public"   |
| type   | string | 否   | "image" 或 "file"，默认 "file" |
| file   | File   | 是   | 文件数据 (最大 50MB)     |

**请求示例:**

```bash
curl -X POST "http://localhost:9957/api/clipboard/items" \
  -F "seed=public" \
  -F "type=file" \
  -F "file=@/path/to/file.txt"
```

**成功响应 (201):**

```json
{
  "success": true,
  "data": {
    "id": "e1db3ed8-7b26-4b9d-91e3-36538f6ecd21",
    "seed": "public",
    "type": "file",
    "content": "/uploads/8e845842-d008-4cb0-8468-04d4009bf188.txt",
    "filename": "file.txt",
    "createdAt": "2026-03-10T23:02:52.165166415+08:00"
  }
}
```

**错误响应 - 未上传文件 (400):**

```json
{
  "success": false,
  "data": "file is required"
}
```

**错误响应 - 文件超长 (400):**

```json
{
  "success": false,
  "data": "file size exceeds maximum of 50MB"
}
```

---

### 3. 删除内容

```
DELETE /api/clipboard/items/:id
```

**Path Parameters:**

| 参数 | 类型   | 说明           |
|------|--------|----------------|
| id   | string | 内容的 UUID    |

**请求示例:**

```bash
curl -X DELETE "http://localhost:9957/api/clipboard/items/768ec097-c59a-4616-b4c1-b48cb8006b9b"
```

**成功响应 (200):**

```json
{
  "success": true
}
```

**错误响应 - 资源不存在 (404):**

```json
{
  "success": false,
  "data": "item not found"
}
```

---

## 字段说明

| 字段      | 类型   | 说明                             |
|-----------|--------|----------------------------------|
| id        | string | 唯一标识符 (UUID v4)             |
| seed      | string | 种子名称，用于内容隔离            |
| type      | string | 内容类型: `text` / `image` / `file` |
| content   | string | 文本内容 或 文件访问 URL          |
| filename  | string | 文件名 (仅 image/file 类型有值)   |
| createdAt | string | 创建时间 (RFC 3339 格式)         |

---

## 文件访问

上传的图片/文件通过静态路径访问：

```
GET /uploads/{filename}
```

**示例:**

```
GET http://localhost:9957/uploads/8e845842-d008-4cb0-8468-04d4009bf188.txt
```

---

## 存储说明

- **数据库**: 使用 MySQL 存储元数据
- **文件存储**: 本地磁盘 `uploads/` 目录
- **种子隔离**: 相同 seed 的用户可以看到相同的内容列表
