package main

import "fmt"

// Exercise represents a SQL practice exercise
type Exercise struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	Difficulty   string `json:"difficulty"`
	Order        int    `json:"order"`
	Description  string `json:"description"`
	Hint         string `json:"hint"`
	Solution     string `json:"solution"`
	ValidateType string `json:"validateType"` // "exact", "contains", "row_count", "result_match"
	ExpectedSQL  string `json:"expectedSQL"`  // 用于 result_match 验证
	MinRows      int    `json:"minRows"`      // 最少返回行数
}

// ExerciseResult represents the validation result of an exercise
type ExerciseResult struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Error    string `json:"error"`
	YourResult  *QueryResult `json:"yourResult"`
	ExpectedResult *QueryResult `json:"expectedResult"`
}

// GetExercises returns all available exercises (loaded from JSON files)
func (a *App) GetExercises() []Exercise {
	return store.getExercises()
}

// GetExercise returns a specific exercise by ID
func (a *App) GetExercise(id string) Exercise {
	return store.getExerciseByID(id)
}

// ValidateExercise validates the user's SQL against an exercise
func (a *App) ValidateExercise(exerciseID string, userSQL string) ExerciseResult {
	exercise := a.GetExercise(exerciseID)
	if exercise.ID == "" {
		return ExerciseResult{Error: "练习题不存在"}
	}

	// 执行用户的 SQL
	userResult := a.ExecuteSQL(userSQL)
	if userResult.Error != "" {
		return ExerciseResult{
			Error:      userResult.Error,
			YourResult: &userResult,
		}
	}

	// 如果有期望 SQL，执行期望 SQL 用于对比
	var expectedResult *QueryResult
	if exercise.ExpectedSQL != "" {
		exp := a.ExecuteSQL(exercise.ExpectedSQL)
		expectedResult = &exp
	}

	// 验证
	switch exercise.ValidateType {
	case "result_match":
		return a.validateResultMatch(exercise, userResult, expectedResult)
	case "row_count":
		return a.validateRowCount(exercise, userResult)
	case "contains":
		return a.validateContains(exercise, userSQL, userResult)
	case "exec_success":
		return a.validateExecSuccess(exercise, userResult)
	default:
		// 默认只要执行成功就算通过
		return ExerciseResult{
			Success:       true,
			Message:       "🎉 恭喜！SQL 执行成功！",
			YourResult:    &userResult,
			ExpectedResult: expectedResult,
		}
	}
}

// validateResultMatch compares user's result with expected result
func (a *App) validateResultMatch(exercise Exercise, userResult QueryResult, expectedResult *QueryResult) ExerciseResult {
	if expectedResult == nil || expectedResult.Error != "" {
		// 如果没有期望结果，只检查是否执行成功
		return ExerciseResult{
			Success:       true,
			Message:       "🎉 恭喜！SQL 执行成功！",
			YourResult:    &userResult,
			ExpectedResult: expectedResult,
		}
	}

	// 比较列数
	if len(userResult.Columns) != len(expectedResult.Columns) {
		return ExerciseResult{
			Success:        false,
			Message:        fmt.Sprintf("列数不匹配：你的查询返回了 %d 列，期望 %d 列", len(userResult.Columns), len(expectedResult.Columns)),
			YourResult:     &userResult,
			ExpectedResult: expectedResult,
		}
	}

	// 比较行数
	if len(userResult.Rows) != len(expectedResult.Rows) {
		return ExerciseResult{
			Success:        false,
			Message:        fmt.Sprintf("行数不匹配：你的查询返回了 %d 行，期望 %d 行", len(userResult.Rows), len(expectedResult.Rows)),
			YourResult:     &userResult,
			ExpectedResult: expectedResult,
		}
	}

	// 比较每行的数据（按值匹配，不要求顺序完全一致）
	expectedSet := make(map[string]int) // 行的 JSON 字符串 -> 出现次数
	for _, row := range expectedResult.Rows {
		key := rowToKey(row)
		expectedSet[key]++
	}

	for _, row := range userResult.Rows {
		key := rowToKey(row)
		if expectedSet[key] > 0 {
			expectedSet[key]--
		} else {
			return ExerciseResult{
				Success:        false,
				Message:        "数据内容不匹配：查询结果中包含期望中没有的数据",
				YourResult:     &userResult,
				ExpectedResult: expectedResult,
			}
		}
	}

	return ExerciseResult{
		Success:        true,
		Message:        "🎉 恭喜！回答正确！结果完全匹配！",
		YourResult:     &userResult,
		ExpectedResult: expectedResult,
	}
}

// validateRowCount checks if the user's result has at least minRows
func (a *App) validateRowCount(exercise Exercise, userResult QueryResult) ExerciseResult {
	if len(userResult.Rows) < exercise.MinRows {
		return ExerciseResult{
			Success:    false,
			Message:    fmt.Sprintf("返回行数不足：你的查询返回了 %d 行，至少需要 %d 行", len(userResult.Rows), exercise.MinRows),
			YourResult: &userResult,
		}
	}
	return ExerciseResult{
		Success:    true,
		Message:    fmt.Sprintf("🎉 恭喜！查询返回了 %d 行数据，满足要求！", len(userResult.Rows)),
		YourResult: &userResult,
	}
}

// validateContains checks if the user's SQL contains certain keywords
func (a *App) validateContains(exercise Exercise, userSQL string, userResult QueryResult) ExerciseResult {
	// 如果有错误，返回失败
	if userResult.Error != "" {
		return ExerciseResult{
			Success:    false,
			Message:    "SQL 执行失败：" + userResult.Error,
			YourResult: &userResult,
		}
	}
	// 如果是 INSERT/UPDATE/DELETE 等不返回行但有 affected 的语句
	if userResult.Message != "" && len(userResult.Columns) == 0 {
		return ExerciseResult{
			Success:    true,
			Message:    "🎉 恭喜！SQL 执行成功！" + userResult.Message,
			YourResult: &userResult,
		}
	}
	// 如果是查询语句，检查是否返回了数据
	if len(userResult.Rows) == 0 {
		return ExerciseResult{
			Success:    false,
			Message:    "查询没有返回任何数据，请检查你的 SQL 语句",
			YourResult: &userResult,
		}
	}
	return ExerciseResult{
		Success:    true,
		Message:    "🎉 恭喜！SQL 执行成功并返回了数据！",
		YourResult: &userResult,
	}
}

// validateExecSuccess checks if the SQL executed successfully (for DDL statements)
func (a *App) validateExecSuccess(exercise Exercise, userResult QueryResult) ExerciseResult {
	if userResult.Error != "" {
		return ExerciseResult{
			Success: false,
			Message: "SQL 执行失败：" + userResult.Error,
			YourResult: &userResult,
		}
	}
	return ExerciseResult{
		Success:    true,
		Message:    "🎉 恭喜！SQL 语句执行成功！",
		YourResult: &userResult,
	}
}

// rowToKey converts a row to a comparable string key
func rowToKey(row []interface{}) string {
	key := ""
	for _, v := range row {
		if v == nil {
			key += "<NULL>|"
		} else {
			key += fmt.Sprintf("%v|", v)
		}
	}
	return key
}

var exercises = []Exercise{
	{
		ID:           "ex-select-all",
		Title:        "查询所有员工",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        1,
		Description:  "查询 employees 表中的所有员工信息。",
		Hint:         "使用 SELECT * FROM ...",
		Solution:     "SELECT * FROM employees;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT * FROM employees;",
	},
	{
		ID:           "ex-select-columns",
		Title:        "查询特定列",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        2,
		Description:  "查询所有员工的姓名(name)和工资(salary)。",
		Hint:         "使用 SELECT 列1, 列2 FROM 表名",
		Solution:     "SELECT name, salary FROM employees;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, salary FROM employees;",
	},
	{
		ID:           "ex-where-salary",
		Title:        "查询高薪员工",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        3,
		Description:  "查询工资大于 15000 的所有员工信息。",
		Hint:         "使用 WHERE salary > 15000",
		Solution:     "SELECT * FROM employees WHERE salary > 15000;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT * FROM employees WHERE salary > 15000;",
	},
	{
		ID:           "ex-where-and",
		Title:        "多条件查询",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        4,
		Description:  "查询技术部中工资大于 15000 的员工姓名和工资。",
		Hint:         "使用 WHERE ... AND ...",
		Solution:     "SELECT name, salary FROM employees WHERE department = '技术部' AND salary > 15000;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, salary FROM employees WHERE department = '技术部' AND salary > 15000;",
	},
	{
		ID:           "ex-order-by",
		Title:        "工资排行",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        5,
		Description:  "查询所有员工的姓名和工资，并按工资从高到低排序。",
		Hint:         "使用 ORDER BY ... DESC",
		Solution:     "SELECT name, salary FROM employees ORDER BY salary DESC;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, salary FROM employees ORDER BY salary DESC;",
	},
	{
		ID:           "ex-limit",
		Title:        "查询前3名",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        6,
		Description:  "查询工资最高的前3名员工的姓名和工资。",
		Hint:         "先排序再用 LIMIT 3",
		Solution:     "SELECT name, salary FROM employees ORDER BY salary DESC LIMIT 3;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, salary FROM employees ORDER BY salary DESC LIMIT 3;",
	},
	{
		ID:           "ex-distinct",
		Title:        "查询所有部门",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        7,
		Description:  "查询 employees 表中所有不重复的部门名称。",
		Hint:         "使用 SELECT DISTINCT ...",
		Solution:     "SELECT DISTINCT department FROM employees;",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT DISTINCT department FROM employees;",
	},
	{
		ID:           "ex-count",
		Title:        "统计员工数量",
		Category:     "05 SQL与迁移",
		Difficulty:   "进阶",
		Order:        8,
		Description:  "统计 employees 表中总共有多少名员工。",
		Hint:         "使用 COUNT(*)",
		Solution:     "SELECT COUNT(*) AS 总人数 FROM employees;",
		ValidateType: "row_count",
		MinRows:      1,
	},
	{
		ID:           "ex-group-by",
		Title:        "部门统计",
		Category:     "05 SQL与迁移",
		Difficulty:   "进阶",
		Order:        9,
		Description:  "按部门统计员工数量和平均工资，列名分别使用「部门」「人数」「平均工资」。",
		Hint:         "使用 GROUP BY department 和 COUNT(*), AVG(salary)",
		Solution:     "SELECT department AS 部门, COUNT(*) AS 人数, AVG(salary) AS 平均工资 FROM employees GROUP BY department;",
		ValidateType: "row_count",
		MinRows:      3,
	},
	{
		ID:           "ex-having",
		Title:        "筛选分组",
		Category:     "05 SQL与迁移",
		Difficulty:   "进阶",
		Order:        10,
		Description:  "查询员工数超过3人的部门名称和人数。",
		Hint:         "使用 GROUP BY ... HAVING COUNT(*) > 3",
		Solution:     "SELECT department, COUNT(*) AS 人数 FROM employees GROUP BY department HAVING COUNT(*) > 3;",
		ValidateType: "row_count",
		MinRows:      1,
	},
	{
		ID:           "ex-join",
		Title:        "表连接查询",
		Category:     "05 SQL与迁移",
		Difficulty:   "进阶",
		Order:        11,
		Description:  "查询在北京的部门中的员工姓名和工资（使用 JOIN 连接 employees 和 departments 表）。",
		Hint:         "INNER JOIN departments d ON e.department = d.name WHERE d.location = '北京'",
		Solution:     "SELECT e.name, e.salary FROM employees e INNER JOIN departments d ON e.department = d.name WHERE d.location = '北京';",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT e.name, e.salary FROM employees e INNER JOIN departments d ON e.department = d.name WHERE d.location = '北京';",
	},
	{
		ID:           "ex-subquery",
		Title:        "高于平均工资",
		Category:     "05 SQL与迁移",
		Difficulty:   "高级",
		Order:        12,
		Description:  "查询工资高于公司平均工资的员工姓名、部门和工资。",
		Hint:         "使用子查询 SELECT AVG(salary) FROM employees",
		Solution:     "SELECT name, department, salary FROM employees WHERE salary > (SELECT AVG(salary) FROM employees);",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, department, salary FROM employees WHERE salary > (SELECT AVG(salary) FROM employees);",
	},
	{
		ID:           "ex-like",
		Title:        "模糊查询邮箱",
		Category:     "05 SQL与迁移",
		Difficulty:   "进阶",
		Order:        13,
		Description:  "查询所有邮箱以 @company.com 结尾的员工姓名和邮箱。",
		Hint:         "使用 LIKE '%@company.com'",
		Solution:     "SELECT name, email FROM employees WHERE email LIKE '%@company.com';",
		ValidateType: "result_match",
		ExpectedSQL:  "SELECT name, email FROM employees WHERE email LIKE '%@company.com';",
	},
	{
		ID:           "ex-case",
		Title:        "薪资分级",
		Category:     "05 SQL与迁移",
		Difficulty:   "高级",
		Order:        14,
		Description:  "查询所有员工的姓名和工资，并使用 CASE 将工资分为「高薪」(>=20000)、「中薪」(>=15000)、「一般」(>=10000) 和「低薪」(<10000) 四个等级。",
		Hint:         "使用 CASE WHEN ... THEN ... END AS 薪资等级",
		Solution:     "SELECT name, salary, CASE WHEN salary >= 20000 THEN '高薪' WHEN salary >= 15000 THEN '中薪' WHEN salary >= 10000 THEN '一般' ELSE '低薪' END AS 薪资等级 FROM employees;",
		ValidateType: "row_count",
		MinRows:      10,
	},
	{
		ID:           "ex-insert",
		Title:        "插入新员工",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        15,
		Description:  "向 employees 表中插入一名新员工：姓名为「新员工」，部门为「技术部」，工资为 16000，入职日期为 '2024-06-01'，邮箱为 'new@company.com'。",
		Hint:         "使用 INSERT INTO ... VALUES (...)",
		Solution:     "INSERT INTO employees (name, department, salary, hire_date, email) VALUES ('新员工', '技术部', 16000, '2024-06-01', 'new@company.com');",
		ValidateType: "contains",
	},
	{
		ID:           "ex-update",
		Title:        "涨工资",
		Category:     "05 SQL与迁移",
		Difficulty:   "入门",
		Order:        16,
		Description:  "将所有技术部员工的工资增加 2000。",
		Hint:         "使用 UPDATE ... SET salary = salary + 2000 WHERE ...",
		Solution:     "UPDATE employees SET salary = salary + 2000 WHERE department = '技术部';",
		ValidateType: "contains",
	},
}
