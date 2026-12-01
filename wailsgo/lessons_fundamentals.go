package main

// lessonsFundamentals 数据库基础知识课程
// 课程大纲对照经典书籍目录设计：
//   -《SQL必知必会》（Ben Forta）第1-10课
//   -《数据库系统概念》（Silberschatz）第1-2章
//   -《SQL基础教程》（Mick）第1-3章
var lessonsFundamentals = []Lesson{
	// ==================== 第 1 课：了解 SQL（对照《SQL必知必会》第1课） ====================
	{
		ID:          "db-intro",
		Title:       "数据库基础概念",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       1,
		Description: "理解数据库、DBMS、表、行、列等核心概念（对照《SQL必知必会》第1课）",
		Content: "## 数据库基础概念\n\n" +
			"### 什么是数据库\n\n" +
			"数据库（Database）是按照一定数据结构来组织、存储和管理数据的仓库。\n\n" +
			"更准确地说，我们日常说的「数据库」通常指的是 **数据库管理系统（DBMS）**——负责创建、维护和操作数据库的软件。\n\n" +
			"| 概念 | 说明 | 类比 |\n|------|------|------|\n" +
			"| 数据库 Database | 有组织的数据容器 | 仓库 |\n" +
			"| DBMS | 管理数据库的软件 | 仓库管理员 |\n" +
			"| 表 Table | 特定类型数据的结构化清单 | 货架 |\n" +
			"| 列 Column | 表中的一个字段 | 商品属性 |\n" +
			"| 行 Row | 表中的一条记录 | 一件商品 |\n" +
			"| 主键 Primary Key | 唯一标识每行的列 | 商品条码 |\n" +
			"| 模式 Schema | 数据库和表的布局及特性信息 | 货架规划图 |\n\n" +
			"### 为什么需要数据库\n\n" +
			"想象你管理一家公司的人事信息：\n" +
			"- 用 **Excel**：几百人还行，几万人就卡死了，多人同时编辑会冲突\n" +
			"- 用 **文件**：查找、统计、排序都得自己写程序，容易出错\n" +
			"- 用 **数据库**：高效存储、快速查询、支持多人并发、保证数据安全\n\n" +
			"### 数据库的核心功能\n\n" +
			"| 功能 | 说明 |\n|------|------|\n" +
			"| 数据存储 | 持久化保存大量数据 |\n" +
			"| 快速查询 | 通过索引等机制快速检索数据 |\n" +
			"| 并发控制 | 多个用户同时读写不冲突 |\n" +
			"| 数据完整性 | 保证数据正确、一致、不丢失 |\n" +
			"| 安全控制 | 权限管理，防止未授权访问 |\n\n" +
			"### 常见数据库管理系统\n\n" +
			"| 类型 | 代表 | 特点 |\n|------|------|------|\n" +
			"| 关系型 | MySQL, PostgreSQL, SQLite, Oracle, SQL Server | 用表格存储数据，支持 SQL |\n" +
			"| 文档型 | MongoDB | 用 JSON 文档存储数据 |\n" +
			"| 键值型 | Redis | 超高速缓存，简单结构 |\n" +
			"| 图数据库 | Neo4j | 专门处理关系网络 |\n\n" +
			"### 主键的规则\n\n" +
			"主键是一列（或一组列），其值能够唯一标识表中的每一行。主键必须满足：\n" +
			"- 任意两行都不具有相同的主键值\n" +
			"- 每行都必须具有主键值（不允许 NULL）\n" +
			"- 主键列中的值不应频繁修改\n" +
			"- 主键值不能重用（删除某行后其主键不能分配给新行）\n\n" +
			"### 本平台使用的数据库\n\n" +
			"本平台使用 **SQLite**，它是一个轻量级的嵌入式关系型数据库：\n" +
			"- 不需要安装服务器，直接嵌入程序中\n" +
			"- 数据存储在单个文件中（本平台使用内存模式）\n" +
			"- 支持标准 SQL 语法\n" +
			"- 非常适合学习和开发测试",
		Example: "SELECT 'Hello, 数据库!' AS 欢迎语;",
	},

	// ==================== 第 2 课：SQL 语言概述（对照《SQL必知必会》第1课 + 《数据库系统概念》第2章） ====================
	{
		ID:          "sql-overview",
		Title:       "SQL 语言概述与分类",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       2,
		Description: "了解 SQL 语言的历史、分类（DQL/DML/DDL/DCL/TCL）和书写规范",
		Content: "## SQL 语言概述与分类\n\n" +
			"### 什么是 SQL\n\n" +
			"SQL（Structured Query Language，结构化查询语言）是操作关系型数据库的标准语言。\n\n" +
			"SQL 最初由 IBM 在 1970 年代开发，后成为 ANSI/ISO 标准。几乎所有重要的 DBMS 都支持 SQL。\n\n" +
			"### SQL 语句分类\n\n" +
			"| 类别 | 全称 | 作用 | 常用语句 |\n|------|------|------|------|\n" +
			"| DQL | 数据查询语言 | 查询数据 | SELECT |\n" +
			"| DML | 数据操作语言 | 增删改数据 | INSERT, UPDATE, DELETE |\n" +
			"| DDL | 数据定义语言 | 定义和修改结构 | CREATE, ALTER, DROP |\n" +
			"| DCL | 数据控制语言 | 权限管理 | GRANT, REVOKE |\n" +
			"| TCL | 事务控制语言 | 事务管理 | COMMIT, ROLLBACK, BEGIN |\n\n" +
			"### DQL：数据查询\n\n" +
			"查询是 SQL 最核心的功能：\n" +
			codeFence("sql") + "\nSELECT name, salary FROM employees WHERE salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"### DML：数据操作\n\n" +
			"插入、更新、删除数据：\n" +
			codeFence("sql") + "\nINSERT INTO employees (name, salary) VALUES ('新员工', 15000);\nUPDATE employees SET salary = 16000 WHERE name = '新员工';\nDELETE FROM employees WHERE name = '新员工';\n" + codeFenceEnd() + "\n\n" +
			"### DDL：数据定义\n\n" +
			"创建和修改表结构：\n" +
			codeFence("sql") + "\nCREATE TABLE students (\n  id INTEGER PRIMARY KEY,\n  name TEXT NOT NULL,\n  age INTEGER\n);\n" + codeFenceEnd() + "\n\n" +
			"### SQL 语句的执行顺序\n\n" +
			"了解 SQL 执行顺序对理解查询行为至关重要：\n\n" +
			"```\n" +
			"书写顺序：SELECT → FROM → WHERE → GROUP BY → HAVING → ORDER BY → LIMIT\n" +
			"执行顺序：FROM → WHERE → GROUP BY → HAVING → SELECT → ORDER BY → LIMIT\n" +
			"```\n\n" +
			"1. **FROM**：确定数据来源（表）\n" +
			"2. **WHERE**：过滤行\n" +
			"3. **GROUP BY**：分组\n" +
			"4. **HAVING**：过滤分组\n" +
			"5. **SELECT**：选择列（此时才计算别名）\n" +
			"6. **ORDER BY**：排序\n" +
			"7. **LIMIT**：限制行数\n\n" +
			"> 这就是为什么 WHERE 中不能用列别名，但 ORDER BY 中可以。\n\n" +
			"### SQL 书写规范\n\n" +
			"- 关键字建议 **大写**（SELECT, FROM, WHERE）\n" +
			"- 表名和列名用小写或下划线命名\n" +
			"- 每条语句以分号结尾\n" +
			"- 适当换行和缩进，提高可读性\n" +
			"- 字符串用单引号，数字直接写\n" +
			"- 注释用 `--`（单行）或 `/* */`（多行）\n\n" +
			"### SQL 注释\n\n" +
			codeFence("sql") + "\n-- 这是单行注释\nSELECT name, salary FROM employees; -- 行尾注释\n\n/* 这是\n   多行注释 */\nSELECT * FROM departments;\n" + codeFenceEnd() + "\n\n" +
			"### SQL 的特点\n\n" +
			"- **声明式**：你只需描述「要什么」，不需要告诉数据库「怎么做」\n" +
			"- **非过程式**：不需要写循环和条件分支来遍历数据\n" +
			"- **标准化**：SQL 是 ANSI/ISO 标准，跨数据库通用（但有方言差异）",
		Example: "-- 查询员工姓名和工资\nSELECT name, salary FROM employees LIMIT 5;",
	},

	// ==================== 第 3 课：关系模型与表结构（对照《数据库系统概念》第2章） ====================
	{
		ID:          "relational-model",
		Title:       "关系模型与表结构",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       3,
		Description: "理解关系模型的核心概念：表、行、列、键、关系（对照《数据库系统概念》第2章）",
		Content: "## 关系模型与表结构\n\n" +
			"关系模型由 E.F. Codd 于 1970 年提出，是关系型数据库的理论基础。其核心思想是：用 **表格** 来组织和存储数据。\n\n" +
			"### 关系模型的核心概念\n\n" +
			"| 概念 | 数学术语 | 说明 |\n|------|----------|------|\n" +
			"| 表 Table | 关系 Relation | 数据的二维结构 |\n" +
			"| 行 Row | 元组 Tuple | 一条完整的数据记录 |\n" +
			"| 列 Column | 属性 Attribute | 数据的某个维度 |\n" +
			"| 表结构 | 关系模式 Schema | 列的定义（名称+类型） |\n" +
			"| 域 Domain | 值域 | 某列允许的取值范围 |\n\n" +
			"### 示例：employees 表\n\n" +
			"| id | name | department | salary | hire_date |\n" +
			"|----|------|-----------|--------|----------|\n" +
			"| 1 | 张三 | 技术部 | 15000 | 2020-03-15 |\n" +
			"| 2 | 李四 | 技术部 | 18000 | 2019-08-20 |\n\n" +
			"- **id** 是主键，唯一标识每个员工\n" +
			"- **name, department, salary, hire_date** 是列（属性）\n" +
			"- 每一行代表一个员工的信息（元组）\n" +
			"- salary 列的域是正实数\n\n" +
			"### 键的概念\n\n" +
			"| 键类型 | 说明 | 示例 |\n|--------|------|------|\n" +
			"| 主键 Primary Key | 唯一标识行，非空 | employees.id |\n" +
			"| 外键 Foreign Key | 引用另一表的主键 | orders.customer_id |\n" +
			"| 候选键 Candidate Key | 能唯一标识行的列（可多选） | email, employee_code |\n" +
			"| 超键 Super Key | 包含候选键的任意列组合 | (id, name), (id, email) |\n" +
			"| 复合键 Composite Key | 多列组合作为主键 | (student_id, course_id) |\n\n" +
			"### 表与表之间的关系\n\n" +
			"**一对一**：一个用户对应一个个人档案\n" +
			"- 在任一方加外键加 UNIQUE\n\n" +
			"**一对多**（最常见）：一个部门有多个员工\n" +
			"- 在「多」方加外键\n\n" +
			"**多对多**：一个学生选多门课，一门课有多个学生\n" +
			"- 需要中间表（关联表）\n\n" +
			"### 关系模型的完整性规则\n\n" +
			"| 规则 | 说明 |\n|------|------|\n" +
			"| 实体完整性 | 主键不能为 NULL |\n" +
			"| 参照完整性 | 外键值必须引用已存在的主键值，或为 NULL |\n" +
			"| 用户定义完整性 | 业务规则约束（如工资 > 0） |\n\n" +
			"### 关系操作\n\n" +
			"关系模型定义了一组基本操作（关系代数）：\n" +
			"- **选择（Selection）**：按条件筛选行 → SQL 的 WHERE\n" +
			"- **投影（Projection）**：选取指定列 → SQL 的 SELECT 列\n" +
			"- **连接（Join）**：合并两个关系 → SQL 的 JOIN\n" +
			"- **并（Union）**：合并结果集 → SQL 的 UNION\n" +
			"- **差（Difference）**：结果集相减 → SQL 的 EXCEPT\n" +
			"- **笛卡尔积**：两表所有组合 → SQL 的 CROSS JOIN\n\n" +
			"### 关系型数据库的优势\n\n" +
			"- 数据结构清晰，易于理解（表格是最自然的数据表示）\n" +
			"- 支持复杂的查询（多表关联、聚合统计）\n" +
			"- 数据完整性有保障（约束、事务）\n" +
			"- 数据独立性：数据和程序分离\n" +
			"- 基于坚实的数学理论（集合论、谓词逻辑）",
		Example: "SELECT * FROM employees LIMIT 3;",
	},

	// ==================== 第 4 课：数据类型（对照《SQL必知必会》附录C + 《数据库系统概念》第2章） ====================
	{
		ID:          "data-types",
		Title:       "数据类型",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       4,
		Description: "掌握 SQLite 中常用的数据类型及选择原则（对照《SQL必知必会》附录C）",
		Content: "## 数据类型\n\n" +
			"每个列都需要指定数据类型，这决定了能存储什么样的数据。\n\n" +
			"### SQLite 存储类型\n\n" +
			"SQLite 采用动态类型系统，有 5 种基本存储类型：\n\n" +
			"| 类型 | 说明 | 示例 |\n|------|------|------|\n" +
			"| INTEGER | 整数（1, 2, 4, 或 8 字节） | 1, 100, -50 |\n" +
			"| REAL | 浮点数（8 字节 IEEE 754） | 3.14, 99.95 |\n" +
			"| TEXT | 文本字符串 | '张三', 'hello' |\n" +
			"| BLOB | 二进制数据（按输入原样存储） | 图片、文件内容 |\n" +
			"| NULL | 空值（未知或不存在） | NULL |\n\n" +
			"### 类型亲和性（Type Affinity）\n\n" +
			"SQLite 不像其他数据库那样严格强制类型，而是使用「亲和性」规则：\n\n" +
			"| 声明类型 | 亲和性 | 说明 |\n|----------|--------|------|\n" +
			"| INT, INTEGER | INTEGER | 整数优先 |\n" +
			"| CHAR, TEXT, CLOB | TEXT | 文本优先 |\n" +
			"| BLOB | BLOB | 原样存储 |\n" +
			"| REAL, FLOAT, DOUBLE | REAL | 浮点优先 |\n" +
			"| 其他 | NUMERIC | 自动判断 |\n\n" +
			"> 即使列声明为 INTEGER，SQLite 也允许存入文本，但建议遵循声明的类型。\n\n" +
			"### 其他数据库的常见类型（扩展知识）\n\n" +
			"| 类型 | MySQL | PostgreSQL | 说明 |\n|------|--------|------------|------|\n" +
			"| 整数 | INT, BIGINT, TINYINT | INTEGER, BIGINT, SMALLINT | 不同范围 |\n" +
			"| 定点数 | DECIMAL(10,2) | DECIMAL(10,2) | 精确小数 |\n" +
			"| 浮点 | FLOAT, DOUBLE | REAL, DOUBLE PRECISION | 近似小数 |\n" +
			"| 定长字符串 | CHAR(10) | CHAR(10) | 固定长度 |\n" +
			"| 变长字符串 | VARCHAR(255) | VARCHAR(255) | 可变长度 |\n" +
			"| 日期 | DATE, DATETIME | DATE, TIMESTAMP | 日期时间 |\n" +
			"| 布尔 | BOOLEAN(0/1) | BOOLEAN | 真假 |\n\n" +
			"### 如何选择数据类型\n\n" +
			"**年龄** -> INTEGER\n" +
			codeFence("sql") + "\nage INTEGER\n" + codeFenceEnd() + "\n\n" +
			"**工资** -> REAL（需要小数）\n" +
			codeFence("sql") + "\nsalary REAL\n" + codeFenceEnd() + "\n\n" +
			"**姓名** -> TEXT\n" +
			codeFence("sql") + "\nname TEXT\n" + codeFenceEnd() + "\n\n" +
			"**是否启用** -> INTEGER (0 表示否，1 表示是)\n" +
			codeFence("sql") + "\nis_active INTEGER DEFAULT 1\n" + codeFenceEnd() + "\n\n" +
			"**日期** -> TEXT (SQLite 没有专门的日期类型，用 TEXT 存储 'YYYY-MM-DD')\n" +
			codeFence("sql") + "\nhire_date TEXT  -- '2024-01-15'\n" + codeFenceEnd() + "\n\n" +
			"### 类型选择原则\n\n" +
			"- 能用整数就别用浮点（精确）\n" +
			"- 金额可以用整数存储分（如 9995 表示 99.95 元），或用 DECIMAL\n" +
			"- 文本长度不确定就用 TEXT\n" +
			"- 布尔值用 0/1 表示\n" +
			"- 日期统一格式 'YYYY-MM-DD' 或 'YYYY-MM-DD HH:MM:SS'\n" +
			"- 不要用浮点存储金额（会有精度问题）",
		Example: "SELECT id, name, salary, hire_date FROM employees LIMIT 3;",
	},

	// ==================== 第 5 课：检索数据 SELECT（对照《SQL必知必会》第2课） ====================
	{
		ID:          "select-basics",
		Title:       "检索数据（SELECT）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       5,
		Description: "学习使用 SELECT 检索单列、多列、所有列（对照《SQL必知必会》第2课）",
		Content: "## 检索数据（SELECT）\n\n" +
			"SELECT 语句是 SQL 中最基本也最常用的语句，用于从数据库表中检索数据。\n\n" +
			"### SELECT 语句的基本语法\n\n" +
			codeFence("sql") + "\nSELECT 列名1, 列名2, ... FROM 表名;\n" + codeFenceEnd() + "\n\n" +
			"### 检索单个列\n\n" +
			codeFence("sql") + "\nSELECT name FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"返回所有员工的姓名（一个列）。\n\n" +
			"### 检索多个列\n\n" +
			"列名之间用逗号分隔：\n" +
			codeFence("sql") + "\nSELECT name, salary, department FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 检索所有列\n\n" +
			"使用 `*` 表示查询所有列：\n" +
			codeFence("sql") + "\nSELECT * FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"> **注意**：除非确实需要所有列，否则不建议使用 `*`。检索不需要的列会降低查询性能。\n\n" +
			"### 检索不同的值（DISTINCT）\n\n" +
			"使用 DISTINCT 关键字去除重复值：\n" +
			codeFence("sql") + "\n-- 查询所有不同的部门\nSELECT DISTINCT department FROM employees;\n\n-- 多列去重\nSELECT DISTINCT department, salary FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"> DISTINCT 应用于所有指定的列，不是单个列。\n\n" +
			"### 限制结果（LIMIT）\n\n" +
			codeFence("sql") + "\n-- 只返回前 5 行\nSELECT * FROM employees LIMIT 5;\n\n-- 跳过前 3 行，返回接下来的 5 行（分页）\nSELECT * FROM employees LIMIT 5 OFFSET 3;\n" + codeFenceEnd() + "\n\n" +
			"### 使用注释\n\n" +
			"在 SQL 中添加注释，提高可读性：\n" +
			codeFence("sql") + "\n-- 单行注释\nSELECT name, salary FROM employees; -- 行尾注释\n\n/* 多行\n   注释 */\nSELECT * FROM departments;\n" + codeFenceEnd() + "\n\n" +
			"### 关键要点\n\n" +
			"- SELECT 后面跟要查询的列名，多个列名用逗号分隔\n" +
			"- FROM 后面跟表名\n" +
			"- SQL 语句以分号结尾\n" +
			"- SQL 关键字不区分大小写，但建议大写\n" +
			"- 尽量只查询需要的列，避免使用 `*`\n" +
			"- DISTINCT 去重，LIMIT 限制行数",
		Example: "SELECT name, salary, department FROM employees;",
	},

	// ==================== 第 6 课：排序检索数据（对照《SQL必知必会》第3课） ====================
	{
		ID:          "order-by",
		Title:       "排序检索数据（ORDER BY）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       6,
		Description: "学习使用 ORDER BY 对结果排序，支持多列排序和指定方向（对照《SQL必知必会》第3课）",
		Content: "## 排序检索数据（ORDER BY）\n\n" +
			"如果不明确规定排序顺序，则不应该假定检索出的数据的顺序有意义。使用 ORDER BY 子句可以对结果集排序。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nSELECT 列名 FROM 表名 ORDER BY 列名 [ASC|DESC];\n" + codeFenceEnd() + "\n\n" +
			"### 按单列排序\n\n" +
			"按工资排序（默认升序）：\n" +
			codeFence("sql") + "\nSELECT name, salary FROM employees ORDER BY salary;\n" + codeFenceEnd() + "\n\n" +
			"### 指定排序方向\n\n" +
			"- **ASC**：升序（默认，从小到大）\n" +
			"- **DESC**：降序（从大到小）\n\n" +
			codeFence("sql") + "\n-- 按工资降序排列\nSELECT name, salary FROM employees ORDER BY salary DESC;\n" + codeFenceEnd() + "\n\n" +
			"### 按多个列排序\n\n" +
			"可以按多列排序，优先级从左到右：\n" +
			codeFence("sql") + "\n-- 先按部门升序，同一部门内按工资降序\nSELECT name, department, salary\nFROM employees\nORDER BY department ASC, salary DESC;\n" + codeFenceEnd() + "\n\n" +
			"### 按列位置排序\n\n" +
			"可以用列在 SELECT 列表中的位置（序号）代替列名：\n" +
			codeFence("sql") + "\n-- 用位置序号排序（2 表示第二列 salary）\nSELECT name, salary FROM employees ORDER BY 2 DESC;\n" + codeFenceEnd() + "\n\n" +
			"> 这种写法不推荐在生产环境使用，因为列顺序变化会导致排序变化。\n\n" +
			"### 排序非检索列\n\n" +
			"可以用没有在 SELECT 中出现的列来排序：\n" +
			codeFence("sql") + "\nSELECT name FROM employees ORDER BY hire_date DESC;\n" + codeFenceEnd() + "\n\n" +
			"### NULL 值的排序\n\n" +
			"在 SQLite 中，NULL 值排在最前面（ASC 时）或最后面（DESC 时）。\n\n" +
			"### 重要规则\n\n" +
			"- ORDER BY 必须是 SELECT 语句中**最后一条**子句\n" +
			"- 如果不指定 ASC/DESC，默认是 ASC\n" +
			"- 多列排序时，每列可以单独指定方向\n" +
			"- 可以混合使用列名和位置序号",
		Example: "SELECT name, department, salary FROM employees ORDER BY department ASC, salary DESC;",
	},

	// ==================== 第 7 课：过滤数据（对照《SQL必知必会》第4课） ====================
	{
		ID:          "where-clause",
		Title:       "过滤数据（WHERE）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       7,
		Description: "学习使用 WHERE 子句过滤数据，掌握比较运算符（对照《SQL必知必会》第4课）",
		Content: "## 过滤数据（WHERE）\n\n" +
			"数据库表通常包含大量数据，很少需要检索所有行。WHERE 子句用于过滤记录，只返回满足条件的行。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nSELECT 列名 FROM 表名 WHERE 条件;\n" + codeFenceEnd() + "\n\n" +
			"> WHERE 子句的位置：在 FROM 之后、ORDER BY 之前。\n\n" +
			"### 比较运算符\n\n" +
			"| 运算符 | 描述 | 示例 |\n|--------|------|------|\n" +
			"| = | 等于 | department = '技术部' |\n" +
			"| != 或 <> | 不等于 | department <> '技术部' |\n" +
			"| > | 大于 | salary > 15000 |\n" +
			"| < | 小于 | salary < 10000 |\n" +
			"| >= | 大于等于 | salary >= 15000 |\n" +
			"| <= | 小于等于 | salary <= 10000 |\n" +
			"| BETWEEN | 在两个值之间 | salary BETWEEN 10000 AND 20000 |\n" +
			"| IS NULL | 为 NULL | email IS NULL |\n" +
			"| IS NOT NULL | 不为 NULL | email IS NOT NULL |\n\n" +
			"### 示例\n\n" +
			"查询工资大于 15000 的员工：\n" +
			codeFence("sql") + "\nSELECT * FROM employees WHERE salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"查询技术部且工资大于 15000 的员工：\n" +
			codeFence("sql") + "\nSELECT * FROM employees\nWHERE department = '技术部' AND salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"### WHERE 与 ORDER BY 配合\n\n" +
			codeFence("sql") + "\nSELECT name, salary FROM employees\nWHERE salary > 12000\nORDER BY salary DESC;\n" + codeFenceEnd() + "\n\n" +
			"### 注意事项\n\n" +
			"- 字符串比较需要用单引号包裹：`department = '技术部'`\n" +
			"- 数字比较不需要引号：`salary > 15000`\n" +
			"- NULL 不能用 = 或 != 判断，必须用 IS NULL 或 IS NOT NULL\n" +
			"- WHERE 在分组前过滤行（HAVING 在分组后过滤）",
		Example: "SELECT name, department, salary FROM employees WHERE salary > 15000 AND department = '技术部';",
	},

	// ==================== 第 8 课：高级数据过滤（对照《SQL必知必会》第5课） ====================
	{
		ID:          "advanced-filtering",
		Title:       "高级数据过滤（AND/OR/IN/NOT）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       8,
		Description: "学习组合 WHERE 子句，掌握 AND/OR/IN/NOT 操作符（对照《SQL必知必会》第5课）",
		Content: "## 高级数据过滤（AND/OR/IN/NOT）\n\n" +
			"### 组合 WHERE 子句\n\n" +
			"使用 AND 和 OR 操作符将多个条件组合在一起。\n\n" +
			"#### AND 操作符\n\n" +
			"要求所有条件都满足：\n" +
			codeFence("sql") + "\n-- 技术部且工资大于 15000\nSELECT * FROM employees\nWHERE department = '技术部' AND salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"#### OR 操作符\n\n" +
			"满足任一条件即可：\n" +
			codeFence("sql") + "\n-- 技术部或市场部\nSELECT * FROM employees\nWHERE department = '技术部' OR department = '市场部';\n" + codeFenceEnd() + "\n\n" +
			"### AND 与 OR 的优先级\n\n" +
			"**AND 的优先级高于 OR**。这意味着：\n" +
			codeFence("sql") + "\n-- 这两个查询含义不同！\n\n-- 查询1：技术部中工资>15000的，或市场部的所有人\nSELECT * FROM employees\nWHERE department = '技术部' AND salary > 15000\nOR department = '市场部';\n\n-- 查询2：技术部或市场部中，工资>15000的\nSELECT * FROM employees\nWHERE (department = '技术部' OR department = '市场部')\nAND salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"> **强烈建议用括号明确优先级**，避免歧义。\n\n" +
			"### IN 操作符\n\n" +
			"IN 用于指定一个值列表，匹配列表中的任意值：\n" +
			codeFence("sql") + "\n-- 等价于多个 OR\nSELECT * FROM employees\nWHERE department IN ('技术部', '市场部', '销售部');\n" + codeFenceEnd() + "\n\n" +
			"IN 的优点：\n" +
			"- 语法更简洁清晰\n" +
			"- 计算顺序更容易管理（优于 OR）\n" +
			"- 比 OR 执行更快（某些 DBMS 优化）\n" +
			"- 可以包含其他 SELECT 语句（子查询）\n\n" +
			"### NOT 操作符\n\n" +
			"NOT 用于否定条件：\n" +
			codeFence("sql") + "\n-- 不是技术部的员工\nSELECT * FROM employees\nWHERE NOT department = '技术部';\n\n-- 等价于\nSELECT * FROM employees\nWHERE department != '技术部';\n\n-- NOT 与 IN 配合\nSELECT * FROM employees\nWHERE department NOT IN ('技术部', '市场部');\n" + codeFenceEnd() + "\n\n" +
			"### 运算符优先级（完整）\n\n" +
			"```\n" +
			"1. 括号 ()\n" +
			"2. 比较运算符 (=, !=, >, <, ...)\n" +
			"3. IS, IN, LIKE, BETWEEN\n" +
			"4. NOT\n" +
			"5. AND\n" +
			"6. OR (最低)\n" +
			"```\n\n" +
			"> 多用括号明确优先级，永远不要依赖默认优先级。\n\n" +
			"### BETWEEN 运算符\n\n" +
			"判断值是否在范围内（包含边界）：\n" +
			codeFence("sql") + "\nSELECT * FROM employees WHERE salary BETWEEN 10000 AND 20000;\n-- 等价于\nSELECT * FROM employees WHERE salary >= 10000 AND salary <= 20000;\n" + codeFenceEnd(),
		Example: "SELECT name, department, salary FROM employees WHERE department IN ('技术部', '市场部') AND salary BETWEEN 12000 AND 20000;",
	},

	// ==================== 第 9 课：用通配符过滤（对照《SQL必知必会》第6课） ====================
	{
		ID:          "like-pattern",
		Title:       "用通配符过滤（LIKE）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       9,
		Description: "学习使用 LIKE 和通配符进行模糊查询（对照《SQL必知必会》第6课）",
		Content: "## 用通配符过滤（LIKE）\n\n" +
			"前面介绍的所有操作符都是针对已知值过滤的。但有时我们需要匹配未知值——比如「以张开头的姓名」「包含 tech 的邮箱」。这时就需要通配符。\n\n" +
			"### LIKE 操作符\n\n" +
			"LIKE 用于在 WHERE 子句中进行模式匹配。\n\n" +
			"### 通配符\n\n" +
			"| 通配符 | 描述 | 示例 |\n|--------|------|------|\n" +
			"| % | 匹配零个或多个字符 | '张%' 匹配「张」「张三」「张三四」 |\n" +
			"| _ | 匹配单个字符 | '_三' 匹配「张三」「李三」但不匹配「三」 |\n\n" +
			"### 百分号（%）通配符\n\n" +
			"最常用的通配符，匹配任意数量的字符。\n\n" +
			codeFence("sql") + "\n-- 以 @company.com 结尾的邮箱\nSELECT * FROM employees WHERE email LIKE '%@company.com';\n\n-- 以「张」开头的姓名\nSELECT * FROM employees WHERE name LIKE '张%';\n\n-- 包含「技术」的部门\nSELECT * FROM employees WHERE department LIKE '%技术%';\n" + codeFenceEnd() + "\n\n" +
			"> `%` 可以匹配零个字符。`'张%'` 可以匹配「张」。\n\n" +
			"### 下划线（_）通配符\n\n" +
			"只匹配单个字符：\n" +
			codeFence("sql") + "\n-- 第二个字是「三」的姓名\nSELECT * FROM employees WHERE name LIKE '_三%';\n-- 匹配「张三」「李三四」但不匹配「三」\n" + codeFenceEnd() + "\n\n" +
			"### 通配符的位置\n\n" +
			"| 模式 | 匹配 |\n|------|------|\n" +
			"| 'abc%' | 以 abc 开头 |\n" +
			"| '%abc' | 以 abc 结尾 |\n" +
			"| '%abc%' | 包含 abc |\n" +
			"| 'a%c' | 以 a 开头以 c 结尾 |\n" +
			"| '_bc' | 第二三个字符是 bc |\n\n" +
			"### NOT LIKE\n\n" +
			codeFence("sql") + "\nSELECT * FROM employees WHERE department NOT LIKE '%部';\n" + codeFenceEnd() + "\n\n" +
			"### 使用通配符的技巧\n\n" +
			"- **不要过度使用通配符**：通配符搜索比其他搜索慢\n" +
			"- **不要把通配符放在开头**：`'%abc'` 比 `'abc%'` 慢得多（无法利用索引）\n" +
			"- **注意大小写**：SQLite 默认 LIKE 不区分大小写（ASCII）\n" +
			"- **注意 NULL**：LIKE 不能匹配 NULL\n\n" +
			"### LIKE 与 = 的区别\n\n" +
			"| 特性 | = | LIKE |\n|------|------|------|\n" +
			"| 精确匹配 | 是 | 否（支持通配符） |\n" +
			"| 性能 | 快 | 较慢 |\n" +
			"| 用途 | 知道确切值 | 只知道模式 |\n\n" +
			"> 如果不需要通配符，就用 `=` 而不是 LIKE。",
		Example: "SELECT name, email FROM employees WHERE email LIKE '%@company.com';",
	},

	// ==================== 第 10 课：NULL 值处理（对照《SQL必知必会》第4课扩展 + 《数据库系统概念》） ====================
	{
		ID:          "null-concept",
		Title:       "NULL 值处理",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       10,
		Description: "深入理解 NULL 的含义、判断方法、运算陷阱和聚合行为",
		Content: "## NULL 值处理\n\n" +
			"NULL 是数据库中一个特殊值，表示 **未知** 或 **不存在**。正确处理 NULL 是 SQL 编程的关键技能。\n\n" +
			"### NULL 不等于空字符串\n\n" +
			"| 值 | 含义 | 判断方式 |\n|------|------|----------|\n" +
			"| NULL | 未知/没有值 | IS NULL |\n" +
			"| '' | 空字符串（有值，但是空的） | = '' |\n" +
			"| 0 | 数字零（有值） | = 0 |\n\n" +
			"### 判断 NULL\n\n" +
			"不能用 = 或 != 判断 NULL，必须用 IS NULL 或 IS NOT NULL：\n\n" +
			codeFence("sql") + "\n-- 正确写法\nSELECT * FROM employees WHERE email IS NULL;\nSELECT * FROM employees WHERE email IS NOT NULL;\n\n-- 错误写法（查不到结果）\nSELECT * FROM employees WHERE email = NULL;\n" + codeFenceEnd() + "\n\n" +
			"> 为什么 `email = NULL` 查不到？因为 NULL 表示「未知」，未知 = 未知 的结果也是「未知」（不是 true）。\n\n" +
			"### COALESCE 函数\n\n" +
			"COALESCE 返回第一个非 NULL 的值，常用于提供默认值：\n\n" +
			codeFence("sql") + "\nSELECT name, COALESCE(email, '无邮箱') AS 邮箱 FROM employees;\n\n-- 多级回退\nSELECT COALESCE(phone, mobile, '无联系方式') AS 联系方式 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### NULLIF 函数\n\n" +
			"NULLIF(a, b)：如果 a = b 则返回 NULL，否则返回 a。常用于避免除零错误：\n" +
			codeFence("sql") + "\n-- 避免除以 0\nSELECT salary / NULLIF(department_count, 0) AS avg_salary FROM dept_stats;\n" + codeFenceEnd() + "\n\n" +
			"### NULL 的运算陷阱\n\n" +
			"NULL 参与任何运算结果都是 NULL：\n" +
			codeFence("sql") + "\nNULL + 100 = NULL\nNULL > 100 = NULL  -- 不是 false！\nNULL || 'abc' = NULL\nNULL = NULL = NULL  -- 不是 true！\n" + codeFenceEnd() + "\n\n" +
			"### 聚合函数中的 NULL\n\n" +
			"| 函数 | 对 NULL 的处理 |\n|------|----------------|\n" +
			"| COUNT(*) | 统计所有行（包括含 NULL 的行） |\n" +
			"| COUNT(列名) | 只统计该列非 NULL 的行 |\n" +
			"| AVG, SUM | 自动忽略 NULL |\n" +
			"| MAX, MIN | 自动忽略 NULL |\n\n" +
			codeFence("sql") + "\nSELECT\n  COUNT(*) AS 总行数,\n  COUNT(email) AS 有邮箱人数,\n  AVG(salary) AS 平均工资\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"> 这就是为什么 `COUNT(*)` 和 `COUNT(列名)` 结果可能不同。\n\n" +
			"### 设计建议\n\n" +
			"- 必须有值的列加 NOT NULL 约束\n" +
			"- 可选的字段允许 NULL\n" +
			"- 避免列同时有 NULL 和空字符串，统一用一种\n" +
			"- 在查询中用 COALESCE 处理可能的 NULL\n" +
			"- 对含 NULL 的列做聚合时注意 COUNT 的区别",
		Example: "SELECT name, COALESCE(department, '未分配') AS 部门 FROM employees LIMIT 5;",
	},

	// ==================== 第 11 课：创建计算字段（对照《SQL必知必会》第7课） ====================
	{
		ID:          "alias-and-formatting",
		Title:       "创建计算字段",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       11,
		Description: "学习创建计算字段、拼接字段、算术计算和别名（对照《SQL必知必会》第7课）",
		Content: "## 创建计算字段\n\n" +
			"存储在数据库表中的数据往往不是应用程序需要的直接格式。计算字段允许在 SELECT 语句中实时转换数据。\n\n" +
			"### 列别名（AS）\n\n" +
			"用 AS 给结果列起一个更友好的名字：\n" +
			codeFence("sql") + "\nSELECT name AS 姓名, salary AS 月薪 FROM employees;\n\n-- AS 可以省略\nSELECT name 姓名, salary 月薪 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 算术计算\n\n" +
			"在 SELECT 中进行算术运算：\n" +
			codeFence("sql") + "\nSELECT name, salary, salary * 12 AS 年薪, salary / 30 AS 日薪\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"支持的算术运算符：\n" +
			"| 运算符 | 说明 | 示例 |\n|------|------|------|\n" +
			"| + | 加 | salary + 1000 |\n" +
			"| - | 减 | salary - 1000 |\n" +
			"| * | 乘 | salary * 1.1 |\n" +
			"| / | 除 | salary / 12 |\n" +
			"| % | 取余 | salary % 1000 |\n\n" +
			"### 字符串拼接\n\n" +
			"用 `||` 拼接字符串：\n" +
			codeFence("sql") + "\nSELECT name || ' (' || department || ')' AS 员工信息\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 四舍五入\n\n" +
			codeFence("sql") + "\nSELECT name, ROUND(salary / 30, 2) AS 日薪 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 条件计算\n\n" +
			"配合 CASE WHEN 实现条件格式化：\n" +
			codeFence("sql") + "\nSELECT name ||\n  CASE WHEN salary > 15000 THEN ' (高薪)'\n       ELSE ' (普通)'\n  END AS 信息\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 表别名\n\n" +
			"在多表查询时给表起简短的别名：\n" +
			codeFence("sql") + "\nSELECT e.name, e.salary, d.location\nFROM employees e\nJOIN departments d ON e.department = d.name;\n" + codeFenceEnd() + "\n\n" +
			"- e 是 employees 的别名\n" +
			"- d 是 departments 的别名\n" +
			"- 用 `e.name` 代替 `employees.name`，更简洁\n\n" +
			"### 计算字段的应用场景\n\n" +
			"- 格式化输出（拼接姓名和部门）\n" +
			"- 计算派生值（年薪 = 月薪 × 12）\n" +
			"- 类型转换（CAST）\n" +
			"- 条件显示（CASE WHEN）\n" +
			"- 数据脱敏（只显示手机号后四位）",
		Example: "SELECT name AS 姓名, salary AS 月薪, salary * 12 AS 年薪 FROM employees LIMIT 5;",
	},

	// ==================== 第 12 课：使用函数处理数据（对照《SQL必知必会》第8课） ====================
	{
		ID:          "sql-functions",
		Title:       "使用函数处理数据",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       12,
		Description: "掌握 SQL 常用函数：文本、数值、日期、转换函数（对照《SQL必知必会》第8课）",
		Content: "## 使用函数处理数据\n\n" +
			"SQL 提供了丰富的内置函数来处理数据。\n\n" +
			"> **注意**：不同 DBMS 的函数名称和语法可能不同，移植 SQL 时需注意。\n\n" +
			"### 文本函数\n\n" +
			"| 函数 | 描述 | 示例 |\n|------|------|------|\n" +
			"| UPPER(s) | 转大写 | UPPER('abc') → 'ABC' |\n" +
			"| LOWER(s) | 转小写 | LOWER('ABC') → 'abc' |\n" +
			"| LENGTH(s) | 字符串长度 | LENGTH('hello') → 5 |\n" +
			"| SUBSTR(s, start, len) | 截取子串 | SUBSTR('hello', 2, 3) → 'ell' |\n" +
			"| TRIM(s) | 去除首尾空格 | TRIM('  hi  ') → 'hi' |\n" +
			"| LTRIM(s) | 去除左侧空格 | LTRIM('  hi') → 'hi' |\n" +
			"| RTRIM(s) | 去除右侧空格 | RTRIM('hi  ') → 'hi' |\n" +
			"| REPLACE(s, old, new) | 替换 | REPLACE('a-b', '-', '_') → 'a_b' |\n" +
			"| INSTR(s, sub) | 查找子串位置 | INSTR('hello', 'll') → 3 |\n" +
			"| COALESCE(a, b) | 返回第一个非 NULL | COALESCE(NULL, 'x') → 'x' |\n\n" +
			codeFence("sql") + "\n-- 将部门名转为大写\nSELECT name, UPPER(department) AS 部门 FROM employees;\n\n-- 截取邮箱用户名（@ 前部分）\nSELECT name, SUBSTR(email, 1, INSTR(email, '@') - 1) AS 用户名\nFROM employees WHERE email IS NOT NULL;\n" + codeFenceEnd() + "\n\n" +
			"### 数值函数\n\n" +
			"| 函数 | 描述 | 示例 |\n|------|------|------|\n" +
			"| ROUND(n, d) | 四舍五入到 d 位小数 | ROUND(3.1415, 2) → 3.14 |\n" +
			"| ABS(n) | 绝对值 | ABS(-5) → 5 |\n" +
			"| CAST(n AS type) | 类型转换 | CAST(3.9 AS INTEGER) → 3 |\n" +
			"| MAX(a, b) | 较大值 | MAX(3, 5) → 5 |\n" +
			"| MIN(a, b) | 较小值 | MIN(3, 5) → 3 |\n" +
			"| RANDOM() | 随机数 | RANDOM() → 随机整数 |\n\n" +
			codeFence("sql") + "\n-- 工资四舍五入到百位\nSELECT name, ROUND(salary, -2) AS 薪资近似 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 日期和时间函数\n\n" +
			"| 函数 | 描述 | 示例 |\n|------|------|------|\n" +
			"| datetime('now') | 当前日期时间 | datetime('now') → '2024-01-15 10:30:00' |\n" +
			"| date('now') | 当前日期 | date('now') → '2024-01-15' |\n" +
			"| time('now') | 当前时间 | time('now') → '10:30:00' |\n" +
			"| strftime(fmt, dt) | 格式化日期 | strftime('%Y', '2024-01-15') → '2024' |\n" +
			"| julianday(dt) | 儒略日（天数） | 用于日期计算 |\n\n" +
			codeFence("sql") + "\n-- 提取入职年份\nSELECT name, SUBSTR(hire_date, 1, 4) AS 入职年份 FROM employees;\n\n-- 当前时间\nSELECT datetime('now') AS 当前时间;\n\n-- 计算入职天数\nSELECT name, CAST(julianday('now') - julianday(hire_date) AS INTEGER) AS 入职天数\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 类型转换函数\n\n" +
			codeFence("sql") + "\n-- CAST 转换\nSELECT CAST(salary AS INTEGER) AS 薪资整数 FROM employees;\nSELECT CAST('123' AS INTEGER) + 456;  -- 579\n" + codeFenceEnd() + "\n\n" +
			"### 函数使用建议\n\n" +
			"- 函数会影响性能，大数据量时谨慎使用\n" +
			"- 在 WHERE 中对列使用函数会导致索引失效\n" +
			"- 不同数据库函数语法有差异，移植时注意\n" +
			"- 优先用 SQL 函数而不是在应用层处理数据",
		Example: "SELECT name, UPPER(department) AS 部门大写, LENGTH(name) AS 姓名长度, SUBSTR(hire_date, 1, 4) AS 入职年份 FROM employees;",
	},

	// ==================== 第 13 课：汇总数据（对照《SQL必知必会》第9课） ====================
	{
		ID:          "aggregate-functions",
		Title:       "汇总数据（聚合函数）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       13,
		Description: "学习使用 COUNT、SUM、AVG、MAX、MIN 聚合函数汇总数据（对照《SQL必知必会》第9课）",
		Content: "## 汇总数据（聚合函数）\n\n" +
			"聚合函数对一组值进行计算，返回一个汇总值。它们是数据分析的基础工具。\n\n" +
			"### 常用聚合函数\n\n" +
			"| 函数 | 描述 | 返回类型 |\n|------|------|----------|\n" +
			"| COUNT() | 计数 | 整数 |\n" +
			"| SUM() | 求和 | 数值 |\n" +
			"| AVG() | 平均值 | 数值 |\n" +
			"| MAX() | 最大值 | 同列类型 |\n" +
			"| MIN() | 最小值 | 同列类型 |\n\n" +
			"### COUNT 函数\n\n" +
			codeFence("sql") + "\n-- 统计员工总数\nSELECT COUNT(*) FROM employees;\n\n-- 统计有邮箱的员工数（忽略 NULL）\nSELECT COUNT(email) FROM employees;\n\n-- 统计不同部门的数量\nSELECT COUNT(DISTINCT department) FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### AVG 函数\n\n" +
			codeFence("sql") + "\n-- 计算平均工资\nSELECT AVG(salary) FROM employees;\n\n-- 给结果起别名\nSELECT AVG(salary) AS 平均工资 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"> AVG 只计算非 NULL 值。如果列中有 NULL，AVG 会忽略它们。\n\n" +
			"### SUM 函数\n\n" +
			codeFence("sql") + "\n-- 计算工资总和\nSELECT SUM(salary) AS 工资总额 FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### MAX 和 MIN 函数\n\n" +
			codeFence("sql") + "\n-- 查询最高和最低工资\nSELECT MAX(salary) AS 最高工资, MIN(salary) AS 最低工资\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"MAX 和 MIN 不仅适用于数值，也适用于文本和日期：\n" +
			codeFence("sql") + "\n-- 最晚入职的员工\nSELECT MAX(hire_date) FROM employees;\n\n-- 字母序最大的姓名\nSELECT MAX(name) FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 组合聚合函数\n\n" +
			"可以在一个 SELECT 中使用多个聚合函数：\n" +
			codeFence("sql") + "\nSELECT\n  COUNT(*) AS 总人数,\n  AVG(salary) AS 平均工资,\n  MAX(salary) AS 最高工资,\n  MIN(salary) AS 最低工资,\n  SUM(salary) AS 工资总额\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### 聚合函数与 NULL\n\n" +
			"| 函数 | 对 NULL 的处理 |\n|------|----------------|\n" +
			"| COUNT(*) | 统计所有行（含 NULL） |\n" +
			"| COUNT(列名) | 忽略 NULL |\n" +
			"| COUNT(DISTINCT 列名) | 忽略 NULL，去重计数 |\n" +
			"| AVG / SUM | 忽略 NULL |\n" +
			"| MAX / MIN | 忽略 NULL |\n\n" +
			"### 聚合不同值（DISTINCT）\n\n" +
			codeFence("sql") + "\n-- 计算不同工资值的平均（去重后）\nSELECT AVG(DISTINCT salary) FROM employees;\n" + codeFenceEnd() + "\n\n" +
			"> DISTINCT 只能用于 COUNT、AVG、SUM 等数值聚合，不能用于 MAX、MIN（因为结果不变）。",
		Example: "SELECT COUNT(*) AS 总人数, AVG(salary) AS 平均工资, MAX(salary) AS 最高工资, MIN(salary) AS 最低工资 FROM employees;",
	},

	// ==================== 第 14 课：分组数据（对照《SQL必知必会》第10课） ====================
	{
		ID:          "group-by",
		Title:       "分组数据（GROUP BY）",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       14,
		Description: "学习使用 GROUP BY 分组和 HAVING 过滤分组（对照《SQL必知必会》第10课）",
		Content: "## 分组数据（GROUP BY）\n\n" +
			"聚合函数是对整个结果集的汇总。但有时我们需要对每个分组分别汇总——比如统计每个部门的人数。这就需要 GROUP BY。\n\n" +
			"### 创建分组\n\n" +
			codeFence("sql") + "\n-- 按部门统计人数和平均工资\nSELECT department, COUNT(*) AS 人数, AVG(salary) AS 平均工资\nFROM employees\nGROUP BY department;\n" + codeFenceEnd() + "\n\n" +
			"GROUP BY 将数据按指定列的值分组，每个分组应用聚合函数。\n\n" +
			"### 多列分组\n\n" +
			codeFence("sql") + "\n-- 按部门和性别统计学生人数\nSELECT major AS 专业, gender AS 性别, COUNT(*) AS 人数\nFROM students\nGROUP BY major, gender;\n" + codeFenceEnd() + "\n\n" +
			"### 过滤分组（HAVING）\n\n" +
			"WHERE 在分组前过滤行，HAVING 在分组后过滤组：\n" +
			codeFence("sql") + "\n-- 只显示人数超过 3 人的部门\nSELECT department, COUNT(*) AS 人数\nFROM employees\nGROUP BY department\nHAVING COUNT(*) > 3;\n" + codeFenceEnd() + "\n\n" +
			"### WHERE vs HAVING\n\n" +
			"| 特性 | WHERE | HAVING |\n|------|-------|--------|\n" +
			"| 过滤对象 | 行 | 分组 |\n" +
			"| 执行时机 | 分组前 | 分组后 |\n" +
			"| 能否用聚合 | 不能 | 能 |\n" +
			"| 能否用列别名 | 不能 | 能（某些 DBMS） |\n\n" +
			codeFence("sql") + "\n-- WHERE 和 HAVING 同时使用\nSELECT department, COUNT(*) AS 人数, AVG(salary) AS 平均工资\nFROM employees\nWHERE salary > 10000        -- 先过滤行（只看工资>10000的）\nGROUP BY department           -- 再分组\nHAVING COUNT(*) > 2;          -- 最后过滤组\n" + codeFenceEnd() + "\n\n" +
			"### 分组和排序\n\n" +
			"GROUP BY 不保证结果的顺序。需要排序时加 ORDER BY：\n" +
			codeFence("sql") + "\nSELECT department, COUNT(*) AS 人数\nFROM employees\nGROUP BY department\nORDER BY 人数 DESC;\n" + codeFenceEnd() + "\n\n" +
			"### SELECT 子句顺序\n\n" +
			"完整的 SELECT 语句子句顺序：\n\n" +
			"```\n" +
			"SELECT   → 要返回的列或表达式\n" +
			"FROM     → 数据来源\n" +
			"WHERE    → 行级过滤\n" +
			"GROUP BY → 分组\n" +
			"HAVING   → 组级过滤\n" +
			"ORDER BY → 排序\n" +
			"LIMIT    → 限制行数\n" +
			"```\n\n" +
			"### GROUP BY 的规则\n\n" +
			"- GROUP BY 可以包含任意数量的列\n" +
			"- 如果 SELECT 中有聚合函数和非聚合列，非聚合列必须出现在 GROUP BY 中\n" +
			"- GROUP BY 中不能使用列别名（但可以使用列位置序号）\n" +
			"- 如果分组列中有 NULL，NULL 将作为一个单独的分组\n\n" +
			codeFence("sql") + "\n-- 错误：name 不在 GROUP BY 中\nSELECT name, department, COUNT(*) FROM employees GROUP BY department;\n\n-- 正确：非聚合列都在 GROUP BY 中\nSELECT department, COUNT(*) FROM employees GROUP BY department;\n" + codeFenceEnd(),
		Example: "SELECT department, COUNT(*) AS 人数, AVG(salary) AS 平均工资 FROM employees GROUP BY department HAVING COUNT(*) > 2 ORDER BY 人数 DESC;",
	},

	// ==================== 第 15 课：ER 建模与数据库设计入门（对照《数据库系统概念》第6-7章） ====================
	{
		ID:          "er-modeling",
		Title:       "ER 建模基础",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       15,
		Description: "理解实体关系模型（ER模型），学会从需求到表结构的设计方法（对照《数据库系统概念》第6-7章）",
		Content: "## ER 建模基础\n\n" +
			"实体关系模型（Entity-Relationship Model）是数据库设计的核心工具，用于描述现实世界中的数据及其关系。\n\n" +
			"### ER 模型的三个核心概念\n\n" +
			"| 概念 | 说明 | 图形符号 |\n|------|------|----------|\n" +
			"| 实体 Entity | 现实世界中可区分的对象 | 矩形 |\n" +
			"| 属性 Attribute | 实体的特征 | 椭圆 |\n" +
			"| 关系 Relationship | 实体之间的关联 | 菱形 |\n\n" +
			"### 实体（Entity）\n\n" +
			"实体是现实世界中可独立存在并被唯一标识的对象。\n\n" +
			"**示例**：在一个学校系统中：\n" +
			"- 学生（实体）\n" +
			"- 课程（实体）\n" +
			"- 教师（实体）\n" +
			"- 班级（实体）\n\n" +
			"### 属性（Attribute）\n\n" +
			"属性是实体的特征。每个属性有一个值域（Domain）。\n\n" +
			"| 实体 | 属性 | 值域 |\n" +
			"|------|------|------|\n" +
			"| 学生 | 学号 | 字符串（唯一） |\n" +
			"| 学生 | 姓名 | 字符串 |\n" +
			"| 学生 | 年龄 | 整数（0-150） |\n" +
			"| 课程 | 课程号 | 字符串（唯一） |\n" +
			"| 课程 | 学分 | 整数（1-6） |\n\n" +
			"**键属性**：能唯一标识实体的属性，对应主键。\n\n" +
			"### 关系（Relationship）\n\n" +
			"关系描述实体之间的关联。\n\n" +
			"**示例**：学生「选课」课程\n" +
			"- 学生和课程是实体\n" +
			"- 「选课」是关系\n" +
			"- 「成绩」是关系的属性\n\n" +
			"### 关系的基数（Cardinality）\n\n" +
			"| 类型 | 说明 | 示例 |\n|------|------|------|\n" +
			"| 一对一 (1:1) | 一个 A 对应一个 B | 用户 ↔ 个人档案 |\n" +
			"| 一对多 (1:N) | 一个 A 对应多个 B | 部门 → 员工 |\n" +
			"| 多对多 (M:N) | 多个 A 对应多个 B | 学生 ↔ 课程 |\n\n" +
			"### 从 ER 模型到表结构\n\n" +
			"ER 模型到关系模型的转换规则：\n\n" +
			"**规则1：实体 → 表**\n" +
			"- 每个实体转换为一个表\n" +
			"- 实体的属性变为表的列\n" +
			"- 键属性变为主键\n\n" +
			"**规则2：一对一关系 → 外键 + UNIQUE**\n" +
			codeFence("sql") + "\n-- 用户 ↔ 个人档案（1:1）\nCREATE TABLE users (\n  id INTEGER PRIMARY KEY,\n  name TEXT\n);\nCREATE TABLE user_profiles (\n  id INTEGER PRIMARY KEY,\n  user_id INTEGER UNIQUE,  -- 外键 + UNIQUE = 1:1\n  address TEXT,\n  FOREIGN KEY (user_id) REFERENCES users(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"**规则3：一对多关系 → 在「多」方加外键**\n" +
			codeFence("sql") + "\n-- 部门 → 员工（1:N）\nCREATE TABLE departments (\n  id INTEGER PRIMARY KEY,\n  name TEXT\n);\nCREATE TABLE employees (\n  id INTEGER PRIMARY KEY,\n  name TEXT,\n  department_id INTEGER,  -- 外键在「多」方\n  FOREIGN KEY (department_id) REFERENCES departments(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"**规则4：多对多关系 → 中间表**\n" +
			codeFence("sql") + "\n-- 学生 ↔ 课程（M:N）\nCREATE TABLE students (\n  id INTEGER PRIMARY KEY,\n  name TEXT\n);\nCREATE TABLE courses (\n  id INTEGER PRIMARY KEY,\n  name TEXT\n);\n-- 中间表\nCREATE TABLE enrollments (\n  student_id INTEGER,\n  course_id INTEGER,\n  score REAL,\n  PRIMARY KEY (student_id, course_id),\n  FOREIGN KEY (student_id) REFERENCES students(id),\n  FOREIGN KEY (course_id) REFERENCES courses(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"### ER 建模实战：在线书店\n\n" +
			"**需求**：设计一个在线书店的数据库\n\n" +
			"**步骤1：识别实体**\n" +
			"- 图书（Book）\n" +
			"- 顾客（Customer）\n" +
			"- 订单（Order）\n\n" +
			"**步骤2：识别属性**\n" +
			"- 图书：ISBN、书名、作者、价格\n" +
			"- 顾客：姓名、邮箱、电话、地址\n" +
			"- 订单：订单号、日期、状态\n\n" +
			"**步骤3：识别关系**\n" +
			"- 一个顾客可以有多个订单（1:N）\n" +
			"- 一个订单可以包含多本图书（M:N）\n\n" +
			"**步骤4：转换为表结构**\n" +
			"- customers 表\n" +
			"- books 表\n" +
			"- orders 表（含 customer_id 外键）\n" +
			"- order_items 表（中间表，含 order_id 和 book_id 外键）\n\n" +
			"### 设计流程总结\n\n" +
			"```\n" +
			"1. 需求分析 → 识别实体和关系\n" +
			"2. ER 建模 → 画 ER 图\n" +
			"3. 转换规则 → 实体变表，关系变外键/中间表\n" +
			"4. 定义约束 → 主键、外键、NOT NULL、CHECK\n" +
			"5. 规范化 → 检查范式（1NF/2NF/3NF）\n" +
			"6. 添加索引 → 为高频查询字段建索引\n" +
			"```",
		Example: "-- 查看已有的学生-课程多对多关系\nSELECT s.name AS 学生, c.name AS 课程, e.score AS 成绩\nFROM students s\nJOIN enrollments e ON s.id = e.student_id\nJOIN courses c ON e.course_id = c.id\nLIMIT 5;",
	},
}
