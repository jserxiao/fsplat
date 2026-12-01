// export_tool.go - 一次性数据导出工具
// 运行方式: go run . -export
// 它会读取所有硬编码的 Lesson/Exercise，序列化为 JSON 文件输出到 data/ 目录
// 然后主程序改为从 JSON 文件加载，此文件可保留或删除

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// runExport 把所有硬编码的 Lesson 和 Exercise 导出为 JSON 文件
func runExport() {
	// 导出课程
	exportLessons("data/lessons", "01_数据建模.json", lessonsModeling)
	exportLessons("data/lessons", "02_并发与幂等.json", lessonsConcurrency)
	exportLessons("data/lessons", "03_API设计.json", lessonsAPI)
	exportLessons("data/lessons", "04_认证与授权.json", lessonsAuth)
	exportLessons("data/lessons", "05a_SQL基础.json", lessonsFundamentals)
	exportLessons("data/lessons", "05b_表设计与约束.json", lessonsDesign)
	exportLessons("data/lessons", "05c_企业级DDL变更.json", lessonsEnterprise)
	exportLessons("data/lessons", "05d_数据操作与进阶.json", lessons)
	exportLessons("data/lessons", "06_部署与环境.json", lessonsOps)
	exportLessons("data/lessons", "07_可观测.json", lessonsObservability)
	exportLessons("data/lessons", "08_安全.json", lessonsSecurity)

	// 导出练习
	exportExercises("data/exercises", "05a_基础练习.json", exercises)
	exportExercises("data/exercises", "05b_进阶练习.json", exercisesExtra)
	exportExercises("data/exercises", "05c_企业级DDL练习.json", exercisesEnterprise)

	println("✅ 全部导出完成！")
}

func exportLessons(dir, filename string, data []Lesson) {
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, filename)
	f, err := os.Create(path)
	if err != nil {
		println("创建文件失败:", path, err.Error())
		return
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(data); err != nil {
		println("编码失败:", path, err.Error())
		return
	}
	println("已导出:", path)
}

func exportExercises(dir, filename string, data []Exercise) {
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, filename)
	f, err := os.Create(path)
	if err != nil {
		println("创建文件失败:", path, err.Error())
		return
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(data); err != nil {
		println("编码失败:", path, err.Error())
		return
	}
	println("已导出:", path)
}

// 检测命令行参数，如果是 -export 模式则运行导出后退出
// 使用 os.Args 检测而非 flag.Parse()，避免干扰 Wails 的参数处理
func init() {
	for _, arg := range os.Args[1:] {
		if arg == "-export" || arg == "--export" {
			runExport()
			os.Exit(0)
		}
	}
}
