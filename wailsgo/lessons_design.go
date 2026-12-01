package main

// lessons_design 数据库设计类课程
var lessonsDesign = []Lesson{
	{
		ID:          "primary-key",
		Title:       "主键与自增",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       1,
		Description: "理解主键的作用、选择原则和自增列的使用",
		Content: "## 主键与自增\n\n" +
			"### 什么是主键\n\n" +
			"主键（Primary Key）是表中唯一标识每条记录的列，具有以下特点：\n" +
			"- **唯一**：每条记录的主键值都不同\n" +
			"- **非空**：主键不能为 NULL\n" +
			"- **不变**：主键值一旦确定就不应频繁修改\n\n" +
			"### 定义主键\n\n" +
			codeFence("sql") + "\nCREATE TABLE students (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  age INTEGER\n);\n" + codeFenceEnd() + "\n\n" +
			"### 自增列\n\n" +
			"AUTOINCREMENT 让主键自动递增，插入数据时不需要指定 id：\n" +
			codeFence("sql") + "\nINSERT INTO students (name, age) VALUES ('张三', 20);\n-- id 自动设为 1\nINSERT INTO students (name, age) VALUES ('李四', 21);\n-- id 自动设为 2\n" + codeFenceEnd() + "\n\n" +
			"### 主键的选择原则\n\n" +
			"| 策略 | 说明 | 适用场景 |\n|------|------|------|\n" +
			"| 自增整数 | 1, 2, 3... | 大多数场景（推荐） |\n" +
			"| UUID | 36位随机字符串 | 分布式系统 |\n" +
			"| 业务编号 | 学号、工号 | 编号稳定且唯一 |\n\n" +
			"### 复合主键\n\n" +
			"多个列组合作为主键，常用于关联表：\n" +
			codeFence("sql") + "\nCREATE TABLE enrollments (\n  student_id INTEGER,\n  course_id INTEGER,\n  enroll_date TEXT,\n  PRIMARY KEY (student_id, course_id)\n);\n" + codeFenceEnd() + "\n\n" +
			"这样同一个学生不能重复选同一门课。\n\n" +
			"### 主键设计建议\n\n" +
			"- 每张表都应该有主键\n" +
			"- 优先使用自增整数作为代理主键\n" +
			"- 不要用业务数据（如手机号）做主键，因为可能变更\n" +
			"- 主键应该简单、稳定",
		Example: "SELECT id, name FROM employees LIMIT 5;",
	},
	{
		ID:          "foreign-key",
		Title:       "外键与表关系",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       2,
		Description: "理解外键的作用，学会用外键建立表之间的关系",
		Content: "## 外键与表关系\n\n" +
			"### 什么是外键\n\n" +
			"外键（Foreign Key）是指向另一张表主键的列，用于建立表之间的关系。\n\n" +
			"### 示例：部门与员工\n\n" +
			"**departments 表**（主表）：\n" +
			codeFence("sql") + "\nCREATE TABLE departments (\n  id INTEGER PRIMARY KEY,\n  name TEXT UNIQUE,\n  location TEXT\n);\n" + codeFenceEnd() + "\n\n" +
			"**employees 表**（从表）：\n" +
			codeFence("sql") + "\nCREATE TABLE employees (\n  id INTEGER PRIMARY KEY,\n  name TEXT NOT NULL,\n  department_id INTEGER,\n  FOREIGN KEY (department_id) REFERENCES departments(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"employees 表的 department_id 是外键，指向 departments 表的 id。\n\n" +
			"### 三种关系类型\n\n" +
			"**一对多**（最常见）：一个部门有多个员工\n" +
			codeFence("sql") + "\n-- 在「多」方加外键\nemployees.department_id -> departments.id\n" + codeFenceEnd() + "\n\n" +
			"**一对一**：一个用户对应一个详情\n" +
			codeFence("sql") + "\n-- 在任一方加外键加 UNIQUE\nuser_profiles.user_id -> users.id (UNIQUE)\n" + codeFenceEnd() + "\n\n" +
			"**多对多**：学生选课\n" +
			codeFence("sql") + "\n-- 需要中间表\nstudents(id) --- enrollments(student_id)\ncourses(id)  --- enrollments(course_id)\n" + codeFenceEnd() + "\n\n" +
			"### 外键约束的作用\n\n" +
			"- **防止插入无效数据**：不能给员工分配不存在的部门\n" +
			"- **级联删除**：删除部门时自动删除该部门的员工\n" +
			"- **级联更新**：更新部门 id 时自动更新员工的外键\n\n" +
			"### SQLite 中启用外键\n\n" +
			"SQLite 默认不启用外键约束，需要手动开启：\n" +
			codeFence("sql") + "\nPRAGMA foreign_keys = ON;\n" + codeFenceEnd() + "\n\n" +
			"### 设计建议\n\n" +
			"- 外键列命名推荐用「表名单数_id」格式\n" +
			"- 谨慎使用级联删除，避免误删大量数据\n" +
			"- 外键确保了引用完整性，但会略微降低性能",
		Example: "SELECT e.name, d.location FROM employees e JOIN departments d ON e.department = d.name LIMIT 5;",
	},
	{
		ID:          "constraints",
		Title:       "数据约束",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       3,
		Description: "掌握 NOT NULL、UNIQUE、DEFAULT、CHECK 等约束的使用",
		Content: "## 数据约束\n\n" +
			"约束（Constraint）是数据库用来保证数据正确性的规则。\n\n" +
			"### 约束类型一览\n\n" +
			"| 约束 | 作用 | 关键字 |\n|------|------|------|\n" +
			"| 非空 | 列不能为 NULL | NOT NULL |\n" +
			"| 唯一 | 列值不能重复 | UNIQUE |\n" +
			"| 默认值 | 未指定时自动填充 | DEFAULT |\n" +
			"| 检查 | 必须满足条件 | CHECK |\n" +
			"| 主键 | 唯一且非空 | PRIMARY KEY |\n" +
			"| 外键 | 引用必须存在 | FOREIGN KEY |\n\n" +
			"### NOT NULL：非空约束\n\n" +
			"姓名必须有值：\n" +
			codeFence("sql") + "\nname TEXT NOT NULL\n" + codeFenceEnd() + "\n\n" +
			"### UNIQUE：唯一约束\n\n" +
			"邮箱不能重复：\n" +
			codeFence("sql") + "\nemail TEXT UNIQUE\n" + codeFenceEnd() + "\n\n" +
			"### DEFAULT：默认值\n\n" +
			"状态默认为 pending：\n" +
			codeFence("sql") + "\nstatus TEXT DEFAULT 'pending'\ncreated_at TEXT DEFAULT (datetime('now'))\n" + codeFenceEnd() + "\n\n" +
			"### CHECK：检查约束\n\n" +
			"工资必须大于 0，年龄必须在合理范围：\n" +
			codeFence("sql") + "\nsalary REAL CHECK(salary > 0)\nage INTEGER CHECK(age >= 0 AND age <= 150)\n" + codeFenceEnd() + "\n\n" +
			"### 完整建表示例\n\n" +
			codeFence("sql") + "\nCREATE TABLE products (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  price REAL NOT NULL CHECK(price > 0),\n  stock INTEGER NOT NULL DEFAULT 0 CHECK(stock >= 0),\n  category TEXT DEFAULT '未分类',\n  barcode TEXT UNIQUE,\n  created_at TEXT DEFAULT (datetime('now'))\n);\n" + codeFenceEnd() + "\n\n" +
			"### 约束的好处\n\n" +
			"- 在数据库层面保证数据正确，不依赖应用程序\n" +
			"- 防止脏数据进入数据库\n" +
			"- 提前定义约束比事后清理数据成本低得多\n\n" +
			"### 设计建议\n\n" +
			"- 关键字段加 NOT NULL\n" +
			"- 唯一标识（邮箱、手机号）加 UNIQUE\n" +
			"- 有合理默认值的列加 DEFAULT\n" +
			"- 数值范围加 CHECK",
		Example: "SELECT * FROM orders LIMIT 5;",
	},
	{
		ID:          "create-table",
		Title:       "CREATE TABLE 建表实战",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       4,
		Description: "学习完整的建表语法，从需求分析到表结构落地",
		Content: "## CREATE TABLE 建表实战\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nCREATE TABLE 表名 (\n  列名1 数据类型 约束,\n  列名2 数据类型 约束,\n  ...\n  表级约束\n);\n" + codeFenceEnd() + "\n\n" +
			"### 实战：设计一个在线书店的表\n\n" +
			"#### 1. 图书表\n" +
			codeFence("sql") + "\nCREATE TABLE books (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  title TEXT NOT NULL,\n  author TEXT NOT NULL,\n  isbn TEXT UNIQUE NOT NULL,\n  price REAL NOT NULL CHECK(price > 0),\n  publish_date TEXT,\n  stock INTEGER DEFAULT 0 CHECK(stock >= 0),\n  description TEXT\n);\n" + codeFenceEnd() + "\n\n" +
			"#### 2. 顾客表\n" +
			codeFence("sql") + "\nCREATE TABLE customers (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  name TEXT NOT NULL,\n  email TEXT UNIQUE NOT NULL,\n  phone TEXT,\n  address TEXT,\n  registered_at TEXT DEFAULT (datetime('now'))\n);\n" + codeFenceEnd() + "\n\n" +
			"#### 3. 订单表（一对多）\n" +
			codeFence("sql") + "\nCREATE TABLE orders (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  customer_id INTEGER NOT NULL,\n  order_date TEXT DEFAULT (datetime('now')),\n  status TEXT DEFAULT 'pending' CHECK(status IN ('pending','paid','shipped','completed','cancelled')),\n  total_amount REAL DEFAULT 0,\n  FOREIGN KEY (customer_id) REFERENCES customers(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"#### 4. 订单明细表（多对多）\n" +
			codeFence("sql") + "\nCREATE TABLE order_items (\n  id INTEGER PRIMARY KEY AUTOINCREMENT,\n  order_id INTEGER NOT NULL,\n  book_id INTEGER NOT NULL,\n  quantity INTEGER NOT NULL CHECK(quantity > 0),\n  unit_price REAL NOT NULL CHECK(unit_price > 0),\n  FOREIGN KEY (order_id) REFERENCES orders(id),\n  FOREIGN KEY (book_id) REFERENCES books(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"### ALTER TABLE：修改表结构\n\n" +
			"添加列：\n" +
			codeFence("sql") + "\nALTER TABLE books ADD COLUMN publisher TEXT;\n" + codeFenceEnd() + "\n\n" +
			"重命名表：\n" +
			codeFence("sql") + "\nALTER TABLE books RENAME TO library_books;\n" + codeFenceEnd() + "\n\n" +
			"### DROP TABLE：删除表\n\n" +
			codeFence("sql") + "\nDROP TABLE IF EXISTS temp_data;\n" + codeFenceEnd() + "\n\n" +
			"IF EXISTS 防止表不存在时报错。\n\n" +
			"### 设计流程\n\n" +
			"1. 分析需求 -> 找出实体（名词）\n" +
			"2. 确定属性 -> 每个实体的字段\n" +
			"3. 定义关系 -> 一对一/一对多/多对多\n" +
			"4. 选择类型 -> 每个字段的数据类型\n" +
			"5. 添加约束 -> 保证数据正确性\n" +
			"6. 编写 SQL -> CREATE TABLE",
		Example: "CREATE TABLE test_books (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, price REAL CHECK(price > 0));",
	},
	{
		ID:          "normalization",
		Title:       "数据库范式",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       5,
		Description: "理解三大范式，学会避免数据冗余和更新异常",
		Content: "## 数据库范式\n\n" +
			"范式（Normal Form）是数据库设计的规范，目的是减少数据冗余和避免异常。\n\n" +
			"### 反面教材：不合理的设计\n\n" +
			"假设把所有信息塞进一张表：\n\n" +
			"| 订单号 | 顾客名 | 顾客地址 | 书名 | 作者 | 价格 |\n" +
			"|--------|--------|----------|------|------|------|\n" +
			"| 1 | 张三 | 北京 | SQL入门 | 李老师 | 50 |\n" +
			"| 2 | 张三 | 北京 | SQL进阶 | 王老师 | 60 |\n\n" +
			"问题：\n" +
			"- **数据冗余**：张三的地址重复了两次\n" +
			"- **更新异常**：张三搬家要改两行\n" +
			"- **插入异常**：没有订单就无法记录顾客信息\n" +
			"- **删除异常**：删除订单可能连带丢失书的信息\n\n" +
			"### 第一范式 (1NF)：原子性\n\n" +
			"每个列只存储**单一值**，不能是集合或列表。\n\n" +
			"违反 1NF：\n" +
			codeFence("sql") + "\n-- 错误：一列存了多个值\n| id | name | phone |\n| 1  | 张三 | '138xxx,139xxx' |\n" + codeFenceEnd() + "\n\n" +
			"符合 1NF：\n" +
			codeFence("sql") + "\n-- 正确：拆分成多行或多列\n| id | name | phone |\n| 1  | 张三 | 138xxx |\n| 2  | 张三 | 139xxx |\n" + codeFenceEnd() + "\n\n" +
			"### 第二范式 (2NF)：完全依赖\n\n" +
			"在满足 1NF 的基础上，所有非主键列必须**完全依赖**主键，不能只依赖一部分。\n\n" +
			"违反 2NF（复合主键）：\n" +
			codeFence("sql") + "\n-- 订单明细表（问题：书名只依赖 book_id，不依赖 order_id）\n| order_id | book_id | book_name | quantity |\n| 1        | 101     | SQL入门   | 2        |\n" + codeFenceEnd() + "\n\n" +
			"符合 2NF：\n" +
			codeFence("sql") + "\n-- 拆分：book_name 放到 books 表\norder_items: (order_id, book_id, quantity)\nbooks: (id, book_name, ...)\n" + codeFenceEnd() + "\n\n" +
			"### 第三范式 (3NF)：无传递依赖\n\n" +
			"在满足 2NF 的基础上，非主键列之间不能有依赖关系。\n\n" +
			"违反 3NF：\n" +
			codeFence("sql") + "\n-- 问题：邮编决定城市，存在传递依赖\n| id | name | zip_code | city |\n| 1  | 张三 | 100000   | 北京 |\n-- zip_code -> city（非主键之间的依赖）\n" + codeFenceEnd() + "\n\n" +
			"符合 3NF：\n" +
			codeFence("sql") + "\n-- 拆分：城市信息放到单独的表\ncustomers: (id, name, zip_code)\nzip_codes: (zip_code, city)\n" + codeFenceEnd() + "\n\n" +
			"### 范式总结\n\n" +
			"| 范式 | 核心要求 | 解决的问题 |\n|------|------|------|\n" +
			"| 1NF | 列不可再分 | 消除重复组 |\n" +
			"| 2NF | 完全依赖主键 | 消除部分依赖 |\n" +
			"| 3NF | 无传递依赖 | 消除传递依赖 |\n\n" +
			"### 实际建议\n\n" +
			"- 大多数场景满足 3NF 即可\n" +
			"- 有时为了查询性能可以适当反范式（冗余）\n" +
			"- 范式不是越高越好，需要权衡",
		Example: "SELECT name, department FROM employees LIMIT 3;",
	},
	{
		ID:          "index",
		Title:       "索引",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       6,
		Description: "理解索引的原理，学会创建和使用索引加速查询",
		Content: "## 索引\n\n" +
			"### 什么是索引\n\n" +
			"索引就像书的目录，让数据库不用逐行扫描就能快速找到数据。\n\n" +
			"### 没有索引时\n\n" +
			"查询某个邮箱的员工：\n" +
			codeFence("sql") + "\nSELECT * FROM employees WHERE email = 'zhangsan@company.com';\n" + codeFenceEnd() + "\n\n" +
			"数据库要逐行检查每条记录，数据量大时非常慢（全表扫描）。\n\n" +
			"### 创建索引\n\n" +
			codeFence("sql") + "\nCREATE INDEX idx_employees_email ON employees(email);\n" + codeFenceEnd() + "\n\n" +
			"现在查询 email 会直接通过索引定位，速度极快。\n\n" +
			"### 唯一索引\n\n" +
			"既加速查询又保证唯一性：\n" +
			codeFence("sql") + "\nCREATE UNIQUE INDEX idx_employees_email ON employees(email);\n" + codeFenceEnd() + "\n\n" +
			"### 复合索引\n\n" +
			"多个列组合的索引，常用于多条件查询：\n" +
			codeFence("sql") + "\nCREATE INDEX idx_emp_dept_salary ON employees(department, salary);\n" + codeFenceEnd() + "\n\n" +
			"适合以下查询：\n" +
			codeFence("sql") + "\nWHERE department = '技术部' AND salary > 15000\n" + codeFenceEnd() + "\n\n" +
			"### 查看索引\n\n" +
			codeFence("sql") + "\nPRAGMA index_list(employees);\n" + codeFenceEnd() + "\n\n" +
			"### 删除索引\n\n" +
			codeFence("sql") + "\nDROP INDEX idx_employees_email;\n" + codeFenceEnd() + "\n\n" +
			"### 什么时候该建索引\n\n" +
			"| 场景 | 建议 |\n|------|------|\n" +
			"| 经常 WHERE 查询的列 | 建索引 |\n" +
			"| 经常 JOIN 的列 | 建索引 |\n" +
			"| 经常 ORDER BY 的列 | 建索引 |\n" +
			"| 很少查询的列 | 不建 |\n" +
			"| 数据量小的表 | 不建（没必要） |\n" +
			"| 频繁更新的列 | 谨慎建（索引也需要更新） |\n\n" +
			"### 索引的代价\n\n" +
			"- 占用额外存储空间\n" +
			"- 插入、更新、删除时需要同步维护索引，降低写性能\n" +
			"- 不是索引越多越好，需要平衡",
		Example: "SELECT * FROM employees WHERE email = 'zhangsan@company.com';",
	},
	{
		ID:          "view",
		Title:       "视图",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       7,
		Description: "理解视图的概念和使用场景，学会创建和管理视图",
		Content: "## 视图\n\n" +
			"### 什么是视图\n\n" +
			"视图（View）是一条 SQL 查询的命名保存，表现为一张虚拟表。\n\n" +
			"- 视图不实际存储数据，数据来自底层表\n" +
			"- 可以像表一样查询\n" +
			"- 底层数据变化时视图自动更新\n\n" +
			"### 创建视图\n\n" +
			"创建一个「高薪员工」视图：\n" +
			codeFence("sql") + "\nCREATE VIEW high_salary_employees AS\nSELECT name, department, salary\nFROM employees\nWHERE salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"### 使用视图\n\n" +
			"像普通表一样查询：\n" +
			codeFence("sql") + "\nSELECT * FROM high_salary_employees;\nSELECT * FROM high_salary_employees WHERE department = '技术部';\n" + codeFenceEnd() + "\n\n" +
			"### 视图的使用场景\n\n" +
			"**1. 简化复杂查询**\n" +
			codeFence("sql") + "\nCREATE VIEW dept_stats AS\nSELECT department AS 部门, COUNT(*) AS 人数,\n       AVG(salary) AS 平均工资, MAX(salary) AS 最高工资\nFROM employees GROUP BY department;\n\n-- 使用时只需简单查询\nSELECT * FROM dept_stats WHERE 平均工资 > 15000;\n" + codeFenceEnd() + "\n\n" +
			"**2. 数据安全**\n" +
			"只暴露部分列，隐藏敏感信息：\n" +
			codeFence("sql") + "\nCREATE VIEW employee_public AS\nSELECT name, department, hire_date FROM employees;\n-- 不包含 salary, email 等敏感字段\n" + codeFenceEnd() + "\n\n" +
			"**3. 数据一致性**\n" +
			"多个应用通过视图访问相同的数据格式，底层表结构变化不影响视图使用者。\n\n" +
			"### 管理视图\n\n" +
			"查看所有视图：\n" +
			codeFence("sql") + "\nSELECT name FROM sqlite_master WHERE type = 'view';\n" + codeFenceEnd() + "\n\n" +
			"删除视图：\n" +
			codeFence("sql") + "\nDROP VIEW IF EXISTS high_salary_employees;\n" + codeFenceEnd() + "\n\n" +
			"### 视图 vs 表\n\n" +
			"| 特性 | 表 | 视图 |\n|------|------|------|\n" +
			"| 存储数据 | 是 | 否（虚拟） |\n" +
			"| 占用空间 | 大 | 极小 |\n" +
			"| 可增删改 | 是 | 有限制 |\n" +
			"| 反映最新数据 | 是 | 是 |\n\n" +
			"### 设计建议\n\n" +
			"- 视图用于简化查询和权限控制\n" +
			"- 不要嵌套太多层视图（影响性能）\n" +
			"- 视图名用 v_ 前缀或描述性名称",
		Example: "SELECT name, department, salary FROM employees WHERE salary > 15000;",
	},
	{
		ID:          "transaction",
		Title:       "事务与 ACID",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       8,
		Description: "理解事务的概念、ACID 特性和基本使用方法",
		Content: "## 事务与 ACID\n\n" +
			"### 什么是事务\n\n" +
			"事务（Transaction）是一组操作的集合，这些操作要么全部成功，要么全部失败。\n\n" +
			"### 经典场景：银行转账\n\n" +
			"张三给李四转 1000 元：\n" +
			"1. 张三账户 -1000\n" +
			"2. 李四账户 +1000\n\n" +
			"如果第 1 步成功但第 2 步失败，钱就凭空消失了！事务确保两步要么都成功，要么都回滚。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nBEGIN TRANSACTION;\n\nUPDATE accounts SET balance = balance - 1000 WHERE name = '张三';\nUPDATE accounts SET balance = balance + 1000 WHERE name = '李四';\n\nCOMMIT;  -- 提交（确认所有操作）\n-- 或 ROLLBACK;  -- 回滚（撤销所有操作）\n" + codeFenceEnd() + "\n\n" +
			"### ACID 特性\n\n" +
			"| 特性 | 全称 | 含义 |\n|------|------|------|\n" +
			"| 原子性 | Atomicity | 事务中的操作要么全部成功，要么全部失败 |\n" +
			"| 一致性 | Consistency | 事务执行前后，数据保持一致状态 |\n" +
			"| 隔离性 | Isolation | 多个事务并发执行互不干扰 |\n" +
			"| 持久性 | Durability | 事务提交后，修改永久保存 |\n\n" +
			"### 原子性示例\n\n" +
			"转出方余额不足时回滚：\n" +
			codeFence("sql") + "\nBEGIN TRANSACTION;\nUPDATE accounts SET balance = balance - 1000 WHERE name = '张三';\n-- 检查张三余额是否为负\n-- 如果为负，回滚\nROLLBACK;\n" + codeFenceEnd() + "\n\n" +
			"### SQLite 自动提交\n\n" +
			"SQLite 默认每条语句自动作为一个事务提交。\n" +
			"使用 BEGIN TRANSACTION 后进入手动模式，直到 COMMIT 或 ROLLBACK。\n\n" +
			"### 什么时候用事务\n\n" +
			"- 多条相关联的写操作（转账、订单+明细）\n" +
			"- 需要保证数据一致性的场景\n" +
			"- 批量插入数据（提升性能）\n\n" +
			"### 批量插入优化\n\n" +
			"用事务包裹批量插入，速度提升明显：\n" +
			codeFence("sql") + "\nBEGIN TRANSACTION;\nINSERT INTO students (name) VALUES ('学生1');\nINSERT INTO students (name) VALUES ('学生2');\nINSERT INTO students (name) VALUES ('学生3');\n-- ... 更多\nCOMMIT;\n" + codeFenceEnd() + "\n\n" +
			"### 设计建议\n\n" +
			"- 事务不要太长（占用锁，影响并发）\n" +
			"- 只在必要时使用事务\n" +
			"- 确保异常时能正确回滚",
		Example: "SELECT name, department, salary FROM employees LIMIT 3;",
	},
	{
		ID:          "design-patterns",
		Title:       "表设计最佳实践",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       9,
		Description: "汇总表设计的实战经验和常见模式",
		Content: "## 表设计最佳实践\n\n" +
			"### 命名规范\n\n" +
			"| 对象 | 规范 | 示例 |\n|------|------|------|\n" +
			"| 表名 | 小写+下划线，名词复数 | employees, orders |\n" +
			"| 列名 | 小写+下划线 | hire_date, created_at |\n" +
			"| 主键 | id 或 表名单数_id | id, user_id |\n" +
			"| 外键 | 引用表名单数_id | department_id |\n" +
			"| 索引 | idx_表名_列名 | idx_employees_email |\n" +
			"| 视图 | v_名称 | v_dept_stats |\n\n" +
			"### 通用字段设计\n\n" +
			"每张表建议包含以下审计字段：\n" +
			codeFence("sql") + "\nid INTEGER PRIMARY KEY AUTOINCREMENT,\ncreated_at TEXT DEFAULT (datetime('now')),\nupdated_at TEXT DEFAULT (datetime('now'))\n" + codeFenceEnd() + "\n\n" +
			"### 软删除模式\n\n" +
			"不真正删除数据，而是标记为已删除：\n" +
			codeFence("sql") + "\n-- 添加软删除列\nALTER TABLE employees ADD COLUMN deleted_at TEXT;\n\n-- 软删除（标记）\nUPDATE employees SET deleted_at = datetime('now') WHERE id = 5;\n\n-- 查询时排除已删除\nSELECT * FROM employees WHERE deleted_at IS NULL;\n" + codeFenceEnd() + "\n\n" +
			"### 枚举值设计\n\n" +
			"**方式一：CHECK 约束（简单场景）**\n" +
			codeFence("sql") + "\nstatus TEXT CHECK(status IN ('pending','paid','shipped','completed','cancelled'))\n" + codeFenceEnd() + "\n\n" +
			"**方式二：独立枚举表（复杂场景）**\n" +
			codeFence("sql") + "\nCREATE TABLE order_statuses (\n  id INTEGER PRIMARY KEY,\n  name TEXT UNIQUE\n);\nINSERT INTO order_statuses (name) VALUES ('pending'), ('paid'), ('shipped');\n\n-- 订单表引用\nCREATE TABLE orders (\n  id INTEGER PRIMARY KEY,\n  status_id INTEGER,\n  FOREIGN KEY (status_id) REFERENCES order_statuses(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"### 树形结构设计\n\n" +
			"分类、部门等树形结构用自引用外键：\n" +
			codeFence("sql") + "\nCREATE TABLE categories (\n  id INTEGER PRIMARY KEY,\n  name TEXT NOT NULL,\n  parent_id INTEGER,\n  FOREIGN KEY (parent_id) REFERENCES categories(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"### 多对多关系设计\n\n" +
			"学生和课程的多对多关系，通过中间表实现：\n" +
			codeFence("sql") + "\nCREATE TABLE students (id INTEGER PRIMARY KEY, name TEXT);\nCREATE TABLE courses (id INTEGER PRIMARY KEY, name TEXT);\nCREATE TABLE enrollments (\n  student_id INTEGER,\n  course_id INTEGER,\n  score REAL,\n  enroll_date TEXT,\n  PRIMARY KEY (student_id, course_id),\n  FOREIGN KEY (student_id) REFERENCES students(id),\n  FOREIGN KEY (course_id) REFERENCES courses(id)\n);\n" + codeFenceEnd() + "\n\n" +
			"### 设计 Checklist\n\n" +
			"- 每张表有主键\n" +
			"- 关键字段有 NOT NULL 约束\n" +
			"- 唯一字段有 UNIQUE 约束\n" +
			"- 数值范围有 CHECK 约束\n" +
			"- 外键关系正确\n" +
			"- 高频查询字段有索引\n" +
			"- 命名规范统一\n" +
			"- 满足第三范式（适当可反范式）\n" +
			"- 包含审计字段（created_at, updated_at）",
		Example: "SELECT name, department, salary, hire_date FROM employees ORDER BY hire_date LIMIT 5;",
	},
}
