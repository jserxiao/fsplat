package main

import (
	"fmt"
)

// Lesson represents a SQL lesson (also serves as knowledge-network node)
type Lesson struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Category     string         `json:"category"`
	Difficulty   string         `json:"difficulty"`
	Order        int            `json:"order"`
	Description  string         `json:"description"`
	Content      string         `json:"content"`
	Example      string         `json:"example"`
	// 知识网络扩展字段（课程学习视图不使用，知识网络视图使用）
	Label        string         `json:"label,omitempty"`
	LinksTo      []string       `json:"linksTo,omitempty"`
	CodeExamples []CodeExample  `json:"codeExamples,omitempty"`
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

// SaveLessonResult represents the result of saving a lesson
type SaveLessonResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// SaveLesson saves a single lesson (create or update) to a JSON file
func (a *App) SaveLesson(lesson Lesson) SaveLessonResult {
	if lesson.ID == "" {
		return SaveLessonResult{Error: " lesson ID 不能为空"}
	}

	err := store.saveLesson(lesson)
	if err != nil {
		return SaveLessonResult{Error: err.Error(), Message: "保存失败"}
	}

	return SaveLessonResult{
		Success: true,
		Message: fmt.Sprintf("课程 %s 已保存", lesson.ID),
	}
}

// DeleteLesson deletes a lesson by ID
func (a *App) DeleteLesson(id string) SaveLessonResult {
	if id == "" {
		return SaveLessonResult{Error: " lesson ID 不能为空"}
	}

	err := store.deleteLesson(id)
	if err != nil {
		return SaveLessonResult{Error: err.Error(), Message: "删除失败"}
	}

	return SaveLessonResult{
		Success: true,
		Message: fmt.Sprintf("课程 %s 已删除", id),
	}
}

// GetCategories returns all categories (builtin + custom)
func (a *App) GetCategories() []CategoryInfo {
	return store.getCategories()
}

// SaveCategory saves a custom category
func (a *App) SaveCategory(cat CategoryInfo) SaveLessonResult {
	if cat.Key == "" || cat.Label == "" {
		return SaveLessonResult{Error: "分类 key 和 label 不能为空"}
	}

	err := store.saveCustomCategory(cat)
	if err != nil {
		return SaveLessonResult{Error: err.Error(), Message: "保存失败"}
	}

	return SaveLessonResult{
		Success: true,
		Message: fmt.Sprintf("分类 %s 已保存", cat.Label),
	}
}

// DeleteCategory deletes a custom category by key.
// Also deletes all lessons under that category and cleans linksTo references.
func (a *App) DeleteCategory(key string) SaveLessonResult {
	if key == "" {
		return SaveLessonResult{Error: "分类 key 不能为空"}
	}

	err := store.deleteCustomCategory(key)
	if err != nil {
		return SaveLessonResult{Error: err.Error(), Message: "删除失败"}
	}

	return SaveLessonResult{
		Success: true,
		Message: fmt.Sprintf("分类 %s 已删除", key),
	}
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
