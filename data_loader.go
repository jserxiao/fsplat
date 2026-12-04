package main

import (
	"encoding/json"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// CategoryInfo 表示一个分类的元数据
type CategoryInfo struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Color   string `json:"color"`
	BgColor string `json:"bgColor"`
}

//go:embed all:data
var embeddedData embed.FS

// lessonStore 管理课程和练习的加载与动态导入
type lessonStore struct {
	mu        sync.RWMutex
	lessons   []Lesson
	exercises []Exercise
	// 用户导入的额外数据目录
	userDataDir string
	// 动态分类（用户新增的）
	customCategories []CategoryInfo
}

var store = &lessonStore{}

// initDataStore 在启动时加载所有内置和用户导入的数据
func initDataStore() {
	store.userDataDir = getUserDataDir()
	store.loadCustomCategories()
	store.reload()
}

// getUserDataDir 返回用户级别的数据目录（用于导入的 JSON）
// 优先使用 exe 同级的 data_imported 目录，回退到用户主目录
func getUserDataDir() string {
	exePath, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exePath), "data_imported")
		os.MkdirAll(dir, 0755)
		return dir
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".wailsgo", "data_imported")
	os.MkdirAll(dir, 0755)
	return dir
}

// reload 重新加载所有课程和练习（内置 + 用户导入）
func (s *lessonStore) reload() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lessons = make([]Lesson, 0)
	s.exercises = make([]Exercise, 0)

	// 1. 加载内置课程
	s.loadEmbeddedLessons()
	s.loadEmbeddedExercises()

	// 2. 加载用户导入的课程
	s.loadUserLessons()
	s.loadUserExercises()

	// 3. 排序：按分类名称 → Order
	sort.SliceStable(s.lessons, func(i, j int) bool {
		if s.lessons[i].Category != s.lessons[j].Category {
			return s.lessons[i].Category < s.lessons[j].Category
		}
		return s.lessons[i].Order < s.lessons[j].Order
	})
	sort.SliceStable(s.exercises, func(i, j int) bool {
		if s.exercises[i].Category != s.exercises[j].Category {
			return s.exercises[i].Category < s.exercises[j].Category
		}
		return s.exercises[i].Order < s.exercises[j].Order
	})
}

// loadEmbeddedLessons 从嵌入的 data/lessons/*.json 加载课程
func (s *lessonStore) loadEmbeddedLessons() {
	entries, err := fs.ReadDir(embeddedData, "data/lessons")
	if err != nil {
		fmt.Println("读取嵌入课程目录失败:", err)
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := "data/lessons/" + entry.Name()
		data, err := embeddedData.ReadFile(path)
		if err != nil {
			fmt.Printf("读取课程文件 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		data = stripBOM(data)
		var items []Lesson
		if err := json.Unmarshal(data, &items); err != nil {
			fmt.Printf("解析课程文件 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		s.lessons = append(s.lessons, items...)
	}
}

// loadEmbeddedExercises 从嵌入的 data/exercises/*.json 加载练习
func (s *lessonStore) loadEmbeddedExercises() {
	entries, err := fs.ReadDir(embeddedData, "data/exercises")
	if err != nil {
		fmt.Println("读取嵌入练习目录失败:", err)
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := "data/exercises/" + entry.Name()
		data, err := embeddedData.ReadFile(path)
		if err != nil {
			fmt.Printf("读取练习文件 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		data = stripBOM(data)
		var items []Exercise
		if err := json.Unmarshal(data, &items); err != nil {
			fmt.Printf("解析练习文件 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		s.exercises = append(s.exercises, items...)
	}
}

// loadUserLessons 从用户目录加载额外课程
func (s *lessonStore) loadUserLessons() {
	lessonsDir := filepath.Join(s.userDataDir, "lessons")
	entries, err := os.ReadDir(lessonsDir)
	if err != nil {
		return // 目录可能不存在，正常
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(lessonsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		data = stripBOM(data)
		var items []Lesson
		if err := json.Unmarshal(data, &items); err != nil {
			fmt.Printf("解析用户课程 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		s.lessons = append(s.lessons, items...)
		fmt.Printf("已加载用户课程: %s (%d 节)\n", entry.Name(), len(items))
	}
}

// loadUserExercises 从用户目录加载额外练习
func (s *lessonStore) loadUserExercises() {
	exercisesDir := filepath.Join(s.userDataDir, "exercises")
	entries, err := os.ReadDir(exercisesDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(exercisesDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		data = stripBOM(data)
		var items []Exercise
		if err := json.Unmarshal(data, &items); err != nil {
			fmt.Printf("解析用户练习 %s 失败: %v\n", entry.Name(), err)
			continue
		}
		s.exercises = append(s.exercises, items...)
		fmt.Printf("已加载用户练习: %s (%d 题)\n", entry.Name(), len(items))
	}
}

// stripBOM 去除 UTF-8 BOM 头（如果存在），防止 JSON 解析失败
func stripBOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

// getCategoriesFile 返回自定义分类文件路径
func (s *lessonStore) getCategoriesFile() string {
	return filepath.Join(s.userDataDir, "categories.json")
}

// loadCustomCategories 加载用户自定义分类
func (s *lessonStore) loadCustomCategories() {
	path := s.getCategoriesFile()
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	json.Unmarshal(stripBOM(data), &s.customCategories)
	fmt.Printf("已加载 %d 个自定义分类\n", len(s.customCategories))
}

// getCustomCategories 返回用户自定义分类
func (s *lessonStore) getCustomCategories() []CategoryInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]CategoryInfo, len(s.customCategories))
	copy(result, s.customCategories)
	return result
}

// saveCustomCategory 保存一个自定义分类
func (s *lessonStore) saveCustomCategory(cat CategoryInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查是否已存在（同 key）
	found := false
	for i, c := range s.customCategories {
		if c.Key == cat.Key {
			s.customCategories[i] = cat
			found = true
			break
		}
	}
	if !found {
		s.customCategories = append(s.customCategories, cat)
	}

	// 写入文件
	path := s.getCategoriesFile()
	data, err := json.MarshalIndent(s.customCategories, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("已保存分类: %s (%s)\n", cat.Key, cat.Label)
	return nil
}

// getCategories 返回所有分类（内置 + 自定义）
func (s *lessonStore) getCategories() []CategoryInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 从嵌入的 JSON 文件加载内置分类
	builtin := s.loadBuiltinCategories()

	result := make([]CategoryInfo, len(builtin))
	copy(result, builtin)
	result = append(result, s.customCategories...)
	return result
}

// loadBuiltinCategories 从嵌入的 data/categories.json 加载内置分类
func (s *lessonStore) loadBuiltinCategories() []CategoryInfo {
	data, err := embeddedData.ReadFile("data/categories.json")
	if err != nil {
		fmt.Println("读取内置分类文件失败:", err)
		return nil
	}
	var cats []CategoryInfo
	if err := json.Unmarshal(stripBOM(data), &cats); err != nil {
		fmt.Println("解析内置分类文件失败:", err)
		return nil
	}
	return cats
}

// getLessons 返回所有课程（线程安全）
func (s *lessonStore) getLessons() []Lesson {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Lesson, len(s.lessons))
	copy(result, s.lessons)
	return result
}

// getExercises 返回所有练习（线程安全）
func (s *lessonStore) getExercises() []Exercise {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Exercise, len(s.exercises))
	copy(result, s.exercises)
	return result
}

// getLessonByID 按 ID 查找课程
func (s *lessonStore) getLessonByID(id string) Lesson {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.lessons {
		if l.ID == id {
			return l
		}
	}
	return Lesson{}
}

// getExerciseByID 按 ID 查找练习
func (s *lessonStore) getExerciseByID(id string) Exercise {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.exercises {
		if e.ID == id {
			return e
		}
	}
	return Exercise{}
}

// importLessonsFromJSON 从 JSON 字符串导入课程
// 返回导入数量和错误信息
func (s *lessonStore) importLessonsFromJSON(jsonStr string) (int, error) {
	var items []Lesson
	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return 0, fmt.Errorf("JSON 解析失败: %v", err)
	}
	if len(items) == 0 {
		return 0, fmt.Errorf("JSON 中没有课程数据")
	}

	// 保存到用户目录
	lessonsDir := filepath.Join(s.userDataDir, "lessons")
	os.MkdirAll(lessonsDir, 0755)

	// 用时间戳生成文件名
	filename := fmt.Sprintf("imported_%d.json", len(s.lessons)+len(items))
	path := filepath.Join(lessonsDir, filename)

	fileData, _ := json.MarshalIndent(items, "", "  ")
	if err := os.WriteFile(path, fileData, 0644); err != nil {
		return 0, fmt.Errorf("保存文件失败: %v", err)
	}

	// 重新加载
	s.reload()

	return len(items), nil
}

// saveLesson 保存或更新单个课程到用户数据目录
// 如果该课程已存在（同 ID），则更新；否则新建
func (s *lessonStore) saveLesson(lesson Lesson) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	lessonsDir := filepath.Join(s.userDataDir, "lessons")
	os.MkdirAll(lessonsDir, 0755)

	// 生成文件名：用分类名 + ID 简化
	catSafe := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			return '_'
		}
		return r
	}, lesson.Category)
	filename := fmt.Sprintf("%s.json", catSafe)
	path := filepath.Join(lessonsDir, filename)

	// 读取现有文件中的课程（如果文件已存在）
	var existing []Lesson
	if data, err := os.ReadFile(path); err == nil {
		json.Unmarshal(stripBOM(data), &existing)
	}

	// 更新或添加
	found := false
	for i, l := range existing {
		if l.ID == lesson.ID {
			existing[i] = lesson
			found = true
			break
		}
	}
	if !found {
		existing = append(existing, lesson)
	}

	// 写回文件
	fileData, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}
	if err := os.WriteFile(path, fileData, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	// 更新内存中的课程列表
	updated := false
	for i, l := range s.lessons {
		if l.ID == lesson.ID {
			s.lessons[i] = lesson
			updated = true
			break
		}
	}
	if !updated {
		s.lessons = append(s.lessons, lesson)
	}

	fmt.Printf("已保存课程: %s (分类: %s)\n", lesson.ID, lesson.Category)
	return nil
}

// deleteLesson 删除一个课程，并清理其他课程中指向它的 linksTo
func (s *lessonStore) deleteLesson(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 从内存中删除
	found := false
	for i, l := range s.lessons {
		if l.ID == id {
			s.lessons = append(s.lessons[:i], s.lessons[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("课程 %s 不存在", id)
	}

	// 清理内存中其他课程的 linksTo 中对该 id 的引用
	for i := range s.lessons {
		if len(s.lessons[i].LinksTo) > 0 {
			filtered := make([]string, 0, len(s.lessons[i].LinksTo))
			for _, lid := range s.lessons[i].LinksTo {
				if lid != id {
					filtered = append(filtered, lid)
				}
			}
			s.lessons[i].LinksTo = filtered
		}
	}

	// 从用户数据文件中删除（检查所有用户 JSON 文件），同时清理 linksTo
	lessonsDir := filepath.Join(s.userDataDir, "lessons")
	entries, _ := os.ReadDir(lessonsDir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(lessonsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var items []Lesson
		if err := json.Unmarshal(stripBOM(data), &items); err != nil {
			continue
		}
		modified := false
		// 删除该课程
		for i, l := range items {
			if l.ID == id {
				items = append(items[:i], items[i+1:]...)
				modified = true
				break
			}
		}
		// 清理其他课程的 linksTo
		for i := range items {
			if len(items[i].LinksTo) > 0 {
				origLen := len(items[i].LinksTo)
				filtered := make([]string, 0, origLen)
				for _, lid := range items[i].LinksTo {
					if lid != id {
						filtered = append(filtered, lid)
					}
				}
				if len(filtered) != origLen {
					items[i].LinksTo = filtered
					modified = true
				}
			}
		}
		if modified {
			if len(items) == 0 {
				os.Remove(path)
			} else {
				fileData, _ := json.MarshalIndent(items, "", "  ")
				os.WriteFile(path, fileData, 0644)
			}
		}
	}

	fmt.Printf("已删除课程: %s (已清理关联引用)\n", id)
	return nil
}

// deleteCustomCategory 删除一个自定义分类，并删除该分类下所有课程，同时清理其他课程的 linksTo
func (s *lessonStore) deleteCustomCategory(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 找到分类
	catLabel := ""
	found := false
	for i, c := range s.customCategories {
		if c.Key == key {
			catLabel = c.Label
			s.customCategories = append(s.customCategories[:i], s.customCategories[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("分类 %s 不存在或为内置分类（不可删除）", key)
	}

	// 找到该分类下所有课程 ID
	var idsToDelete []string
	for _, l := range s.lessons {
		if l.Category == catLabel {
			idsToDelete = append(idsToDelete, l.ID)
		}
	}

	// 从内存中删除该分类的课程
	remaining := make([]Lesson, 0, len(s.lessons))
	for _, l := range s.lessons {
		if l.Category != catLabel {
			remaining = append(remaining, l)
		}
	}
	s.lessons = remaining

	// 清理内存中其他课程的 linksTo
	idSet := make(map[string]bool)
	for _, id := range idsToDelete {
		idSet[id] = true
	}
	for i := range s.lessons {
		if len(s.lessons[i].LinksTo) > 0 {
			filtered := make([]string, 0, len(s.lessons[i].LinksTo))
			for _, lid := range s.lessons[i].LinksTo {
				if !idSet[lid] {
					filtered = append(filtered, lid)
				}
			}
			s.lessons[i].LinksTo = filtered
		}
	}

	// 从用户数据文件中删除该分类的课程并清理 linksTo
	lessonsDir := filepath.Join(s.userDataDir, "lessons")
	entries, _ := os.ReadDir(lessonsDir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(lessonsDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var items []Lesson
		if err := json.Unmarshal(stripBOM(data), &items); err != nil {
			continue
		}
		modified := false
		// 删除该分类的课程
		filtered := make([]Lesson, 0, len(items))
		for _, l := range items {
			if l.Category == catLabel {
				modified = true
			} else {
				filtered = append(filtered, l)
			}
		}
		items = filtered
		// 清理 linksTo
		for i := range items {
			if len(items[i].LinksTo) > 0 {
				origLen := len(items[i].LinksTo)
				newLinks := make([]string, 0, origLen)
				for _, lid := range items[i].LinksTo {
					if !idSet[lid] {
						newLinks = append(newLinks, lid)
					}
				}
				if len(newLinks) != origLen {
					items[i].LinksTo = newLinks
					modified = true
				}
			}
		}
		if modified {
			if len(items) == 0 {
				os.Remove(path)
			} else {
				fileData, _ := json.MarshalIndent(items, "", "  ")
				os.WriteFile(path, fileData, 0644)
			}
		}
	}

	// 更新自定义分类文件
	catPath := s.getCategoriesFile()
	catData, err := json.MarshalIndent(s.customCategories, "", "  ")
	if err == nil {
		os.WriteFile(catPath, catData, 0644)
	}

	fmt.Printf("已删除分类: %s (%s)，关联 %d 个课程已删除\n", key, catLabel, len(idsToDelete))
	return nil
}

// importExercisesFromJSON 从 JSON 字符串导入练习
func (s *lessonStore) importExercisesFromJSON(jsonStr string) (int, error) {
	var items []Exercise
	if err := json.Unmarshal([]byte(jsonStr), &items); err != nil {
		return 0, fmt.Errorf("JSON 解析失败: %v", err)
	}
	if len(items) == 0 {
		return 0, fmt.Errorf("JSON 中没有练习数据")
	}

	exercisesDir := filepath.Join(s.userDataDir, "exercises")
	os.MkdirAll(exercisesDir, 0755)

	filename := fmt.Sprintf("imported_%d.json", len(s.exercises)+len(items))
	path := filepath.Join(exercisesDir, filename)

	fileData, _ := json.MarshalIndent(items, "", "  ")
	if err := os.WriteFile(path, fileData, 0644); err != nil {
		return 0, fmt.Errorf("保存文件失败: %v", err)
	}

	s.reload()

	return len(items), nil
}
