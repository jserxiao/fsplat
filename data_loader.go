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

//go:embed all:data
var embeddedData embed.FS

// lessonStore 管理课程和练习的加载与动态导入
type lessonStore struct {
	mu        sync.RWMutex
	lessons   []Lesson
	exercises []Exercise
	// 用户导入的额外数据目录
	userDataDir string
}

var store = &lessonStore{}

// initDataStore 在启动时加载所有内置和用户导入的数据
func initDataStore() {
	store.userDataDir = getUserDataDir()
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
