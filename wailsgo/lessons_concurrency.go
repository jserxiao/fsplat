package main

// lessonsConcurrency 02 并发与幂等（第三档·深水区挑战）
// 参考书籍：《数据密集型应用系统设计》(DDIA) 第7章、《Java并发编程实战》
// 参考博客：Martin Fowler - CQRS, ThoughtWorks Technology Radar
var lessonsConcurrency = []Lesson{
	{
		ID:          "concurrency-isolation-levels",
		Title:       "事务隔离级别与并发异常",
		Category:    "02 并发与幂等",
		Difficulty:  "高级",
		Order:       1,
		Description: "深入理解四种事务隔离级别及其对应的并发异常",
		Content: "## 事务隔离级别与并发异常\n\n" +
			"### 为什么需要隔离\n\n" +
			"当多个事务并发执行时，如果不做隔离，会产生多种异常。参考 DDIA 第7章和 SQL 标准。\n\n" +
			"### 并发异常一览\n\n" +
			"| 异常 | 描述 | 示例 |\n|------|------|------|\n" +
			"| 脏读(Dirty Read) | 读到其他事务未提交的数据 | T1 改了 X 但回滚，T2 读到了改后的值 |\n" +
			"| 不可重复读 | 同一事务两次读同一行结果不同 | T1 读 X=100，T2 改 X=200 并提交，T1 再读 X=200 |\n" +
			"| 幻读(Phantom Read) | 同一条件两次查询行数不同 | T1 查 count=5，T2 插入新行，T1 查 count=6 |\n" +
			"| 丢失更新(Lost Update) | 两个事务同时写，一个覆盖另一个 | T1 和 T2 都读 X=100，都加 50，写回 150（应为 200） |\n\n" +
			"### 四种隔离级别\n\n" +
			"| 隔离级别 | 脏读 | 不可重复读 | 幻读 | 性能 |\n|----------|------|-----------|------|------|\n" +
			"| Read Uncommitted | 可能 | 可能 | 可能 | 最高 |\n" +
			"| Read Committed | 避免 | 可能 | 可能 | 高 |\n" +
			"| Repeatable Read | 避免 | 避免 | 可能 | 中 |\n" +
			"| Serializable | 避免 | 避免 | 避免 | 最低 |\n\n" +
			"### 各数据库默认隔离级别\n\n" +
			"| 数据库 | 默认级别 | 备注 |\n|--------|----------|------|\n" +
			"| PostgreSQL | Read Committed | 支持 Serializable(SSI) |\n" +
			"| MySQL InnoDB | Repeatable Read | 用 MVCC + Gap Lock 避免幻读 |\n" +
			"| Oracle | Read Committed | 不支持 Repeatable Read |\n" +
			"| SQLite | Serializable | 串行化执行 |\n\n" +
			"### MVCC（多版本并发控制）\n\n" +
			"PostgreSQL 和 MySQL InnoDB 都使用 MVCC 实现并发控制：\n" +
			"- 每行数据保存多个版本\n" +
			"- 读操作不阻塞写操作\n" +
			"- 写操作不阻塞读操作\n" +
			"- 通过事务 ID 和快照确定可见版本\n\n" +
			"### 乐观锁 vs 悲观锁\n\n" +
			"| 策略 | 原理 | 适用场景 |\n|------|------|----------|\n" +
			"| 悲观锁 | 先加锁再操作 | 冲突频繁、临界区长 |\n" +
			"| 乐观锁 | 先操作再验证(CAS/version) | 冲突少、读多写少 |\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第7章\n" +
			"- 《数据库系统概念》第14-15章\n" +
			"- PostgreSQL 文档: Transaction Isolation",
	},
	{
		ID:          "concurrency-distributed-tx",
		Title:       "分布式事务",
		Category:    "02 并发与幂等",
		Difficulty:  "高级",
		Order:       2,
		Description: "掌握 2PC、TCC、Saga、本地消息表等分布式事务方案",
		Content: "## 分布式事务\n\n" +
			"当一次操作涉及多个独立的数据源时，需要分布式事务来保证一致性。\n\n" +
			"### CAP 与 BASE\n\n" +
			"- **CAP**：一致性、可用性、分区容忍（三选二）\n" +
			"- **BASE**：基本可用、软状态、最终一致\n\n" +
			"> 分布式场景下，强一致性代价极高，通常选择最终一致性。\n\n" +
			"### 方案一：2PC（两阶段提交）\n\n" +
			"```\n" +
			"阶段1：协调者问所有参与者「能否提交」→ 参与者锁定资源并回复\n" +
			"阶段2：全部同意 → 提交；任一拒绝 → 回滚\n" +
			"```\n\n" +
			"**优点**：强一致\n" +
			"**缺点**：同步阻塞、协调者单点、故障恢复复杂\n\n" +
			"### 方案二：TCC（Try-Confirm-Cancel）\n\n" +
			"| 阶段 | 动作 | 说明 |\n|------|------|------|\n" +
			"| Try | 预留资源 | 冻结余额、预占库存 |\n" +
			"| Confirm | 确认执行 | 扣减冻结、实际扣减 |\n" +
			"| Cancel | 取消 | 释放冻结、恢复库存 |\n\n" +
			"**优点**：无全局锁，性能好\n" +
			"**缺点**：业务侵入大，需实现三个接口\n\n" +
			"### 方案三：Saga 模式\n\n" +
			"将长事务拆分为一系列本地事务，每个有对应的补偿操作：\n\n" +
			"```\n" +
			"T1(创建订单) → T2(扣减库存) → T3(扣减余额) → T4(发通知)\n" +
			"    ↕ C1(取消订单)   ↕ C2(恢复库存)   ↕ C3(恢复余额)\n" +
			"```\n\n" +
			"如果 T3 失败，执行 C2、C1 回滚。\n\n" +
			"### 方案四：本地消息表\n\n" +
			"将分布式事务拆解为本地事务 + 消息通知：\n" +
			"1. 本地事务：业务操作 + 记录消息表（同一个事务）\n" +
			"2. 定时扫描消息表，发送到 MQ\n" +
			"3. 消费者处理消息，完成后 ACK\n\n" +
			"### 方案五：最大努力通知\n\n" +
			"不保证最终一致，只做最大努力通知（如支付结果回调）。\n\n" +
			"### 方案选型\n\n" +
			"| 方案 | 一致性 | 性能 | 复杂度 | 适用场景 |\n|------|--------|------|--------|----------|\n" +
			"| 2PC | 强 | 低 | 高 | 银行、金融核心 |\n" +
			"| TCC | 强 | 中 | 中 | 支付、交易 |\n" +
			"| Saga | 最终 | 高 | 中 | 订单流程、旅行预订 |\n" +
			"| 本地消息表 | 最终 | 高 | 低 | 异步解耦 |\n\n" +
			"### 参考阅读\n\n" +
			"- 《数据密集型应用系统设计》第7-9章\n" +
			"- 阿里 Seata 文档\n" +
			"- Microservices.io: Saga Pattern",
	},
	{
		ID:          "concurrency-idempotency",
		Title:       "幂等性设计",
		Category:    "02 并发与幂等",
		Difficulty:  "高级",
		Order:       3,
		Description: "掌握幂等性原理和实现方案：唯一索引、Token、状态机、乐观锁",
		Content: "## 幂等性设计\n\n" +
			"### 什么是幂等\n\n" +
			"幂等(Idempotency)是指：同一操作执行一次与执行多次，对系统状态的影响相同。\n\n" +
			"```\n" +
			"f(f(x)) = f(x)\n" +
			"```\n\n" +
			"### 为什么需要幂等\n\n" +
			"- 网络超时，客户端重试\n" +
			"- 消息队列重复消费\n" +
			"- 用户重复点击\n" +
			"- 故障切换后重放\n\n" +
			"### 天然幂等的操作\n\n" +
			"| 操作 | 幂等性 | 原因 |\n|------|--------|------|\n" +
			"| SELECT | 幂等 | 只读 |\n" +
			"| DELETE WHERE id=x | 幂等 | 删一次和删多次结果相同 |\n" +
			"| UPDATE x=5 | 幂等 | 设为固定值 |\n" +
			"| INSERT | 不幂等 | 会产生多条记录 |\n" +
			"| UPDATE x=x+1 | 不幂等 | 每次加 1 |\n\n" +
			"### 幂等实现方案\n\n" +
			"#### 方案1：唯一索引\n\n" +
			"利用数据库唯一索引防止重复插入：\n" +
			"```\n" +
			"CREATE UNIQUE INDEX idx_order_no ON orders(order_no);\n" +
			"```\n\n" +
			"#### 方案2：Token 机制\n\n" +
			"1. 客户端先获取 Token\n" +
			"2. 提交时携带 Token\n" +
			"3. 服务端校验并删除 Token\n" +
			"4. 重复提交时 Token 已失效\n\n" +
			"#### 方案3：乐观锁(版本号)\n\n" +
			"```\n" +
			"UPDATE account SET balance = balance - 100, version = version + 1\n" +
			"WHERE id = 1 AND version = 5;\n" +
			"```\n\n" +
			"#### 方案4：状态机\n\n" +
			"只允许特定状态转换：\n" +
			"```\n" +
			"UPDATE orders SET status = 'paid' WHERE id = 1 AND status = 'pending';\n" +
			"```\n\n" +
			"### HTTP 幂等\n\n" +
			"| 方法 | 幂等 | 安全 |\n|------|------|------|\n" +
			"| GET | 是 | 是 |\n" +
			"| PUT | 是 | 否 |\n" +
			"| DELETE | 是 | 否 |\n" +
			"| POST | 否 | 否 |\n" +
			"| PATCH | 否 | 否 |\n\n" +
			"### 参考阅读\n\n" +
			"- Stripe API Design: Idempotency\n" +
			"- HTTP/1.1 RFC 7231\n" +
			"- 阿里中间件团队博客：幂等性设计",
	},
}
