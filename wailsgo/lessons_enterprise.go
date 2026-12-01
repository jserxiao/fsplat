package main

// lessonsEnterprise 企业级 DDL 变更管理课程
var lessonsEnterprise = []Lesson{
	// ==================== 第 1 节：企业级建表流程 ====================
	{
		ID:          "ent-create-table-flow",
		Title:       "企业级建表全流程",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       1,
		Description: "从需求分析到上线的完整建表流程，包含建模、约束、索引、注释、审核",
		Content: "## 企业级建表全流程\n\n" +
			"在企业级项目中，建表不是随手写一句 `CREATE TABLE` 就完事，而是要经过完整的流程。\n\n" +
			"### 建表生命周期\n\n" +
			"| 阶段 | 产出物 | 参与角色 |\n|------|--------|----------|\n" +
			"| ① 需求分析 | 字段清单、业务规则 | 产品、开发 |\n" +
			"| ② 概念建模 | ER 图 | 架构师 |\n" +
			"| ③ 逻辑建模 | 表结构文档 | 开发 |\n" +
			"| ④ 物理建表 | DDL 脚本 | 开发 |\n" +
			"| ⑤ 审核评审 | 评审记录 | DBA、开发 |\n" +
			"| ⑥ 测试验证 | 测试报告 | 测试 |\n" +
			"| ⑦ 上线执行 | 变更记录 | DBA |\n\n" +
			"### 第一步：需求分析\n\n" +
			"明确要存储什么数据、字段有哪些、业务规则是什么。\n\n" +
			"**示例需求**：设计一个用户收货地址表\n" +
			"- 用户可以有多个收货地址（最多 20 个）\n" +
			"- 必须有收件人、手机号、详细地址\n" +
			"- 只能有一个默认地址\n" +
			"- 地址有标签（家、公司、学校等）\n\n" +
			"### 第二步：概念建模\n\n" +
			"用 ER 图描述实体和关系：\n" +
			"- **用户** (1) ──< **收货地址** (N)\n" +
			"- 一个用户对应多个收货地址（一对多）\n\n" +
			"### 第三步：逻辑建模\n\n" +
			"将需求转化为表结构设计文档：\n\n" +
			"| 字段名 | 类型 | 约束 | 说明 |\n|--------|------|------|------|\n" +
			"| id | BIGINT | PK, AUTO | 主键 |\n" +
			"| user_id | BIGINT | NOT NULL, FK | 用户ID |\n" +
			"| recipient | VARCHAR(50) | NOT NULL | 收件人 |\n" +
			"| phone | VARCHAR(20) | NOT NULL | 手机号 |\n" +
			"| province | VARCHAR(20) | NOT NULL | 省份 |\n" +
			"| city | VARCHAR(20) | NOT NULL | 城市 |\n" +
			"| detail | VARCHAR(200) | NOT NULL | 详细地址 |\n" +
			"| tag | VARCHAR(20) | | 标签（家/公司） |\n" +
			"| is_default | INT | DEFAULT 0 | 是否默认 |\n" +
			"| created_at | DATETIME | DEFAULT now | 创建时间 |\n" +
			"| updated_at | DATETIME | DEFAULT now | 更新时间 |\n\n" +
			"### 第四步：物理建表\n\n" +
			"编写 DDL 脚本（SQLite 版本）：\n" +
			codeFence("sql") + "\nCREATE TABLE user_addresses (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  user_id INTEGER NOT NULL,\n  recipient TEXT NOT NULL,\n  phone TEXT NOT NULL,\n  province TEXT NOT NULL,\n  city TEXT NOT NULL,\n  detail TEXT NOT NULL,\n  tag TEXT,\n  is_default INTEGER NOT NULL DEFAULT 0,\n  created_at TEXT DEFAULT (datetime('now')),\n  updated_at TEXT DEFAULT (datetime('now')),\n  FOREIGN KEY (user_id) REFERENCES users(id),\n  CHECK(is_default IN (0, 1)),\n  CHECK(length(phone) >= 7)\n);\n" + codeFenceEnd() + "\n\n" +
			"### 第五步：索引规划\n\n" +
			"根据查询模式创建索引：\n" +
			codeFence("sql") + "\n-- 查询某用户的所有地址（高频查询）\nCREATE INDEX idx_addr_user_id ON user_addresses(user_id);\n\n-- 查询某用户的默认地址\nCREATE INDEX idx_addr_default ON user_addresses(user_id, is_default);\n" + codeFenceEnd() + "\n\n" +
			"### 第六步：表注释（文档化）\n\n" +
			"在企业中，表和字段必须有注释，方便团队协作：\n" +
			codeFence("sql") + "\n-- SQLite 不支持 COMMENT，但可以用 -- 注释文档化\n-- MySQL 写法：\n-- CREATE TABLE user_addresses (\n--   id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键',\n--   user_id BIGINT NOT NULL COMMENT '用户ID',\n--   recipient VARCHAR(50) NOT NULL COMMENT '收件人姓名',\n--   ...\n-- ) COMMENT='用户收货地址表';\n" + codeFenceEnd() + "\n\n" +
			"### 第七步：审核 Checklist\n\n" +
			"建表前必须通过以下审核：\n\n" +
			"**结构审核**\n" +
			"- [ ] 表名符合命名规范（小写+下划线，名词复数）\n" +
			"- [ ] 每张表有自增主键\n" +
			"- [ ] 包含 created_at 和 updated_at 审计字段\n" +
			"- [ ] 字段命名清晰，无歧义缩写\n\n" +
			"**约束审核**\n" +
			"- [ ] 关键字段有 NOT NULL\n" +
			"- [ ] 唯一标识有 UNIQUE 约束\n" +
			"- [ ] 数值范围有 CHECK 约束\n" +
			"- [ ] 外键关系正确定义\n\n" +
			"**性能审核**\n" +
			"- [ ] 高频查询字段有索引\n" +
			"- [ ] 避免过多索引（影响写入性能）\n" +
			"- [ ] 大文本字段单独存储或拆表\n\n" +
			"### 总结：建表流程对比\n\n" +
			"| 维度 | 业余做法 | 企业做法 |\n|------|----------|----------|\n" +
			"| 流程 | 直接写 SQL | 需求→建模→审核→上线 |\n" +
			"| 文档 | 无 | 表结构文档 + ER 图 |\n" +
			"| 约束 | 很少加 | 完整的 NOT NULL/CHECK/FK |\n" +
			"| 索引 | 事后补 | 建表时一并规划 |\n" +
			"| 审核 | 自己决定 | DBA + 团队评审 |\n" +
			"| 注释 | 无 | 每个字段都有注释 |",
		Example: "CREATE TABLE user_addresses (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  user_id INTEGER NOT NULL,\n  recipient TEXT NOT NULL,\n  phone TEXT NOT NULL,\n  detail TEXT NOT NULL,\n  is_default INTEGER NOT NULL DEFAULT 0 CHECK(is_default IN (0, 1)),\n  created_at TEXT DEFAULT (datetime('now'))\n);",
	},

	// ==================== 第 2 节：表结构变更管理 ====================
	{
		ID:          "ent-alter-table",
		Title:       "ALTER TABLE 变更管理",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       2,
		Description: "掌握 ALTER TABLE 各场景操作，理解变更风险与注意事项",
		Content: "## ALTER TABLE 变更管理\n\n" +
			"业务在发展，表结构不可能一成不变。如何安全地变更表结构是企业开发的核心能力。\n\n" +
			"### ALTER TABLE 支持的操作\n\n" +
			"| 操作 | 语法 | 风险等级 |\n|------|------|----------|\n" +
			"| 添加列 | ADD COLUMN | 低 |\n" +
			"| 重命名列 | RENAME COLUMN | 中 |\n" +
			"| 重命名表 | RENAME TO | 中 |\n" +
			"| 删除列 | DROP COLUMN | 高（SQLite 限制） |\n" +
			"| 修改列类型 | （需重建表） | 高 |\n" +
			"| 添加约束 | （需重建表） | 高 |\n\n" +
			"> SQLite 的 ALTER TABLE 能力有限，不能直接删除列、修改列类型或添加约束。\n\n" +
			"### 场景一：添加列（低风险）\n\n" +
			"最常见、最安全的变更操作：\n" +
			codeFence("sql") + "\n-- 给 employees 表添加手机号字段\nALTER TABLE employees ADD COLUMN phone TEXT;\n\n-- 添加带默认值的列\nALTER TABLE employees ADD COLUMN status TEXT DEFAULT 'active';\n\n-- 添加带约束的列\nALTER TABLE employees ADD COLUMN age INTEGER CHECK(age >= 0 AND age <= 150);\n" + codeFenceEnd() + "\n\n" +
			"**注意点**：\n" +
			"- 新列默认追加到末尾，不能指定位置\n" +
			"- SQLite 中 ADD COLUMN 不能加 PRIMARY KEY 或 UNIQUE 约束\n" +
			"- 如果表已有数据，新列必须有默认值或允许 NULL\n" +
			"- 大表添加列可能锁表（取决于数据库引擎）\n\n" +
			"### 场景二：重命名列（中风险）\n\n" +
			codeFence("sql") + "\n-- SQLite 3.25+ 支持\nALTER TABLE employees RENAME COLUMN phone TO mobile;\n" + codeFenceEnd() + "\n\n" +
			"**注意点**：\n" +
			"- 重命名后所有引用该列的视图、触发器需同步更新\n" +
			"- 应用层代码需同步修改\n" +
			"- 建议先搜索全部引用点再操作\n\n" +
			"### 场景三：重命名表（中风险）\n\n" +
			codeFence("sql") + "\nALTER TABLE employees RENAME TO staff;\n" + codeFenceEnd() + "\n\n" +
			"**注意点**：\n" +
			"- 所有外键引用需更新\n" +
			"- 所有视图、触发器需重建\n" +
			"- 应用层 SQL 需同步修改\n" +
			"- 建议使用视图做过渡层（先建同名视图指向新表）\n\n" +
			"### 场景四：删除列 / 修改列类型（高风险）\n\n" +
			"SQLite 不支持直接 DROP COLUMN，需要用「12 步法」重建表：\n\n" +
			codeFence("sql") + "\n-- SQLite 删除列的标准流程（12步法）\n\n-- 1. 开启外键约束暂停\nPRAGMA foreign_keys = OFF;\n\n-- 2. 开启事务\nBEGIN TRANSACTION;\n\n-- 3. 创建新表（不含要删除的列）\nCREATE TABLE employees_new (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  department TEXT,\n  salary REAL,\n  hire_date TEXT,\n  email TEXT\n  -- phone 列已删除\n);\n\n-- 4. 从旧表复制数据\nINSERT INTO employees_new (id, name, department, salary, hire_date, email)\nSELECT id, name, department, salary, hire_date, email FROM employees;\n\n-- 5. 删除旧表\nDROP TABLE employees;\n\n-- 6. 重命名新表\nALTER TABLE employees_new RENAME TO employees;\n\n-- 7. 重建索引\nCREATE INDEX idx_employees_email ON employees(email);\n\n-- 8. 重建视图（如果有）\n-- CREATE VIEW ...\n\n-- 9. 重建触发器（如果有）\n-- CREATE TRIGGER ...\n\n-- 10. 检查外键完整性\nPRAGMA foreign_key_check;\n\n-- 11. 提交事务\nCOMMIT;\n\n-- 12. 恢复外键约束\nPRAGMA foreign_keys = ON;\n" + codeFenceEnd() + "\n\n" +
			"### 变更风险评估矩阵\n\n" +
			"| 变更类型 | 数据风险 | 锁表风险 | 兼容风险 | 回滚难度 |\n|----------|----------|----------|----------|----------|\n" +
			"| ADD COLUMN（允许NULL） | 无 | 低 | 低 | 易 |\n" +
			"| ADD COLUMN（NOT NULL） | 中 | 中 | 中 | 中 |\n" +
			"| RENAME COLUMN | 无 | 低 | 高 | 中 |\n" +
			"| RENAME TABLE | 无 | 低 | 高 | 中 |\n" +
			"| DROP COLUMN | 高 | 高 | 高 | 难 |\n" +
			"| 修改列类型 | 高 | 高 | 高 | 难 |\n" +
			"| 添加约束 | 中 | 中 | 低 | 中 |\n\n" +
			"### 变更操作的最佳实践\n\n" +
			"**1. 变更前备份**\n" +
			codeFence("sql") + "\n-- 备份表结构和数据\nCREATE TABLE employees_backup AS SELECT * FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"**2. 在事务中操作**\n" +
			codeFence("sql") + "\nBEGIN TRANSACTION;\n-- 变更操作...\n-- 验证无误后\nCOMMIT;\n-- 如有问题\nROLLBACK;\n" + codeFenceEnd() + "\n\n" +
			"**3. 变更后验证**\n" +
			codeFence("sql") + "\n-- 检查表结构\nPRAGMA table_info(employees);\n\n-- 检查数据完整性\nSELECT COUNT(*) FROM employees;\n\n-- 检查外键\nPRAGMA foreign_key_check;\n" + codeFenceEnd() + "\n\n" +
			"**4. 分步执行**\n" +
			"- 不要一个脚本里堆 10 个 ALTER\n" +
			"- 每个变更单独执行、单独验证\n" +
			"- 出问题时可以精确定位",
		Example: "-- 给 employees 表添加手机号列\nALTER TABLE employees ADD COLUMN phone TEXT;",
	},

	// ==================== 第 3 节：字段变更与数据迁移 ====================
	{
		ID:          "ent-field-migration",
		Title:       "字段变更与数据迁移",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       3,
		Description: "字段添加、类型变更、重命名、删除的完整操作流程与数据迁移策略",
		Content: "## 字段变更与数据迁移\n\n" +
			"字段变更是 DDL 变更中最频繁的场景，也是最容易出错的地方。\n\n" +
			"### 字段变更的四种场景\n\n" +
			"```\n" +
			"加字段 → 改类型 → 改名字 → 删字段\n" +
			"  低       高       中       高\n" +
			"```\n\n" +
			"### 一、加字段\n\n" +
			"#### 简单加列（允许 NULL）\n" +
			codeFence("sql") + "\nALTER TABLE employees ADD COLUMN nickname TEXT;\n-- 旧数据该列自动为 NULL\n" + codeFenceEnd() + "\n\n" +
			"#### 加列并填充默认值\n" +
			codeFence("sql") + "\n-- 方式1：ADD COLUMN 带 DEFAULT（新行自动填充，旧行也填充）\nALTER TABLE employees ADD COLUMN status TEXT DEFAULT 'active';\n\n-- 方式2：先加 NULL 列，再 UPDATE 填充（适合复杂默认值）\nALTER TABLE employees ADD COLUMN level TEXT;\nUPDATE employees SET level = CASE\n  WHEN salary >= 20000 THEN 'senior'\n  WHEN salary >= 10000 THEN 'mid'\n  ELSE 'junior'\nEND;\n" + codeFenceEnd() + "\n\n" +
			"#### 企业级加列最佳实践：分两步上线\n\n" +
			"**第一步（版本 v1.1）**：只加列，应用代码不读不写\n" +
			codeFence("sql") + "\nALTER TABLE employees ADD COLUMN phone TEXT;\n" + codeFenceEnd() + "\n\n" +
			"**第二步（版本 v1.2）**：应用代码开始使用新列\n" +
			"- 确保 v1.1 已全量部署，所有环境都有新列\n" +
			"- 应用层开始读写 phone 字段\n\n" +
			"> 这种「先加列，后用列」的分离策略，避免了部署顺序导致的错误。\n\n" +
			"### 二、改字段类型\n\n" +
			"SQLite 不支持直接修改列类型，需要用重建表法。\n\n" +
			"**示例**：将 salary 从 REAL 改为 INTEGER\n\n" +
			codeFence("sql") + "\n-- 1. 创建新表\nCREATE TABLE employees_new (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  department TEXT,\n  salary INTEGER NOT NULL DEFAULT 0,\n  hire_date TEXT,\n  email TEXT\n);\n\n-- 2. 迁移数据（做类型转换）\nINSERT INTO employees_new (id, name, department, salary, hire_date, email)\nSELECT id, name, department, CAST(salary AS INTEGER), hire_date, email\nFROM employees;\n\n-- 3. 替换表\nDROP TABLE employees;\nALTER TABLE employees_new RENAME TO employees;\n\n-- 4. 重建索引\nCREATE INDEX IF NOT EXISTS idx_employees_email ON employees(email);\n" + codeFenceEnd() + "\n\n" +
			"#### 类型转换风险点\n\n" +
			"| 转换方向 | 风险 | 说明 |\n|----------|------|------|\n" +
			"| TEXT → INTEGER | 截断/失败 | 非数字字符串会变成 0 |\n" +
			"| REAL → INTEGER | 精度丢失 | 3.14 变成 3 |\n" +
			"| INTEGER → TEXT | 无风险 | 自动转换 |\n" +
			"| TEXT → DATE | 格式问题 | 需确保格式一致 |\n" +
			"| 缩短 VARCHAR | 数据截断 | 超长数据会被截断 |\n\n" +
			"### 三、改字段名\n\n" +
			"#### 直接改名（SQLite 3.25+）\n" +
			codeFence("sql") + "\nALTER TABLE employees RENAME COLUMN phone TO mobile;\n" + codeFenceEnd() + "\n\n" +
			"#### 企业级改名策略：双写过渡\n\n" +
			"当字段被大量引用时，直接改名可能导致线上故障。推荐「双写过渡」策略：\n\n" +
			"**阶段一：添加新列**\n" +
			codeFence("sql") + "\nALTER TABLE employees ADD COLUMN mobile TEXT;\n" + codeFenceEnd() + "\n\n" +
			"**阶段二：数据迁移**\n" +
			codeFence("sql") + "\nUPDATE employees SET mobile = phone WHERE mobile IS NULL AND phone IS NOT NULL;\n" + codeFenceEnd() + "\n\n" +
			"**阶段三：双写（应用层同时写 phone 和 mobile）**\n" +
			"- 应用层 INSERT/UPDATE 同时写两个字段\n" +
			"- 持续观察数据一致性\n\n" +
			"**阶段四：切换读（应用层改为只读 mobile）**\n" +
			"- 验证读取正常\n\n" +
			"**阶段五：清理旧字段**\n" +
			"- 确认无引用后，删除旧列\n\n" +
			"### 四、删字段\n\n" +
			"删除字段是最危险的操作，因为数据不可恢复。\n\n" +
			"#### 企业级删字段策略：先废弃后删除\n\n" +
			"**阶段一：标记废弃**\n" +
			"- 应用层不再读写该字段\n" +
			"- 字段保留但标记为 deprecated\n\n" +
			"**阶段二：观察期（1-2 周）**\n" +
			"- 监控是否有意外读写\n" +
			"- 确认无业务依赖\n\n" +
			"**阶段三：备份后删除**\n" +
			codeFence("sql") + "\n-- 先备份\nCREATE TABLE employees_backup_20240601 AS SELECT * FROM employees;\n\n-- 再删除（SQLite 重建表法）\nPRAGMA foreign_keys = OFF;\nBEGIN TRANSACTION;\nCREATE TABLE employees_new (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  department TEXT,\n  salary REAL,\n  hire_date TEXT,\n  email TEXT\n  -- phone 已删除\n);\nINSERT INTO employees_new SELECT id, name, department, salary, hire_date, email FROM employees;\nDROP TABLE employees;\nALTER TABLE employees_new RENAME TO employees;\nCOMMIT;\nPRAGMA foreign_keys = ON;\n" + codeFenceEnd() + "\n\n" +
			"### 数据迁移的通用原则\n\n" +
			"| 原则 | 说明 |\n|------|------|\n" +
			"| 先备份再迁移 | 永远留一份可回滚的副本 |\n" +
			"| 小批量分批迁移 | 避免一次性锁表太久 |\n" +
			"| 迁移后做校验 | 对比记录数、抽样对比值 |\n" +
			"| 保留旧字段一段时间 | 不要急于删除旧列 |\n" +
			"| 编写回滚脚本 | 万一迁移失败能快速恢复 |\n\n" +
			"### 迁移校验 SQL\n\n" +
			codeFence("sql") + "\n-- 校验记录数\nSELECT COUNT(*) FROM employees;        -- 新表\nSELECT COUNT(*) FROM employees_backup;  -- 备份表\n-- 两个数字应该相等\n\n-- 抽样对比\nSELECT * FROM employees EXCEPT SELECT * FROM employees_backup;\n-- 理想情况返回空集（无差异）\n" + codeFenceEnd() + "\n\n" +
			"### 总结：字段变更决策树\n\n" +
			"```\n" +
			"需要变更字段？\n" +
			"  ├─ 加字段\n" +
			"  │   ├─ 允许 NULL → 直接 ADD COLUMN\n" +
			"  │   └─ 需要默认值 → ADD COLUMN + UPDATE\n" +
			"  ├─ 改类型\n" +
			"  │   └─ 重建表 + CAST 转换 + 校验\n" +
			"  ├─ 改名字\n" +
			"  │   ├─ 低引用量 → RENAME COLUMN\n" +
			"  │   └─ 高引用量 → 双写过渡法\n" +
			"  └─ 删字段\n" +
			"      └─ 废弃观察 → 备份 → 重建表删除\n" +
			"```",
		Example: "-- 给 employees 表添加 nickname 列并填充默认值\nALTER TABLE employees ADD COLUMN nickname TEXT;\nUPDATE employees SET nickname = name WHERE nickname IS NULL;",
	},

	// ==================== 第 4 节：生产环境变更最佳实践 ====================
	{
		ID:          "ent-production-practices",
		Title:       "生产环境变更最佳实践",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       4,
		Description: "生产环境 DDL 变更的兼容性策略、灰度发布、回滚方案、审计与版本管理",
		Content: "## 生产环境变更最佳实践\n\n" +
			"在生产环境中执行 DDL 变更，最大的挑战不是 SQL 怎么写，而是如何做到**不停机、不丢数据、能回滚**。\n\n" +
			"### 一、兼容性策略：向前兼容 + 向后兼容\n\n" +
			"#### 向前兼容（旧代码能读新结构）\n\n" +
			"部署顺序：**先变更数据库，后部署新代码**\n\n" +
			"安全的变更（向前兼容）：\n" +
			"- ADD COLUMN（允许 NULL 或有 DEFAULT）\n" +
			"- ADD INDEX\n" +
			"- 新建表\n\n" +
			"不安全的变更（向前不兼容）：\n" +
			"- DROP COLUMN（旧代码还在用这个列）\n" +
			"- RENAME COLUMN（旧代码还在用旧名字）\n" +
			"- 修改列类型（旧代码类型不匹配）\n\n" +
			"#### 向后兼容（新代码能读旧结构）\n\n" +
			"部署顺序：**先部署新代码，后变更数据库**\n\n" +
			"策略：新代码同时兼容新旧两种表结构\n\n" +
			"**示例**：新增一个必填字段 `phone`\n\n" +
			"**阶段一**：先加列（允许 NULL）\n" +
			codeFence("sql") + "\nALTER TABLE employees ADD COLUMN phone TEXT;\n" + codeFenceEnd() + "\n\n" +
			"**阶段二**：部署新代码（phone 可选，默认 NULL）\n" +
			"- 新代码 INSERT 时不强制 phone\n" +
			"- 新代码 UPDATE 时可以写 phone\n\n" +
			"**阶段三**：逐步填充 phone 数据\n" +
			codeFence("sql") + "\nUPDATE employees SET phone = '000-0000' WHERE phone IS NULL;\n" + codeFenceEnd() + "\n\n" +
			"**阶段四**：添加 NOT NULL 约束（重建表）\n" +
			"- 确认所有行都有 phone 值后\n" +
			"- 重建表加上 NOT NULL\n\n" +
			"**阶段五**：部署最终代码（phone 必填）\n\n" +
			"### 二、灰度发布\n\n" +
			"对于大表的高风险变更，采用灰度策略：\n\n" +
			"#### 策略1：影子表验证\n" +
			codeFence("sql") + "\n-- 1. 创建影子表（结构变更后的新表）\nCREATE TABLE employees_shadow (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  department TEXT,\n  salary INTEGER NOT NULL DEFAULT 0,\n  hire_date TEXT,\n  email TEXT,\n  phone TEXT NOT NULL DEFAULT ''\n);\n\n-- 2. 同步数据到影子表\nINSERT INTO employees_shadow (id, name, department, salary, hire_date, email, phone)\nSELECT id, name, department, CAST(salary AS INTEGER), hire_date, email, COALESCE(phone, '')\nFROM employees;\n\n-- 3. 验证影子表数据\nSELECT COUNT(*) FROM employees;\nSELECT COUNT(*) FROM employees_shadow;\n\n-- 4. 确认无误后切换\n" + codeFenceEnd() + "\n\n" +
			"#### 策略2：分批迁移\n\n" +
			"对于百万行级别的大表，分批 UPDATE：\n" +
			codeFence("sql") + "\n-- 每次迁移 1000 行，避免长时间锁表\nUPDATE employees SET phone = '000-0000'\nWHERE phone IS NULL AND id BETWEEN 1 AND 1000;\n\n-- 下一次\nUPDATE employees SET phone = '000-0000'\nWHERE phone IS NULL AND id BETWEEN 1001 AND 2000;\n\n-- ... 直到全部完成\n" + codeFenceEnd() + "\n\n" +
			"### 三、回滚方案\n\n" +
			"每次变更都必须准备回滚 SQL。\n\n" +
			"| 变更操作 | 回滚操作 |\n|----------|----------|\n" +
			"| ADD COLUMN | DROP COLUMN（或忽略） |\n" +
			"| RENAME COLUMN | RENAME 回原名 |\n" +
			"| RENAME TABLE | RENAME 回原名 |\n" +
			"| DROP COLUMN | 从备份恢复 |\n" +
			"| CREATE TABLE | DROP TABLE |\n" +
			"| CREATE INDEX | DROP INDEX |\n\n" +
			"**回滚脚本模板**：\n" +
			codeFence("sql") + "\n-- 假设变更：ALTER TABLE employees ADD COLUMN phone TEXT;\n-- 回滚脚本：\n-- SQLite 不支持直接 DROP COLUMN，如果必须回滚：\n-- 方案A：忽略新列（推荐，不影响业务）\n-- 方案B：重建表删除该列（成本高）\n\n-- 假设变更：CREATE INDEX idx_emp_phone ON employees(phone);\n-- 回滚脚本：\nDROP INDEX IF EXISTS idx_emp_phone;\n" + codeFenceEnd() + "\n\n" +
			"### 四、变更版本管理\n\n" +
			"企业级项目使用迁移脚本管理 DDL 变更，类似 Git 的版本控制：\n\n" +
			"```\n" +
			"migrations/\n" +
			"├── 001_create_employees.sql\n" +
			"├── 002_create_departments.sql\n" +
			"├── 003_add_phone_to_employees.sql\n" +
			"├── 004_add_user_addresses.sql\n" +
			"├── 005_rename_phone_to_mobile.sql\n" +
			"└── 006_add_index_on_email.sql\n" +
			"```\n\n" +
			"每个迁移脚本包含 `up`（执行变更）和 `down`（回滚变更）：\n" +
			codeFence("sql") + "\n-- 003_add_phone_to_employees.sql\n-- UP: 执行变更\nALTER TABLE employees ADD COLUMN phone TEXT;\n\n-- DOWN: 回滚\n-- SQLite 无法直接 DROP COLUMN\n-- 重建表法（此处省略）\n" + codeFenceEnd() + "\n\n" +
			"### 五、变更审计\n\n" +
			"所有生产环境的 DDL 变更都应记录审计日志：\n\n" +
			codeFence("sql") + "\nCREATE TABLE ddl_audit_log (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  change_id TEXT NOT NULL,          -- 变更编号\n  sql_text TEXT NOT NULL,           -- 执行的SQL\n  operator TEXT NOT NULL,           -- 操作人\n  environment TEXT NOT NULL,        -- 环境（staging/production）\n  executed_at TEXT DEFAULT (datetime('now')),\n  status TEXT NOT NULL,             -- success/failed\n  rollback_sql TEXT,                -- 回滚SQL\n  affected_rows INTEGER DEFAULT 0   -- 影响行数\n);\n\n-- 记录审计\nINSERT INTO ddl_audit_log (change_id, sql_text, operator, environment, status, rollback_sql)\nVALUES ('003', 'ALTER TABLE employees ADD COLUMN phone TEXT', 'zhangsan', 'production', 'success', NULL);\n" + codeFenceEnd() + "\n\n" +
			"### 六、变更流程 SOP\n\n" +
			"```\n" +
			"1. 提交变更申请（DDL 脚本 + 回滚脚本 + 影响评估）\n" +
			"2. DBA 审核（语法检查、索引评估、风险定级）\n" +
			"3. 测试环境验证（执行 + 功能测试 + 性能测试）\n" +
			"4. 预发环境验证（真实数据量验证）\n" +
			"5. 生产环境执行（低峰期 + 灰度 + 监控）\n" +
			"6. 变更后验证（表结构检查 + 数据校验）\n" +
			"7. 归档审计记录\n" +
			"```\n\n" +
			"### 七、生产变更黄金法则\n\n" +
			"| 法则 | 说明 |\n|------|------|\n" +
			"| 不在高峰期变更 | 选择业务低峰期（如凌晨2-4点） |\n" +
			"| 不一次做多个变更 | 每次只做一个 DDL 变更 |\n" +
			"| 必须有回滚方案 | 没有「回不了」的变更 |\n" +
			"| 先测试后生产 | 测试→预发→生产，逐级验证 |\n" +
			"| 变更后密切监控 | 关注错误率、响应时间、慢查询 |\n" +
			"| 保持向前兼容 | 先加列后用列，先废弃后删除 |\n" +
			"| 记录一切 | SQL、操作人、时间、影响 |\n\n" +
			"### 总结：DDL 变更生命周期\n\n" +
			"```\n" +
			"需求 → 设计 → 审核 → 测试 → 预发 → 生产 → 验证 → 归档\n" +
			"                              ↓\n" +
			"                         监控 & 告警\n" +
			"                              ↓\n" +
			"                        异常 → 回滚\n" +
			"                        正常 → 完成\n" +
			"```",
		Example: "-- 生产环境安全加列示例\nALTER TABLE employees ADD COLUMN phone TEXT;\n\n-- 记录审计\nINSERT INTO ddl_audit_log (change_id, sql_text, operator, environment, status)\nVALUES ('003', 'ALTER TABLE employees ADD COLUMN phone TEXT', 'admin', 'production', 'success');",
	},
}
