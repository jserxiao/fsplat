package main

// lessonsAPI 03 API 设计（第二档·核心设计）
// 参考书籍：《RESTful Web APIs》《API Design Patterns》
// 参考博客：Google API Design Guide, Stripe API Design
var lessonsAPI = []Lesson{
	{
		ID:          "api-rest-design",
		Title:       "RESTful API 设计原则",
		Category:    "03 API设计",
		Difficulty:  "进阶",
		Order:       1,
		Description: "掌握 REST 设计风格、资源建模、HTTP 方法语义、状态码使用",
		Content: "## RESTful API 设计原则\n\n" +
			"### REST 核心约束\n\n" +
			"参考 Roy Fielding 的博士论文，REST 的核心约束：\n" +
			"- **客户端-服务端分离**\n" +
			"- **无状态(Stateless)**：每个请求自包含所有信息\n" +
			"- **可缓存(Cacheable)**：响应应标明是否可缓存\n" +
			"- **统一接口(Uniform Interface)**\n" +
			"- **分层系统(Layered System)**\n\n" +
			"### 资源建模\n\n" +
			"REST 的核心是「资源」，URL 标识资源：\n\n" +
			"```\n" +
			"GET    /users          → 用户列表\n" +
			"GET    /users/123      → 单个用户\n" +
			"POST   /users          → 创建用户\n" +
			"PUT    /users/123      → 更新用户(整体替换)\n" +
			"PATCH  /users/123      → 更新用户(部分修改)\n" +
			"DELETE /users/123      → 删除用户\n" +
			"GET    /users/123/orders → 用户的订单列表\n" +
			"```\n\n" +
			"### URL 设计规范\n\n" +
			"- 用名词不用动词：`/users` 而非 `/getUsers`\n" +
			"- 用复数：`/users` 而非 `/user`\n" +
			"- 用小写和连字符：`/order-items`\n" +
			"- 嵌套不超过 2 层：`/users/123/orders`\n" +
			"- 查询参数用于过滤：`/users?role=admin&active=true`\n\n" +
			"### HTTP 方法语义\n\n" +
			"| 方法 | 安全 | 幂等 | 用途 |\n|------|------|------|------|\n" +
			"| GET | 是 | 是 | 查询 |\n" +
			"| POST | 否 | 否 | 创建 |\n" +
			"| PUT | 否 | 是 | 全量更新 |\n" +
			"| PATCH | 否 | 否 | 部分更新 |\n" +
			"| DELETE | 否 | 是 | 删除 |\n\n" +
			"### 状态码使用\n\n" +
			"| 范围 | 含义 | 常用 |\n|------|------|------|\n" +
			"| 2xx | 成功 | 200, 201, 204 |\n" +
			"| 3xx | 重定向 | 301, 304 |\n" +
			"| 4xx | 客户端错误 | 400, 401, 403, 404, 422, 429 |\n" +
			"| 5xx | 服务端错误 | 500, 502, 503 |\n\n" +
			"### 统一错误格式\n\n" +
			"```\n" +
			"GET /users/999\n\n" +
			"HTTP/1.1 404 Not Found\n\n" +
			"{\n" +
			"  \"error\": {\n" +
			"    \"code\": \"USER_NOT_FOUND\",\n" +
			"    \"message\": \"User 999 does not exist\",\n" +
			"    \"details\": {\"user_id\": 999}\n" +
			"  }\n" +
			"}\n" +
			"```\n\n" +
			"### 参考阅读\n\n" +
			"- Google API Design Guide\n" +
			"- 《RESTful Web APIs》Richardson & Ruby\n" +
			"- Stripe API Design Principles",
	},
	{
		ID:          "api-versioning-pagination",
		Title:       "API 版本管理与分页",
		Category:    "03 API设计",
		Difficulty:  "进阶",
		Order:       2,
		Description: "掌握 API 版本策略、分页设计、过滤排序的工程实践",
		Content: "## API 版本管理与分页\n\n" +
			"### API 版本管理\n\n" +
			"#### 版本策略\n\n" +
			"| 策略 | 示例 | 优缺点 |\n|------|------|--------|\n" +
			"| URL 路径 | `/v1/users` | 直观、最常用、URL 会变 |\n" +
			"| 查询参数 | `/users?version=1` | URL 不变但易忽略 |\n" +
			"| Header | `Accept: application/vnd.api.v1+json` | URL 干净但难调试 |\n\n" +
			"> **推荐**：URL 路径版本，这是业界主流做法（GitHub, Stripe, Twitter）。\n\n" +
			"### 分页设计\n\n" +
			"#### 偏移分页(Offset Pagination)\n\n" +
			"```\n" +
			"GET /users?page=3&page_size=20\n" +
			"```\n\n" +
			"**优点**：简单、支持随机跳页\n" +
			"**缺点**：大数据量时深翻页慢（OFFSET 扫描）\n\n" +
			"#### 游标分页(Cursor Pagination)\n\n" +
			"```\n" +
			"GET /users?cursor=eyJpZCI6MTAwfQ&limit=20\n" +
			"```\n\n" +
			"返回下一页游标：\n" +
			"```\n" +
			"GET /users?cursor=eyJpZCI6MTIwfQ&limit=20\n" +
			"```\n\n" +
			"**优点**：性能稳定、数据变动不影响\n" +
			"**缺点**：不能随机跳页\n\n" +
			"### 分页响应格式\n\n" +
			"```\n" +
			"GET /users?cursor=abc&limit=20\n\n" +
			"200 OK\n" +
			"{\n" +
			"  \"data\": [...],\n" +
			"  \"pagination\": {\n" +
			"    \"next_cursor\": \"def\",\n" +
			"    \"has_more\": true\n" +
			"  }\n" +
			"}\n" +
			"```\n\n" +
			"### 参考阅读\n\n" +
			"- Stripe API: Pagination\n" +
			"- 《API Design Patterns》JJ Geewax\n" +
			"- GitHub REST API Documentation",
	},
	{
		ID:          "api-graphql-rpc",
		Title:       "REST vs GraphQL vs gRPC",
		Category:    "03 API设计",
		Difficulty:  "高级",
		Order:       3,
		Description: "对比三种主流 API 通信范式，掌握选型决策框架",
		Content: "## REST vs GraphQL vs gRPC\n\n" +
			"### 三种范式对比\n\n" +
			"| 维度 | REST | GraphQL | gRPC |\n|------|------|---------|------|\n" +
			"| 数据格式 | JSON/XML | JSON | Protobuf |\n" +
			"| 通信方式 | HTTP/1.1 | HTTP/1.1 | HTTP/2 |\n" +
			"| Schema | 可选(OpenAPI) | 必须(Type System) | 必须(Proto) |\n" +
			"| 典型场景 | 前后端 API | 客户端灵活查询 | 微服务间通信 |\n" +
			"| 学习曲线 | 低 | 中 | 中高 |\n\n" +
			"### REST 的优势\n\n" +
			"- 简单直观，生态丰富\n" +
			"- HTTP 缓存天然支持\n" +
			"- 浏览器友好\n" +
			"- 工具链成熟\n\n" +
			"### GraphQL 的优势\n\n" +
			"- 客户端按需获取字段（解决 Over-fetching / Under-fetching）\n" +
			"- 强类型 Schema\n" +
			"- 聚合多个后端数据源\n" +
			"- 实时订阅(Subscription)\n\n" +
			"### gRPC 的优势\n\n" +
			"- Protobuf 二进制编码，体积小速度快\n" +
			"- HTTP/2 多路复用\n" +
			"- 双向流(Streaming)\n" +
			"- 代码自动生成（多语言）\n\n" +
			"### 选型建议\n\n" +
			"```\n" +
			"对外 API（前端/第三方）→ REST 或 GraphQL\n" +
			"微服务间通信 → gRPC\n" +
			"复杂数据聚合 → GraphQL\n" +
			"简单 CRUD → REST\n" +
			"实时推送 → GraphQL Subscription 或 WebSocket\n" +
			"```\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第4章\n" +
			"- Google A Practical Guide to gRPC\n" +
			"- GraphQL 官方文档",
	},
}
