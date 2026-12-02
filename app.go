package main

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

// App struct
type App struct {
	ctx context.Context
	mu  sync.Mutex
	db  *sql.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.initDatabase()
	initDataStore()
	initApiServiceManager()
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	// 停止所有运行中的自定义服务
	apiMgr.StopAllServices()
	if a.db != nil {
		a.db.Close()
	}
}

// initDatabase initializes the in-memory SQLite database with sample data
func (a *App) initDatabase() {
	var err error
	// 使用内存数据库，每次启动都是全新的
	a.db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		fmt.Println("Failed to open database:", err)
		return
	}

	// 创建示例表并插入数据
	a.seedData()
}

// QueryResult represents the result of a SQL query
type QueryResult struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Affected int64          `json:"affected"`
	Message  string         `json:"message"`
	Error    string         `json:"error"`
}

// ExecResult represents the result of a SQL exec statement
type ExecResult struct {
	Affected int64  `json:"affected"`
	Message  string `json:"message"`
	Error    string `json:"error"`
}

// ExecuteSQL executes a SQL statement and returns the result
func (a *App) ExecuteSQL(query string) QueryResult {
	a.mu.Lock()
	defer a.mu.Unlock()

	result := QueryResult{}

	if query == "" {
		result.Error = "SQL 语句不能为空"
		return result
	}

	// 先尝试以 Query 方式执行（SELECT 语句）
	rows, err := a.db.Query(query)
	if err != nil {
		// 如果 Query 失败，尝试 Exec（INSERT/UPDATE/DELETE/CREATE 等）
		res, execErr := a.db.Exec(query)
		if execErr != nil {
			result.Error = fmt.Sprintf("SQL 执行错误: %s", execErr.Error())
			return result
		}
		affected, _ := res.RowsAffected()
		result.Affected = affected
		result.Message = fmt.Sprintf("语句执行成功，影响 %d 行", affected)
		return result
	}
	defer rows.Close()

	// 获取列信息
	columns, err := rows.Columns()
	if err != nil {
		result.Error = fmt.Sprintf("获取列信息失败: %s", err.Error())
		return result
	}
	result.Columns = columns

	// 读取行数据
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			result.Error = fmt.Sprintf("读取数据失败: %s", err.Error())
			return result
		}

		// 将每个值转换为可 JSON 序列化的格式
		row := make([]interface{}, len(values))
		for i, v := range values {
			row[i] = normalizeValue(v)
		}
		result.Rows = append(result.Rows, row)
	}

	result.Message = fmt.Sprintf("查询成功，返回 %d 行", len(result.Rows))
	return result
}

// ResetDatabase resets the database to the initial state
func (a *App) ResetDatabase() ExecResult {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db != nil {
		a.db.Close()
	}

	var err error
	a.db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		return ExecResult{Error: fmt.Sprintf("重置数据库失败: %s", err.Error())}
	}

	a.seedData()

	return ExecResult{
		Affected: 0,
		Message:  "数据库已重置为初始状态",
	}
}

// GetTableList returns a list of all tables in the database
func (a *App) GetTableList() QueryResult {
	return a.ExecuteSQL("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
}

// GetTableSchema returns the schema of a specific table
func (a *App) GetTableSchema(tableName string) QueryResult {
	return a.ExecuteSQL(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
}

// GetTableData returns all data from a specific table
func (a *App) GetTableData(tableName string) QueryResult {
	return a.ExecuteSQL(fmt.Sprintf("SELECT * FROM %s LIMIT 100", tableName))
}

// normalizeValue converts database values to JSON-serializable formats
func normalizeValue(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	default:
		return val
	}
}
