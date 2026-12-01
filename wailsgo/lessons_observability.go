package main

// lessonsObservability 07 可观测（第三档·运维工程）
// 参考书籍：《Observability Engineering》(Charity Majors等)
// 参考博客：Google SRE Book 第6章, OpenTelemetry 文档
var lessonsObservability = []Lesson{
	{
		ID:          "obs-three-pillars",
		Title:       "可观测三支柱：Metrics/Logs/Traces",
		Category:    "07 可观测",
		Difficulty:  "进阶",
		Order:       1,
		Description: "理解 Metrics、Logging、Tracing 三大可观测支柱及其协同",
		Content: "## 可观测三支柱\n\n" +
			"可观测性(Observability) 是从系统外部行为推断内部状态的能力。参考《Observability Engineering》。\n\n" +
			"### 三支柱对比\n\n" +
			"| 维度 | Metrics | Logs | Traces |\n|------|---------|------|--------|\n" +
			"| 用途 | 监控告警 | 事件记录 | 请求追踪 |\n" +
			"| 数据量 | 小(聚合) | 大(每事件) | 中(采样) |\n" +
			"| 查询 | 时序聚合 | 全文检索 | 调用链 |\n" +
			"| 成本 | 低 | 高 | 中 |\n" +
			"| 工具 | Prometheus | ELK, Loki | Jaeger, Tempo |\n\n" +
			"### Metrics（指标）\n\n" +
			"#### 四种指标类型\n\n" +
			"| 类型 | 说明 | 示例 |\n|------|------|------|\n" +
			"| Counter | 只增不减 | 请求总数、错误数 |\n" +
			"| Gauge | 可增可减 | CPU 使用率、队列长度 |\n" +
			"| Histogram | 分桶统计 | 请求延迟分布 |\n" +
			"| Summary | 分位数 | P99 延迟 |\n\n" +
			"### Logging（日志）\n\n" +
			"#### 日志级别\n\n" +
			"| 级别 | 用途 |\n|------|------|\n" +
			"| ERROR | 影响功能的错误 |\n" +
			"| WARN | 潜在问题 |\n" +
			"| INFO | 业务事件 |\n" +
			"| DEBUG | 调试信息 |\n\n" +
			"> 生产环境通常只开 INFO 及以上。\n\n" +
			"### Tracing（链路追踪）\n\n" +
			"```\n" +
			"用户请求 → API Gateway → 订单服务 → 库存服务\n" +
			"                              → 支付服务 → 风控服务\n" +
			"```\n\n" +
			"每个服务在 Span 中记录耗时，串联成 Trace。\n\n" +
			"### 三者协同\n\n" +
			"1. Metrics 发现异常（P99 延迟飙升）\n" +
			"2. Traces 定位到哪个服务慢\n" +
			"3. Logs 查看该服务的具体错误\n\n" +
			"### OpenTelemetry\n\n" +
			"统一 Metrics + Logs + Traces 的数据采集标准。\n\n" +
			"### 参考阅读\n\n" +
			"- 《Observability Engineering》Charity Majors 等\n" +
			"- Google SRE Book 第6章 Monitoring\n" +
			"- OpenTelemetry 官方文档",
	},
	{
		ID:          "obs-alerting-slo",
		Title:       "告警体系与 SLO/SLI",
		Category:    "07 可观测",
		Difficulty:  "高级",
		Order:       2,
		Description: "掌握 SLO/SLI/SLA 概念和告警设计最佳实践",
		Content: "## 告警体系与 SLO/SLI\n\n" +
			"### SLI / SLO / SLA\n\n" +
			"| 概念 | 含义 | 示例 |\n|------|------|------|\n" +
			"| SLI(Service Level Indicator) | 服务水平指标 | 请求成功率 99.9% |\n" +
			"| SLO(Service Level Objective) | 服务水平目标 | 月可用性 ≥ 99.9% |\n" +
			"| SLA(Service Level Agreement) | 服务水平协议 | 合同约定 99.5%，否则赔偿 |\n\n" +
			"> SLO 应比 SLA 更严格，留出安全余量。\n\n" +
			"### Error Budget（错误预算）\n\n" +
			"SLO 99.9% 意味着每月允许 43 分钟不可用。这 43 分钟就是「错误预算」。\n\n" +
			"- 预算未用完 → 可以冒险上线新功能\n" +
			"- 预算快用完 → 冻结新功能，专注稳定性\n\n" +
			"### 告警设计原则\n\n" +
			"#### 黄金信号(Golden Signals)\n\n" +
			"参考 Google SRE Book，四个最核心的监控指标：\n\n" +
			"| 信号 | 说明 |\n|------|------|\n" +
			"| 延迟(Latency) | 请求处理时间 |\n" +
			"| 流量(Traffic) | 请求量/QPS |\n" +
			"| 错误(Errors) | 错误率 |\n" +
			"| 饱和度(Saturation) | 资源使用率 |\n\n" +
			"#### 告警分级\n\n" +
			"| 级别 | 响应 |\n|------|------|\n" +
			"| P0 | 电话叫醒，5分钟响应 |\n" +
			"| P1 | 短信通知，30分钟响应 |\n" +
			"| P2 | 邮件通知，工作时间处理 |\n" +
			"| P3 | 仪表盘看，不告警 |\n\n" +
			"### 参考阅读\n\n" +
			"- Google SRE Book 第3-4章\n" +
			"- 《Observability Engineering》第4章\n" +
			"- Prometheus Alerting Rules",
	},
}
