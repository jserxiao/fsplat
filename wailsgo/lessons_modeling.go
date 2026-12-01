package main

// lessonsModeling 01 数据建模（第二档·核心设计）
// 参考书籍：《数据密集型应用系统设计》(DDIA) 第2-3章、《数据库系统概念》第6-8章
// 参考博客：Martin Fowler - Patterns of Distributed Systems
var lessonsModeling = []Lesson{
	{
		ID:          "modeling-relational-vs-nosql",
		Title:       "关系模型 vs NoSQL 选型",
		Category:    "01 数据建模",
		Difficulty:  "进阶",
		Order:       1,
		Description: "理解关系型与 NoSQL 的本质区别，掌握数据存储选型决策框架",
		Content: "## 关系模型 vs NoSQL 选型\n\n" +
			"### 数据模型的本质\n\n" +
			"数据模型决定了我们如何思考和操作数据。选择合适的数据模型是系统设计的基石。\n\n" +
			"参考《数据密集型应用系统设计》(DDIA) 第1-2章，数据模型大致分为几个层次：\n\n" +
			"### 主流数据模型对比\n\n" +
			"| 模型 | 代表 | 数据单元 | 适用场景 |\n|------|------|----------|----------|\n" +
			"| 关系模型 | MySQL, PostgreSQL | 行(Row) | 结构化数据、复杂查询、事务 |\n" +
			"| 文档模型 | MongoDB | 文档(JSON) | 自包含数据、Schema 灵活变化 |\n" +
			"| 键值模型 | Redis | Key-Value | 缓存、会话、高频读写 |\n" +
			"| 宽列模型 | Cassandra, HBase | 列族(Column Family) | 海量写入、时序数据 |\n" +
			"| 图模型 | Neo4j | 节点+边 | 关系网络、社交、推荐 |\n\n" +
			"### 关系模型的优劣势\n\n" +
			"**优势**：\n" +
			"- ACID 事务保证\n" +
			"- 成熟的查询语言(SQL)\n" +
			"- 强一致性约束\n" +
			"- 丰富的生态工具\n\n" +
			"**劣势**：\n" +
			"- Schema 变更成本高（加字段需要 ALTER TABLE）\n" +
			"- 对象关系阻抗(Object-Relational Impedance)\n" +
			"- 海量分布式场景下扩展困难\n\n" +
			"### 文档模型的优劣势\n\n" +
			"**优势**：\n" +
			"- Schema-free，灵活添加字段\n" +
			"- 数据自包含，一次查询获取完整对象\n" +
			"- 天然贴合面向对象编程\n\n" +
			"**劣势**：\n" +
			"- 多对多关系表达困难\n" +
			"- 跨文档事务支持有限\n" +
			"- 聚合统计不如 SQL 强大\n\n" +
			"### 选型决策框架\n\n" +
			"```\n" +
			"1. 数据关系复杂度 → 多对多多用关系型\n" +
			"2. Schema 变化频率 → 频繁变化用文档型\n" +
			"3. 一致性要求 → 强一致用关系型\n" +
			"4. 查询模式 → 复杂查询/聚合用关系型\n" +
			"5. 规模 → 超大规模考虑 NoSQL\n" +
			"```\n\n" +
			"> **Martin Fowler 建议**：默认选择关系型数据库，只有在关系型确实解决不了时才考虑 NoSQL。\n\n" +
			"### 混合持久化(Polyglot Persistence)\n\n" +
			"现代系统常同时使用多种存储：\n" +
			"- PostgreSQL 存核心业务数据\n" +
			"- Redis 做缓存和会话\n" +
			"- Elasticsearch 做全文搜索\n" +
			"- MongoDB 存日志和非结构化数据\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第1-2章\n" +
			"- Martin Fowler: Polyglot Persistence\n" +
			"- MongoDB vs PostgreSQL: When to use which",
	},
	{
		ID:          "modeling-normalization-dim",
		Title:       "范式与维度建模",
		Category:    "01 数据建模",
		Difficulty:  "进阶",
		Order:       2,
		Description: "掌握 OLTP 范式建模与 OLAP 维度建模的原理和适用场景",
		Content: "## 范式与维度建模\n\n" +
			"### OLTP vs OLAP\n\n" +
			"| 维度 | OLTP | OLAP |\n|------|------|------|\n" +
			"| 用途 | 日常交易 | 分析报表 |\n" +
			"| 操作 | 增删改为主 | 查询为主 |\n" +
			"| 数据量 | 当前数据 | 历史海量数据 |\n" +
			"| 建模方式 | 范式建模(3NF) | 维度建模(星型/雪花) |\n\n" +
			"### 范式建模（OLTP）\n\n" +
			"核心目标：消除数据冗余，保证一致性。\n\n" +
			"- **1NF**：列不可再分（原子性）\n" +
			"- **2NF**：非主键列完全依赖主键（消除部分依赖）\n" +
			"- **3NF**：非主键列直接依赖主键（消除传递依赖）\n\n" +
			"> 详见「05 SQL与迁移」分类下的数据库范式课程。\n\n" +
			"### 维度建模（OLAP）\n\n" +
			"核心目标：优化查询性能，方便分析。\n\n" +
			"参考 Ralph Kimball《数据仓库工具箱》：\n\n" +
			"### 事实表(Fact Table)\n\n" +
			"存储业务事件，包含度量值和外键：\n" +
			"```\n" +
			"订单事实表: order_id, date_key, product_key, customer_key, quantity, amount\n" +
			"```\n\n" +
			"### 维度表(Dimension Table)\n\n" +
			"存储描述性属性：\n" +
			"```\n" +
			"时间维度: date_key, year, month, day, quarter, is_weekend\n" +
			"产品维度: product_key, name, category, brand\n" +
			"```\n\n" +
			"### 星型模型 vs 雪花模型\n\n" +
			"| 模型 | 结构 | 特点 |\n|------|------|------|\n" +
			"| 星型 | 事实表居中，维度表直接关联 | 简单、查询快、有冗余 |\n" +
			"| 雪花 | 维度表进一步规范化 | 冗余少、查询复杂 |\n\n" +
			"### 缓慢变化维度(SCD)\n\n" +
			"维度属性会随时间变化，处理策略：\n\n" +
			"| 类型 | 策略 | 适用场景 |\n|------|------|----------|\n" +
			"| SCD1 | 直接覆盖旧值 | 不关心历史 |\n" +
			"| SCD2 | 新增行+有效期 | 需要追溯历史 |\n" +
			"| SCD3 | 增加历史列 | 只关心当前和上一个值 |\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据仓库工具箱》Kimball\n" +
			"- 《数据密集型应用系统设计》第3章\n" +
			"- 阿里大数据之路：OneData 模型规范",
	},
	{
		ID:          "modeling-distributed-data",
		Title:       "分布式数据建模",
		Category:    "01 数据建模",
		Difficulty:  "高级",
		Order:       3,
		Description: "理解分片、副本、一致性哈希等分布式数据建模核心概念",
		Content: "## 分布式数据建模\n\n" +
			"当单机无法承载数据量或流量时，数据需要分布到多台机器。参考 DDIA 第5-6章。\n\n" +
			"### 数据分片(Sharding/Partitioning)\n\n" +
			"将数据拆分到多个节点，每个节点只存一部分数据。\n\n" +
			"#### 分片策略\n\n" +
			"| 策略 | 说明 | 优缺点 |\n|------|------|--------|\n" +
			"| 范围分片 | 按 key 范围划分 | 范围查询高效，可能热点 |\n" +
			"| 哈希分片 | hash(key) % N | 分布均匀，范围查询困难 |\n" +
			"| 一致性哈希 | 环形空间 | 增减节点影响小 |\n" +
			"| 目录分片 | 查表确定位置 | 灵活，但目录服务是瓶颈 |\n\n" +
			"### 数据复制(Replication)\n\n" +
			"#### 复制模式\n\n" +
			"| 模式 | 说明 | 特点 |\n|------|------|------|\n" +
			"| 单主(Single Leader) | 写入主节点，读取副本 | 强一致，主节点瓶颈 |\n" +
			"| 多主(Multi Leader) | 多个节点可写 | 高可用，冲突处理复杂 |\n" +
			"| 无主(Leaderless) | 任意节点可读写(Dynamo) | 高可用，最终一致 |\n\n" +
			"#### 同步 vs 异步复制\n\n" +
			"- **同步**：主节点等待所有副本确认 → 强一致，延迟高\n" +
			"- **异步**：主节点不等待 → 高性能，可能丢数据\n" +
			"- **半同步**：至少一个副本确认 → 折中\n\n" +
			"### CAP 定理\n\n" +
			"分布式系统最多同时满足三个中的两个：\n\n" +
			"```\n" +
			"C (Consistency)   一致性：所有节点看到相同数据\n" +
			"A (Availability)   可用性：每个请求都能收到响应\n" +
			"P (Partition)      分区容忍：网络分区时继续运作\n" +
			"```\n\n" +
			"网络分区不可避免，所以实际选择是：\n" +
			"- **CP**：分区时牺牲可用性（Zookeeper, HBase）\n" +
			"- **AP**：分区时牺牲一致性（Cassandra, DynamoDB）\n\n" +
			"### 一致性模型\n\n" +
			"| 模型 | 说明 |\n|------|------|\n" +
			"| 强一致性 | 读总是看到最新写入 |\n" +
			"| 最终一致性 | 停止写入后，最终所有读取一致 |\n" +
			"| 因果一致性 | 保持因果关系的顺序 |\n" +
			"| 读己写一致性 | 自己总能读到自己的最新写入 |\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第5-6章、第9章\n" +
			"- Google Spanner 论文\n" +
			"- Amazon Dynamo 论文",
	},
	{
		ID:          "modeling-schema-evolution",
		Title:       "Schema 演化与版本管理",
		Category:    "01 数据建模",
		Difficulty:  "高级",
		Order:       4,
		Description: "掌握 Schema 演化策略，理解向前/向后兼容，Avro/Protobuf schema 版本管理",
		Content: "## Schema 演化与版本管理\n\n" +
			"业务在变化，Schema 不可避免地需要演进。关键问题是：如何在不停机的情况下变更 Schema？\n\n" +
			"### 兼容性概念\n\n" +
			"| 类型 | 含义 | 适用场景 |\n|------|------|----------|\n" +
			"| 向后兼容(Backward) | 新代码能读旧数据 | 升级读取端 |\n" +
			"| 向前兼容(Forward) | 旧代码能读新数据 | 升级写入端 |\n" +
			"| 完全兼容 | 两者都满足 | 双向滚动升级 |\n\n" +
			"### 兼容的 Schema 变更\n\n" +
			"**安全变更（向后兼容）**：\n" +
			"- 添加可选字段（有默认值）\n" +
			"- 删除可选字段（读取端忽略）\n" +
			"- 放宽字段类型（int → long）\n\n" +
			"**破坏性变更**：\n" +
			"- 添加必填字段\n" +
			"- 删除必填字段\n" +
			"- 收窄字段类型（long → int）\n" +
			"- 重命名字段\n\n" +
			"### 序列化格式的 Schema 演化\n\n" +
			"| 格式 | Schema 演化支持 | 特点 |\n|------|----------------|------|\n" +
			"| JSON | 无 Schema | 灵活但无保障 |\n" +
			"| Avro | 优秀（Reader/Writer Schema） | Hadoop 生态首选 |\n" +
			"| Protobuf | 良好（字段编号） | gRPC 通信首选 |\n" +
			"| Thrift | 良好 | 跨语言 RPC |\n\n" +
			"### Avro Schema 演化原理\n\n" +
			"Avro 使用 Reader Schema 和 Writer Schema 匹配：\n" +
			"- 写入时记录 Writer Schema\n" +
			"- 读取时用 Reader Schema 对比\n" +
			"- 字段名匹配后，缺失字段用默认值\n\n" +
			"### 数据库 Schema 演化\n\n" +
			"参考「05 SQL与迁移」中的企业级 DDL 变更管理课程。\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第4章\n" +
			"- Confluent: Schema Registry and Compatibility\n" +
			"- Protobuf Language Guide (第3版)",
	},
}
