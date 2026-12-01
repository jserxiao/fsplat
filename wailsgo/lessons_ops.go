package main

// lessonsOps 06 部署与环境（第三档·运维工程）
// 参考书籍：《Site Reliability Engineering》(SRE)、《凤凰项目》
// 参考博客：12-Factor App, Google SRE Book
var lessonsOps = []Lesson{
	{
		ID:          "ops-twelve-factor",
		Title:       "十二要素应用方法论",
		Category:    "06 部署与环境",
		Difficulty:  "进阶",
		Order:       1,
		Description: "掌握 12-Factor App 方法论，构建可移植、可扩展的云原生应用",
		Content: "## 十二要素应用方法论\n\n" +
			"参考 Heroku 工程团队的 12-Factor App，这是云原生应用的基石。\n\n" +
			"### 十二要素\n\n" +
			"| # | 要素 | 核心原则 |\n" +
			"|---|------|----------|\n" +
			"| 1 | 代码库(Codebase) | 一份代码库，多次部署 |\n" +
			"| 2 | 依赖(Dependencies) | 显式声明依赖 |\n" +
			"| 3 | 配置(Config) | 配置存在环境变量中 |\n" +
			"| 4 | 后端服务(Backing Services) | 把数据库/缓存等当做可替换资源 |\n" +
			"| 5 | 构建/发布/运行(Build/Release/Run) | 三个阶段严格分离 |\n" +
			"| 6 | 进程(Processes) | 无状态进程 |\n" +
			"| 7 | 端口绑定(Port Binding) | 应用自包含 HTTP 服务 |\n" +
			"| 8 | 并发(Concurrency) | 通过进程扩展并发 |\n" +
			"| 9 | 易处理(Disposability) | 快速启动、优雅退出 |\n" +
			"| 10 | 开发生产等价(Dev/Prod Parity) | 尽可能缩小环境差异 |\n" +
			"| 11 | 日志(Logs) | 输出到 stdout，不管理日志文件 |\n" +
			"| 12 | 管理进程(Admin Processes) | 一次性任务用相同环境运行 |\n\n" +
			"### 配置外部化\n\n" +
			"```\n" +
			"# 不好的做法：配置硬编码在代码中\n" +
			"dbHost := \"10.0.0.1\"\n\n" +
			"# 好的做法：从环境变量读取\n" +
			"dbHost := os.Getenv(\"DB_HOST\")\n" +
			"```\n\n" +
			"### 后端服务可替换\n\n" +
			"```\n" +
			"# 开发环境用本地 PostgreSQL\n" +
			"DATABASE_URL=postgres://localhost/dev\n\n" +
			"# 生产环境用云数据库\n" +
			"DATABASE_URL=postgres://prod-db.internal/prod\n" +
			"```\n\n" +
			"### 参考阅读\n\n" +
			"- 12factor.net\n" +
			"- 《云原生模式》Cornelia Davis\n" +
			"- 《凤凰项目》Gene Kim",
	},
	{
		ID:          "ops-docker-k8s",
		Title:       "Docker 与 Kubernetes 基础",
		Category:    "06 部署与环境",
		Difficulty:  "高级",
		Order:       2,
		Description: "掌握容器化部署核心概念：镜像、容器、Pod、Service、Deployment",
		Content: "## Docker 与 Kubernetes 基础\n\n" +
			"### Docker 核心概念\n\n" +
			"| 概念 | 说明 |\n|------|------|\n" +
			"| 镜像(Image) | 只读模板，含应用和运行环境 |\n" +
			"| 容器(Container) | 镜像的运行实例 |\n" +
			"| Dockerfile | 构建镜像的脚本 |\n" +
			"| Registry | 镜像仓库（Docker Hub, Harbor） |\n\n" +
			"### Dockerfile 示例（多阶段构建）\n\n" +
			"```dockerfile\n" +
			"FROM golang:1.21 AS builder\n" +
			"WORKDIR /app\n" +
			"COPY . .\n" +
			"RUN go build -o myapp\n\n" +
			"FROM alpine:3.18\n" +
			"COPY --from=builder /app/myapp /usr/local/bin/\n" +
			"EXPOSE 8080\n" +
			"CMD [\"myapp\"]\n" +
			"```\n\n" +
			"### Kubernetes 核心概念\n\n" +
			"| 概念 | 说明 | 类比 |\n|------|------|------|\n" +
			"| Pod | 最小调度单元 | 一个或多个容器 |\n" +
			"| Deployment | 管理 Pod 副本 | 应用管理层 |\n" +
			"| Service | 网络入口 | 负载均衡 |\n" +
			"| Ingress | HTTP 路由 | Nginx |\n" +
			"| ConfigMap | 配置管理 | 配置文件 |\n" +
			"| Secret | 敏感配置 | 密码/密钥 |\n" +
			"| Namespace | 逻辑隔离 | 环境/项目 |\n\n" +
			"### Deployment 示例\n\n" +
			"```yaml\n" +
			"apiVersion: apps/v1\n" +
			"kind: Deployment\n" +
			"metadata:\n" +
			"  name: myapp\n" +
			"spec:\n" +
			"  replicas: 3\n" +
			"  selector:\n" +
			"    matchLabels:\n" +
			"      app: myapp\n" +
			"  template:\n" +
			"    metadata:\n" +
			"      labels:\n" +
			"        app: myapp\n" +
			"    spec:\n" +
			"      containers:\n" +
			"      - name: myapp\n" +
			"        image: myapp:v1\n" +
			"        ports:\n" +
			"        - containerPort: 8080\n" +
			"```\n\n" +
			"### 参考阅读\n\n" +
			"- 《Kubernetes in Action》Marko Lukša\n" +
			"- Kubernetes 官方文档 kubernetes.io\n" +
			"- Google SRE Book 第2章",
	},
	{
		ID:          "ops-ci-cd-strategies",
		Title:       "CI/CD 与部署策略",
		Category:    "06 部署与环境",
		Difficulty:  "高级",
		Order:       3,
		Description: "掌握持续集成/持续交付流水线和蓝绿/金丝雀等部署策略",
		Content: "## CI/CD 与部署策略\n\n" +
			"### CI（持续集成）\n\n" +
			"开发者频繁合并代码到主干，每次合并自动构建和测试。\n\n" +
			"```\n" +
			"提交代码 → 触发 CI → 编译 → 单元测试 → 集成测试 → 构建镜像\n" +
			"```\n\n" +
			"### CD（持续交付/部署）\n\n" +
			"- **持续交付(Continuous Delivery)**：自动部署到预发布环境，生产手动触发\n" +
			"- **持续部署(Continuous Deployment)**：通过测试后自动部署到生产\n\n" +
			"### 部署策略\n\n" +
			"#### 蓝绿部署(Blue-Green)\n\n" +
			"```\n" +
			"蓝(旧版) ←─ 流量 ── 切换 ─→ 绿(新版)\n" +
			"```\n\n" +
			"两套环境，瞬间切换。回滚只需切回去。\n\n" +
			"#### 金丝雀部署(Canary)\n\n" +
			"```\n" +
			"新版 → 5%流量 → 观察 → 25% → 50% → 100%\n" +
			"```\n\n" +
			"逐步放量，发现问题时快速回滚。\n\n" +
			"#### 滚动部署(Rolling)\n\n" +
			"逐个替换旧 Pod，零停机但有新旧版本共存期。\n\n" +
			"### CI/CD 工具链\n\n" +
			"| 阶段 | 工具 |\n|------|------|\n" +
			"| 代码托管 | Git, GitHub, GitLab |\n" +
			"| CI | GitHub Actions, GitLab CI, Jenkins |\n" +
			"| 镜像仓库 | Docker Hub, Harbor, ECR |\n" +
			"| CD | Argo CD, Flux, Spinnaker |\n" +
			"| 编排 | Kubernetes, Nomad |\n\n" +
			"### 参考阅读\n\n" +
			"- 《持续交付》Jez Humble\n" +
			"- Google SRE Book 第8章 Release Engineering\n" +
			"- Argo CD 文档",
	},
}
