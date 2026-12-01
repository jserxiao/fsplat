package main

// lessonsAuth 04 认证与授权（第二档·核心设计）
// 参考书籍：《Web Security for Developers》
// 参考博客：OWASP Top 10, RFC 7519 (JWT), Auth0 Blog
var lessonsAuth = []Lesson{
	{
		ID:          "auth-session-jwt",
		Title:       "Session vs JWT 认证",
		Category:    "04 认证与授权",
		Difficulty:  "进阶",
		Order:       1,
		Description: "对比 Session-Cookie 与 JWT 两种认证方案的原理和选型",
		Content: "## Session vs JWT 认证\n\n" +
			"### 认证(Authentication) vs 授权(Authorization)\n\n" +
			"| 概念 | 问题 | 简称 |\n|------|------|------|\n" +
			"| 认证(AuthN) | 你是谁？ | Login |\n" +
			"| 授权(AuthZ) | 你能做什么？ | Permission |\n\n" +
			"### Session-Cookie 认证\n\n" +
			"```\n" +
			"1. 用户登录 → 服务端创建 Session，返回 Session ID (Cookie)\n" +
			"2. 后续请求自动携带 Cookie\n" +
			"3. 服务端根据 Session ID 查找用户信息\n" +
			"```\n\n" +
			"**优点**：\n" +
			"- 服务端可随时撤销 Session\n" +
			"- Session ID 是随机串，不含用户信息\n" +
			"- 适合传统 Web 应用\n\n" +
			"**缺点**：\n" +
			"- 分布式环境需要共享 Session（Redis/Sticky Session）\n" +
			"- 跨域 Cookie 处理复杂\n" +
			"- 移动端不友好\n\n" +
			"### JWT（JSON Web Token）\n\n" +
			"```\n" +
			"Header.Payload.Signature\n" +
			"```\n\n" +
			"```\n" +
			"1. 用户登录 → 服务端签发 JWT\n" +
			"2. 客户端存储 JWT（localStorage / Cookie）\n" +
			"3. 请求时在 Authorization Header 携带 JWT\n" +
			"4. 服务端验证签名，提取 Payload\n" +
			"```\n\n" +
			"**优点**：\n" +
			"- 无状态，服务端不需要存储\n" +
			"- 天然支持分布式\n" +
			"- 跨域友好\n\n" +
			"**缺点**：\n" +
			"- 无法主动撤销（除非维护黑名单）\n" +
			"- Payload 不加密（只签名）\n" +
			"- Token 大小比 Session ID 大\n\n" +
			"### 选型建议\n\n" +
			"| 场景 | 推荐方案 |\n|------|----------|\n" +
			"| 传统 Web（同域） | Session-Cookie |\n" +
			"| SPA + API | JWT |\n" +
			"| 移动端 | JWT |\n" +
			"| 微服务 | JWT + API Gateway |\n\n" +
			"### JWT 安全注意\n\n" +
			"- 使用 HS256 或 RS256 签名\n" +
			"- 设置合理过期时间（access token 15min）\n" +
			"- 配合 Refresh Token 使用\n" +
			"- 不要在 Payload 放敏感信息\n\n" +
			"### 参考阅读\n\n" +
			"- RFC 7519: JSON Web Token\n" +
			"- Auth0: JWT Best Practices\n" +
			"- OWASP: Authentication Cheat Sheet",
	},
	{
		ID:          "auth-oauth2-oidc",
		Title:       "OAuth 2.0 与 OIDC",
		Category:    "04 认证与授权",
		Difficulty:  "高级",
		Order:       2,
		Description: "掌握 OAuth 2.0 四种授权流程和 OpenID Connect 协议",
		Content: "## OAuth 2.0 与 OIDC\n\n" +
			"### OAuth 2.0 是什么\n\n" +
			"OAuth 2.0 是一个**授权框架**，让用户在不暴露密码的情况下，授权第三方应用访问其资源。\n\n" +
			"### 四种角色\n\n" +
			"| 角色 | 说明 | 示例 |\n|------|------|------|\n" +
			"| Resource Owner | 资源所有者 | 用户 |\n" +
			"| Client | 客户端应用 | 第三方 App |\n" +
			"| Authorization Server | 授权服务器 | Auth0 |\n" +
			"| Resource Server | 资源服务器 | Google API |\n\n" +
			"### 四种授权流程(Grant Types)\n\n" +
			"#### 1. Authorization Code（最常用）\n\n" +
			"```\n" +
			"用户 → 授权服务器 → 返回 Code → 客户端用 Code 换 Token\n" +
			"```\n\n" +
			"适用于：有后端的 Web 应用\n\n" +
			"#### 2. Client Credentials\n\n" +
			"```\n" +
			"服务端 → 授权服务器 → 直接返回 Token\n" +
			"```\n\n" +
			"适用于：服务间通信（M2M）\n\n" +
			"#### 3. Password Grant（已不推荐）\n\n" +
			"用户密码直接给客户端，OAuth 2.1 中已移除。\n\n" +
			"#### 4. PKCE（移动端/SPA 推荐）\n\n" +
			"Authorization Code + Code Verifier，防止 Code 被截获。\n\n" +
			"### OpenID Connect (OIDC)\n\n" +
			"OIDC 是 OAuth 2.0 的扩展，增加了**认证**能力：\n" +
			"- OAuth 2.0 解决「授权」\n" +
			"- OIDC 解决「认证」\n" +
			"- 返回 ID Token（JWT 格式，含用户信息）\n\n" +
			"### 参考阅读\n\n" +
			"- RFC 6749: OAuth 2.0\n" +
			"- OAuth 2.1 Draft\n" +
			"- Auth0: OAuth 2.0 Framework",
	},
	{
		ID:          "auth-rbac-abac",
		Title:       "RBAC 与 ABAC 授权模型",
		Category:    "04 认证与授权",
		Difficulty:  "高级",
		Order:       3,
		Description: "掌握基于角色和基于属性的访问控制模型",
		Content: "## RBAC 与 ABAC 授权模型\n\n" +
			"### ACL（访问控制列表）\n\n" +
			"最简单的模型：直接列出每个用户对每个资源的权限。\n\n" +
			"```\n" +
			"文档1 → [用户A: 读, 用户B: 读写]\n" +
			"```\n\n" +
			"缺点：用户多时维护困难。\n\n" +
			"### RBAC（基于角色的访问控制）\n\n" +
			"用户 → 角色 → 权限\n\n" +
			"```\n" +
			"用户A → admin 角色 → [读, 写, 删除]\n" +
			"用户B → editor 角色 → [读, 写]\n" +
			"用户C → viewer 角色 → [读]\n" +
			"```\n\n" +
			"#### RBAC 层级\n\n" +
			"| 层级 | 说明 |\n|------|------|\n" +
			"| RBAC0 | 基础：用户-角色-权限 |\n" +
			"| RBAC1 | + 角色继承 |\n" +
			"| RBAC2 | + 角色约束（互斥/数量限制） |\n" +
			"| RBAC3 | RBAC1 + RBAC2 |\n\n" +
			"### ABAC（基于属性的访问控制）\n\n" +
			"根据用户属性、资源属性、环境属性动态判断：\n\n" +
			"```\n" +
			"IF 用户.department == '财务部'\n" +
			"   AND 资源.type == '财务报表'\n" +
			"   AND 环境.time在工作时间\n" +
			"THEN 允许读取\n" +
			"```\n\n" +
			"### 对比\n\n" +
			"| 维度 | RBAC | ABAC |\n|------|------|------|\n" +
			"| 粒度 | 角色级 | 属性级 |\n" +
			"| 灵活性 | 中 | 高 |\n" +
			"| 管理复杂度 | 低 | 高 |\n" +
			"| 适用场景 | 组织结构清晰 | 细粒度、动态策略 |\n\n" +
			"### 参考阅读\n\n" +
			"- NIST RBAC 标准\n" +
			"- OPA (Open Policy Agent) 文档\n" +
			"- Casbin 权限框架",
	},
}
