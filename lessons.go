package main

import (
	"fmt"
)

// Lesson represents a SQL lesson (also serves as knowledge-network node)
type Lesson struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Category    string         `json:"category"`
	Difficulty  string         `json:"difficulty"`
	Order       int            `json:"order"`
	Description string         `json:"description"`
	Content     string         `json:"content"`
	Example     string         `json:"example"`
	// 知识网络扩展字段（课程学习视图不使用，知识网络视图使用）
	Label       string         `json:"label,omitempty"`
	LinksTo     []string       `json:"linksTo,omitempty"`
	CodeExamples []CodeExample `json:"codeExamples,omitempty"`
}

// CodeExample represents a code example attached to a knowledge node
type CodeExample struct {
	Title    string `json:"title"`
	Language string `json:"language"`
	Code     string `json:"code"`
}

// GetLessons returns all available lessons (loaded from JSON files)
func (a *App) GetLessons() []Lesson {
	return store.getLessons()
}

// GetLesson returns a specific lesson by ID
func (a *App) GetLesson(id string) Lesson {
	return store.getLessonByID(id)
}

// ImportResult represents the result of importing lessons/exercises
type ImportResult struct {
	Success bool   `json:"success"`
	Count   int    `json:"count"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// ImportLessons imports lessons from a JSON string
func (a *App) ImportLessons(jsonStr string) ImportResult {
	count, err := store.importLessonsFromJSON(jsonStr)
	if err != nil {
		return ImportResult{
			Success: false,
			Error:   err.Error(),
			Message: "导入失败",
		}
	}
	return ImportResult{
		Success: true,
		Count:   count,
		Message: fmt.Sprintf("成功导入 %d 节课程", count),
	}
}

// ImportExercises imports exercises from a JSON string
func (a *App) ImportExercises(jsonStr string) ImportResult {
	count, err := store.importExercisesFromJSON(jsonStr)
	if err != nil {
		return ImportResult{
			Success: false,
			Error:   err.Error(),
			Message: "导入失败",
		}
	}
	return ImportResult{
		Success: true,
		Count:   count,
		Message: fmt.Sprintf("成功导入 %d 道练习", count),
	}
}

// GetLessonTemplate returns an example lesson JSON template for users to reference
func (a *App) GetLessonTemplate() string {
	tmpl := `[
  {
    "id": "my-custom-lesson",
    "title": "自定义课程标题",
    "category": "05 SQL与迁移",
    "difficulty": "入门",
    "order": 99,
    "description": "课程简介",
    "content": "## 课程内容\n\n这里是 Markdown 格式的课程内容",
    "example": "SELECT * FROM employees;"
  }
]`
	return tmpl
}

// GetExerciseTemplate returns an example exercise JSON template
func (a *App) GetExerciseTemplate() string {
	tmpl := `[
  {
    "id": "my-custom-exercise",
    "title": "自定义练习",
    "category": "05 SQL与迁移",
    "difficulty": "入门",
    "order": 99,
    "description": "练习要求描述",
    "hint": "提示内容",
    "solution": "SELECT * FROM employees;",
    "validateType": "result_match",
    "expectedSQL": "SELECT * FROM employees;",
    "minRows": 0
  }
]`
	return tmpl
}

// bt is the backtick character, used to build markdown code fences
// inside Go raw string literals (which are themselves delimited by backticks).
const bt = "`"

// codeFence returns a markdown code fence line: ```lang
func codeFence(lang string) string {
	return bt + bt + bt + lang
}

// codeFenceEnd returns the closing markdown code fence: ```
func codeFenceEnd() string {
	return bt + bt + bt
}

// lessons 查询进阶与数据操作课程（基础查询已迁移至 lessonsFundamentals）
var lessons = []Lesson{
	{
		ID:          "join",
		Title:       "JOIN 表连接",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       1,
		Description: "学习使用 JOIN 连接多张表查询（对照《SQL必知必会》第12-13课）",
		Content: "## JOIN 表连接\n\n" +
			"JOIN 用于根据两个或多个表之间的关系，从这些表中查询数据。\n\n" +
			"### INNER JOIN（内连接）\n\n" +
			"只返回两表中匹配的行：\n\n" +
			codeFence("sql") + "\nSELECT e.name, e.department, d.location\nFROM employees e\nINNER JOIN departments d ON e.department = d.name;\n" + codeFenceEnd() + "\n\n" +
			"### LEFT JOIN（左连接）\n\n" +
			"返回左表所有行，即使右表没有匹配：\n\n" +
			codeFence("sql") + "\nSELECT e.name, d.budget\nFROM employees e\nLEFT JOIN departments d ON e.department = d.name;\n" + codeFenceEnd() + "\n\n" +
			"### 表别名\n\n" +
			"使用表别名简化 SQL：\n" +
			"- e 代表 employees 表\n" +
			"- d 代表 departments 表\n\n" +
			"### 连接条件\n\n" +
			"ON 子句指定连接条件，通常是两个表的外键关系。",
		Example: "SELECT e.name, e.salary, d.location FROM employees e INNER JOIN departments d ON e.department = d.name WHERE d.location = '北京';",
	},
	{
		ID:          "subquery",
		Title:       "子查询",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       2,
		Description: "学习在 SQL 中嵌套使用查询（对照《SQL必知必会》第11课）",
		Content: "## 子查询\n\n" +
			"子查询是嵌套在另一个查询中的查询。\n\n" +
			"### 子查询在 WHERE 中\n\n" +
			"查询工资高于平均工资的员工：\n" +
			codeFence("sql") + "\nSELECT * FROM employees\nWHERE salary > (SELECT AVG(salary) FROM employees);\n" + codeFenceEnd() + "\n\n" +
			"### 子查询在 IN 中\n\n" +
			"查询有订单的客户信息：\n" +
			codeFence("sql") + "\nSELECT * FROM customers\nWHERE id IN (SELECT customer_id FROM orders);\n" + codeFenceEnd() + "\n\n" +
			"### 子查询在 FROM 中\n\n" +
			"子查询结果作为临时表：\n" +
			codeFence("sql") + "\nSELECT t.department, t.avg_salary\nFROM (SELECT department, AVG(salary) AS avg_salary FROM employees GROUP BY department) t\nWHERE t.avg_salary > 15000;\n" + codeFenceEnd() + "\n\n" +
			"### 相关子查询\n\n" +
			"子查询引用外部查询的列：\n" +
			codeFence("sql") + "\nSELECT name, salary FROM employees e\nWHERE salary > (SELECT AVG(salary) FROM employees WHERE department = e.department);\n" + codeFenceEnd() + "\n\n" +
			"这会查询工资高于本部门平均工资的员工。",
		Example: "SELECT name, department, salary FROM employees WHERE salary > (SELECT AVG(salary) FROM employees);",
	},
	{
		ID:          "insert",
		Title:       "INSERT 插入数据",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       3,
		Description: "学习使用 INSERT 语句向表中插入数据（对照《SQL必知必会》第15课）",
		Content: "## INSERT 插入数据\n\n" +
			"INSERT 语句用于向表中插入新记录。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nINSERT INTO 表名 (列1, 列2, ...) VALUES (值1, 值2, ...);\n" + codeFenceEnd() + "\n\n" +
			"### 插入完整行\n\n" +
			codeFence("sql") + "\nINSERT INTO employees (name, department, salary, hire_date, email)\nVALUES ('测试员工', '技术部', 16000, '2024-01-01', 'test@company.com');\n" + codeFenceEnd() + "\n\n" +
			"### 插入多行\n\n" +
			codeFence("sql") + "\nINSERT INTO employees (name, department, salary)\nVALUES ('员工A', '技术部', 15000), ('员工B', '市场部', 12000);\n" + codeFenceEnd() + "\n\n" +
			"### 注意事项\n\n" +
			"- 字符串值需要用单引号包裹\n" +
			"- 数字值不需要引号\n" +
			"- 自增列（如 id）可以省略不写",
		Example: "INSERT INTO employees (name, department, salary, hire_date, email) VALUES ('测试员工', '技术部', 16000, '2024-01-01', 'test@company.com');",
	},
	{
		ID:          "update",
		Title:       "UPDATE 更新数据",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       4,
		Description: "学习使用 UPDATE 语句修改表中的数据（对照《SQL必知必会》第16课）",
		Content: "## UPDATE 更新数据\n\n" +
			"UPDATE 语句用于修改表中已有的记录。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nUPDATE 表名 SET 列名 = 新值 WHERE 条件;\n" + codeFenceEnd() + "\n\n" +
			"### 更新单个列\n\n" +
			codeFence("sql") + "\nUPDATE employees SET salary = 20000 WHERE name = '张三';\n" + codeFenceEnd() + "\n\n" +
			"### 更新多个列\n\n" +
			codeFence("sql") + "\nUPDATE employees SET salary = 20000, department = '销售部' WHERE name = '张三';\n" + codeFenceEnd() + "\n\n" +
			"### 批量更新\n\n" +
			codeFence("sql") + "\nUPDATE employees SET salary = salary * 1.1 WHERE department = '技术部';\n" + codeFenceEnd() + "\n\n" +
			"### 注意\n\n" +
			"如果没有 WHERE 子句，会更新表中所有行！请务必小心。",
		Example: "UPDATE employees SET salary = salary + 1000 WHERE department = '技术部';",
	},
	{
		ID:          "delete",
		Title:       "DELETE 删除数据",
		Category:    "05 SQL与迁移",
		Difficulty:  "入门",
		Order:       5,
		Description: "学习使用 DELETE 语句删除表中的数据（对照《SQL必知必会》第16课）",
		Content: "## DELETE 删除数据\n\n" +
			"DELETE 语句用于删除表中的记录。\n\n" +
			"### 基本语法\n\n" +
			codeFence("sql") + "\nDELETE FROM 表名 WHERE 条件;\n" + codeFenceEnd() + "\n\n" +
			"### 删除特定行\n\n" +
			codeFence("sql") + "\nDELETE FROM employees WHERE name = '测试员工';\n" + codeFenceEnd() + "\n\n" +
			"### 删除满足条件的行\n\n" +
			codeFence("sql") + "\nDELETE FROM employees WHERE salary < 10000;\n" + codeFenceEnd() + "\n\n" +
			"### 注意\n\n" +
			"- 没有 WHERE 子句会删除所有行，务必小心！\n" +
			"- 删除后可以用「重置数据库」按钮恢复初始数据",
		Example: "DELETE FROM orders WHERE status = 'cancelled';",
	},
	{
		ID:          "case-when",
		Title:       "CASE 条件表达式",
		Category:    "05 SQL与迁移",
		Difficulty:  "高级",
		Order:       6,
		Description: "学习使用 CASE WHEN 实现条件逻辑",
		Content: "## CASE 条件表达式\n\n" +
			"CASE 表达式类似于 if-else 逻辑，根据条件返回不同的值。\n\n" +
			"### 简单 CASE\n\n" +
			codeFence("sql") + "\nSELECT name, salary,\n  CASE\n    WHEN salary >= 20000 THEN '高薪'\n    WHEN salary >= 15000 THEN '中薪'\n    WHEN salary >= 10000 THEN '一般'\n    ELSE '低薪'\n  END AS 薪资等级\nFROM employees;\n" + codeFenceEnd() + "\n\n" +
			"### CASE 与聚合配合\n\n" +
			"统计各薪资等级人数：\n" +
			codeFence("sql") + "\nSELECT\n  CASE\n    WHEN salary >= 20000 THEN '高薪'\n    WHEN salary >= 15000 THEN '中薪'\n    ELSE '一般'\n  END AS 薪资等级,\n  COUNT(*) AS 人数\nFROM employees\nGROUP BY\n  CASE\n    WHEN salary >= 20000 THEN '高薪'\n    WHEN salary >= 15000 THEN '中薪'\n    ELSE '一般'\n  END;\n" + codeFenceEnd() + "\n\n" +
			"### 在 ORDER BY 中使用\n\n" +
			codeFence("sql") + "\nSELECT * FROM employees\nORDER BY\n  CASE department\n    WHEN '技术部' THEN 1\n    WHEN '市场部' THEN 2\n    ELSE 3\n  END;\n" + codeFenceEnd(),
		Example: "SELECT name, salary, CASE WHEN salary >= 20000 THEN '高薪' WHEN salary >= 15000 THEN '中薪' WHEN salary >= 10000 THEN '一般' ELSE '低薪' END AS 薪资等级 FROM employees;",
	},
	{
		ID:          "string-functions",
		Title:       "字符串函数",
		Category:    "05 SQL与迁移",
		Difficulty:  "进阶",
		Order:       7,
		Description: "学习常用的 SQL 字符串处理函数",
		Content: "## 字符串函数\n\n" +
			"SQL 提供了丰富的字符串处理函数。\n\n" +
			"### 常用函数\n\n" +
			"| 函数 | 描述 | 示例 |\n|------|------|------|\n" +
			"| UPPER(s) | 转大写 | UPPER('abc') 返回 'ABC' |\n" +
			"| LOWER(s) | 转小写 | LOWER('ABC') 返回 'abc' |\n" +
			"| LENGTH(s) | 字符串长度 | LENGTH('hello') 返回 5 |\n" +
			"| SUBSTR(s, start, len) | 截取子串 | SUBSTR('hello', 2, 3) 返回 'ell' |\n" +
			"| TRIM(s) | 去除首尾空格 | TRIM('  hi  ') 返回 'hi' |\n" +
			"| REPLACE(s, old, new) | 替换 | REPLACE('a-b', '-', '_') 返回 'a_b' |\n" +
			"| COALESCE(a, b) | 返回第一个非 NULL 值 | COALESCE(NULL, 'default') 返回 'default' |\n\n" +
			"### 示例\n\n" +
			"将部门名转为大写：\n" +
			codeFence("sql") + "\nSELECT name, UPPER(department) AS 部门 FROM employees;\n" + codeFenceEnd(),
		Example: "SELECT name, UPPER(department) AS 部门大写, LENGTH(name) AS 姓名长度 FROM employees;",
	},
}
