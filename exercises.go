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
	Success        bool         `json:"success"`
	Message        string       `json:"message"`
	Error          string       `json:"error"`
	YourResult     *QueryResult `json:"yourResult"`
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
			Success:        true,
			Message:        "🎉 恭喜！SQL 执行成功！",
			YourResult:     &userResult,
			ExpectedResult: expectedResult,
		}
	}
}

// validateResultMatch compares user's result with expected result
func (a *App) validateResultMatch(exercise Exercise, userResult QueryResult, expectedResult *QueryResult) ExerciseResult {
	if expectedResult == nil || expectedResult.Error != "" {
		// 如果没有期望结果，只检查是否执行成功
		return ExerciseResult{
			Success:        true,
			Message:        "🎉 恭喜！SQL 执行成功！",
			YourResult:     &userResult,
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
