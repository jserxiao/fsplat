package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ===== 数据结构 =====

// ApiService 定义一个自定义 API 服务
type ApiService struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Port        int          `json:"port"`
	Routes      []ApiRoute   `json:"routes"`
	Imports     []string     `json:"imports"`   // 额外的 import 包，如 "github.com/gin-gonic/gin"
	Middleware  []string     `json:"middleware"` // 中间件代码片段
	GlobalCode  string       `json:"globalCode"` // 全局变量/初始化代码
	EnvVars     []EnvVar     `json:"envVars"`   // 环境变量配置
	Status      string       `json:"status"`    // "stopped" | "running" | "error" | "compiling"
	PID         int          `json:"pid"`
	CreatedAt   string       `json:"createdAt"`
	UpdatedAt   string       `json:"updatedAt"`
	Logs        []ServiceLog `json:"logs"`
}

// EnvVar 环境变量键值对
type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// RouteParam 定义路由参数
type RouteParam struct {
	Name     string `json:"name"`     // 参数名，如 id、name
	Type     string `json:"type"`     // string / int / bool / float / json
	Location string `json:"location"` // query / path / body / header
	Required bool   `json:"required"` // 是否必填
	Default  string `json:"default"`  // 默认值
	Desc     string `json:"desc"`     // 参数描述
}

// ApiRoute 定义一条 API 路由
type ApiRoute struct {
	ID           string       `json:"id"`
	Method       string       `json:"method"`       // GET, POST, PUT, DELETE, PATCH
	Path         string       `json:"path"`         // /api/users/:id
	Handler      string       `json:"handler"`      // Go 代码片段，处理函数体
	Response     string       `json:"response"`     // 默认响应示例（用于文档）
	Desc         string       `json:"desc"`         // 接口描述
	Params       []RouteParam `json:"params"`       // 接口参数列表
	AutoValidate bool         `json:"autoValidate"` // 是否自动生成参数校验代码
}

// ServiceLog 服务运行日志
type ServiceLog struct {
	Time    string `json:"time"`
	Level   string `json:"level"`   // "info" | "error" | "warn"
	Message string `json:"message"`
}

// ServiceResult 操作结果
type ServiceResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// ServiceFileInfo 服务文件信息
type ServiceFileInfo struct {
	Name     string `json:"name"`     // 文件或目录名
	Path     string `json:"path"`     // 相对于服务目录的路径
	IsDir    bool   `json:"isDir"`    // 是否是目录
	Size     int64  `json:"size"`     // 文件大小（字节）
	Children []ServiceFileInfo `json:"children"` // 子文件（仅目录）
}

// ===== 服务管理器 =====

type apiServiceManager struct {
	mu       sync.RWMutex
	services map[string]*ApiService
	baseDir  string // 服务代码存放目录
}

var apiMgr = &apiServiceManager{
	services: make(map[string]*ApiService),
}

// initApiServiceManager 初始化服务管理器
func initApiServiceManager() {
	exePath, err := os.Executable()
	if err == nil {
		apiMgr.baseDir = filepath.Join(filepath.Dir(exePath), ".api_services")
	} else {
		apiMgr.baseDir = filepath.Join(os.TempDir(), ".api_services")
	}
	os.MkdirAll(apiMgr.baseDir, 0755)

	// 加载已保存的服务配置
	apiMgr.loadServices()
}

// loadServices 从磁盘加载服务配置
func (m *apiServiceManager) loadServices() {
	configPath := filepath.Join(m.baseDir, "services.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return
	}
	var services []ApiService
	if err := json.Unmarshal(data, &services); err != nil {
		return
	}
	for i := range services {
		services[i].Status = "stopped"
		services[i].PID = 0
		m.services[services[i].ID] = &services[i]
	}
}

// saveServices 将服务配置保存到磁盘
// 注意：调用方必须 NOT 持有锁，或者使用 saveServicesLocked
func (m *apiServiceManager) saveServices() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.saveServicesLocked()
}

// saveServicesLocked 在已持有锁的情况下保存（内部使用）
func (m *apiServiceManager) saveServicesLocked() {
	services := make([]ApiService, 0, len(m.services))
	for _, svc := range m.services {
		// 去掉日志再保存（避免日志膨胀）
		clone := *svc
		clone.Logs = nil
		services = append(services, clone)
	}
	sort.Slice(services, func(i, j int) bool {
		return services[i].CreatedAt < services[j].CreatedAt
	})
	configPath := filepath.Join(m.baseDir, "services.json")
	data, _ := json.MarshalIndent(services, "", "  ")
	os.WriteFile(configPath, data, 0644)
}

// GetServices 返回所有服务（按创建时间排序）
func (m *apiServiceManager) GetServices() []ApiService {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]ApiService, 0, len(m.services))
	for _, svc := range m.services {
		result = append(result, *svc)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt < result[j].CreatedAt
	})
	return result
}

// GetService 按 ID 获取服务详情
func (m *apiServiceManager) GetService(id string) ApiService {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if svc, ok := m.services[id]; ok {
		return *svc
	}
	return ApiService{}
}

// CreateService 创建新的 API 服务
func (m *apiServiceManager) CreateService(name, description string, port int) ApiService {
	// 端口校验兜底
	if port < 1 || port > 65535 {
		port = 8080
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	id := fmt.Sprintf("svc_%d", time.Now().UnixNano())
	svc := &ApiService{
		ID:          id,
		Name:        name,
		Description: description,
		Port:        port,
		Status:      "stopped",
		CreatedAt:   time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt:   time.Now().Format("2006-01-02 15:04:05"),
		Routes:      []ApiRoute{},
		Imports:     []string{},
	}
	m.services[id] = svc
	m.saveServicesLocked()
	return *svc
}

// UpdateService 更新服务配置
func (m *apiServiceManager) UpdateService(svc ApiService) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.services[svc.ID]; !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	// 保留运行状态和 PID 和日志
	old := m.services[svc.ID]
	svc.Status = old.Status
	svc.PID = old.PID
	svc.Logs = old.Logs
	m.services[svc.ID] = &svc
	m.saveServicesLocked()

	// 如果服务代码目录已存在（说明之前已启动过），重新生成 main.go 同步到磁盘
	svcDir := filepath.Join(m.baseDir, svc.ID)
	if _, err := os.Stat(svcDir); err == nil {
		sourceCode := generateServiceCode(&svc)
		mainPath := filepath.Join(svcDir, "main.go")
		os.WriteFile(mainPath, []byte(sourceCode), 0644)
	}

	return ServiceResult{Success: true, Message: "服务配置已更新"}
}

// DeleteService 删除服务
func (m *apiServiceManager) DeleteService(id string) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	svc, ok := m.services[id]
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}

	// 如果服务正在运行，先停止
	if svc.PID > 0 {
		m.stopProcess(svc.PID)
	}

	// 删除服务代码目录
	svcDir := filepath.Join(m.baseDir, id)
	os.RemoveAll(svcDir)

	delete(m.services, id)
	m.saveServicesLocked()
	return ServiceResult{Success: true, Message: "服务已删除"}
}

// AddRoute 添加路由
func (m *apiServiceManager) AddRoute(serviceID string, route ApiRoute) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	svc, ok := m.services[serviceID]
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	if route.ID == "" {
		route.ID = fmt.Sprintf("route_%d", time.Now().UnixNano())
	}
	svc.Routes = append(svc.Routes, route)
	svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	m.saveServicesLocked()
	return ServiceResult{Success: true, Message: "路由已添加", Error: route.ID}
}

// UpdateRoute 更新路由
func (m *apiServiceManager) UpdateRoute(serviceID string, route ApiRoute) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	svc, ok := m.services[serviceID]
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	for i, r := range svc.Routes {
		if r.ID == route.ID {
			svc.Routes[i] = route
			svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
			m.saveServicesLocked()
			return ServiceResult{Success: true, Message: "路由已更新"}
		}
	}
	return ServiceResult{Error: "路由不存在"}
}

// DeleteRoute 删除路由
func (m *apiServiceManager) DeleteRoute(serviceID, routeID string) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	svc, ok := m.services[serviceID]
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	for i, r := range svc.Routes {
		if r.ID == routeID {
			svc.Routes = append(svc.Routes[:i], svc.Routes[i+1:]...)
			svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
			m.saveServicesLocked()
			return ServiceResult{Success: true, Message: "路由已删除"}
		}
	}
	return ServiceResult{Error: "路由不存在"}
}

// addLog 添加日志（线程安全，会自行加锁）
func (m *apiServiceManager) addLog(svcID string, level, msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addLogLocked(svcID, level, msg)
}

// addLogLocked 在已持有锁的情况下添加日志（内部使用）
func (m *apiServiceManager) addLogLocked(svcID string, level, msg string) {
	svc, ok := m.services[svcID]
	if !ok {
		return
	}
	svc.Logs = append(svc.Logs, ServiceLog{
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: msg,
	})
	// 保留最近 100 条
	if len(svc.Logs) > 100 {
		svc.Logs = svc.Logs[len(svc.Logs)-100:]
	}
}

// stopProcess 停止进程
func (m *apiServiceManager) stopProcess(pid int) {
	if pid <= 0 {
		return
	}
	// Windows: taskkill
	cmd := exec.Command("taskkill", "/F", "/PID", fmt.Sprintf("%d", pid), "/T")
	cmd.Run()
}

// StartService 编译并启动服务
func (m *apiServiceManager) StartService(id string) ServiceResult {
	m.mu.Lock()
	svc, ok := m.services[id]
	m.mu.Unlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	if svc.Status == "running" {
		return ServiceResult{Error: "服务已在运行中"}
	}
	if len(svc.Routes) == 0 {
		return ServiceResult{Error: "请先添加至少一条路由"}
	}
	if svc.Port < 1 || svc.Port > 65535 {
		return ServiceResult{Error: fmt.Sprintf("端口号 %d 无效，必须在 1-65535 之间", svc.Port)}
	}

	// 设置编译中状态
	m.mu.Lock()
	svc.Status = "compiling"
	m.mu.Unlock()
	m.addLog(id, "info", "开始编译服务...")

	// 生成 Go 源码
	svcDir := filepath.Join(m.baseDir, id)
	os.MkdirAll(svcDir, 0755)

	sourceCode := generateServiceCode(svc)
	mainPath := filepath.Join(svcDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(sourceCode), 0644); err != nil {
		m.mu.Lock()
		svc.Status = "error"
		m.mu.Unlock()
		m.addLog(id, "error", "写入源码失败: "+err.Error())
		return ServiceResult{Error: "写入源码失败: " + err.Error()}
	}

	// 写 go.mod
	modContent := fmt.Sprintf("module apiservice_%s\n\ngo 1.21\n", strings.ReplaceAll(id, "-", "_"))
	modPath := filepath.Join(svcDir, "go.mod")
	os.WriteFile(modPath, []byte(modContent), 0644)

	// go mod tidy 下载依赖
	m.addLog(id, "info", "下载依赖包 (go mod tidy)...")
	tidyCmd := exec.Command("go", "mod", "tidy")
	tidyCmd.Dir = svcDir
	tidyOutput, tidyErr := tidyCmd.CombinedOutput()
	if tidyErr != nil {
		m.addLog(id, "error", "go mod tidy 失败: "+string(tidyOutput))
		// 不直接返回，有些包可能不需要 tidy
	} else {
		m.addLog(id, "info", "依赖下载完成")
	}

	// 编译
	m.addLog(id, "info", "正在编译...")
	exePath := filepath.Join(svcDir, "server.exe")
	buildCmd := exec.Command("go", "build", "-o", exePath, ".")
	buildCmd.Dir = svcDir
	buildOutput, buildErr := buildCmd.CombinedOutput()
	if buildErr != nil {
		errMsg := string(buildOutput)
		m.mu.Lock()
		svc.Status = "error"
		m.mu.Unlock()
		m.addLog(id, "error", "编译失败:\n"+errMsg)
		return ServiceResult{Error: "编译失败:\n" + errMsg}
	}
	m.addLog(id, "info", "编译成功")

	// 启动
	m.addLog(id, "info", fmt.Sprintf("启动服务，端口 %d ...", svc.Port))
	runCmd := exec.Command(exePath)
	runCmd.Dir = svcDir
	// 设置环境变量
	if len(svc.EnvVars) > 0 {
		env := os.Environ()
		for _, ev := range svc.EnvVars {
			if ev.Key != "" {
				env = append(env, ev.Key+"="+ev.Value)
			}
		}
		runCmd.Env = env
	}
	runCmd.Stdout = &serviceLogWriter{svcID: id, mgr: m, level: "info"}
	runCmd.Stderr = &serviceLogWriter{svcID: id, mgr: m, level: "info"}

	// Windows 下隐藏 cmd 窗口
	runCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}

	if err := runCmd.Start(); err != nil {
		m.mu.Lock()
		svc.Status = "error"
		m.mu.Unlock()
		m.addLog(id, "error", "启动失败: "+err.Error())
		return ServiceResult{Error: "启动失败: " + err.Error()}
	}

	m.mu.Lock()
	svc.Status = "running"
	svc.PID = runCmd.Process.Pid
	m.addLogLocked(id, "info", fmt.Sprintf("服务已启动，PID=%d，监听 :%d", runCmd.Process.Pid, svc.Port))
	m.saveServicesLocked()
	m.mu.Unlock()

	// 后台监控进程退出
	go func(pid int, svcID string) {
		runCmd.Wait()
		m.mu.Lock()
		if s, ok := m.services[svcID]; ok {
			s.Status = "stopped"
			s.PID = 0
		}
		m.mu.Unlock()
		m.addLog(svcID, "warn", "服务进程已退出")
		m.saveServices()
	}(runCmd.Process.Pid, id)

	return ServiceResult{Success: true, Message: fmt.Sprintf("服务已启动，监听 :%d", svc.Port)}
}

// StopService 停止服务
func (m *apiServiceManager) StopService(id string) ServiceResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	svc, ok := m.services[id]
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	if svc.PID <= 0 {
		svc.Status = "stopped"
		return ServiceResult{Success: true, Message: "服务未在运行"}
	}

	m.stopProcess(svc.PID)
	svc.Status = "stopped"
	svc.PID = 0
	m.addLogLocked(id, "info", "服务已停止")
	m.saveServicesLocked()
	return ServiceResult{Success: true, Message: "服务已停止"}
}

// StopAllServices 停止所有运行中的服务（应用关闭时调用）
func (m *apiServiceManager) StopAllServices() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, svc := range m.services {
		if svc.PID > 0 {
			m.stopProcess(svc.PID)
			svc.Status = "stopped"
			svc.PID = 0
		}
	}
	m.saveServicesLocked()
}

// TestService 测试某条路由（发送请求）
func (m *apiServiceManager) TestService(id, method, path string) ServiceResult {
	m.mu.RLock()
	svc, ok := m.services[id]
	m.mu.RUnlock()
	if !ok || svc.Status != "running" {
		return ServiceResult{Error: "服务未运行"}
	}

	url := fmt.Sprintf("http://localhost:%d%s", svc.Port, path)
	var cmd *exec.Cmd
	switch strings.ToUpper(method) {
	case "GET":
		cmd = exec.Command("curl", "-s", "-w", "\n[HTTP %{http_code}]", url)
	case "POST":
		cmd = exec.Command("curl", "-s", "-X", "POST", "-w", "\n[HTTP %{http_code}]", url)
	case "PUT":
		cmd = exec.Command("curl", "-s", "-X", "PUT", "-w", "\n[HTTP %{http_code}]", url)
	case "DELETE":
		cmd = exec.Command("curl", "-s", "-X", "DELETE", "-w", "\n[HTTP %{http_code}]", url)
	default:
		cmd = exec.Command("curl", "-s", "-w", "\n[HTTP %{http_code}]", url)
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ServiceResult{Error: "请求失败: " + err.Error() + "\n" + string(output)}
	}
	return ServiceResult{Success: true, Message: string(output)}
}

// GetServiceLogs 获取服务日志
func (m *apiServiceManager) GetServiceLogs(id string) []ServiceLog {
	m.mu.RLock()
	defer m.mu.RUnlock()
	svc, ok := m.services[id]
	if !ok {
		return nil
	}
	return svc.Logs
}

// ===== 文件管理 =====

// GetServiceFiles 获取服务目录下的文件树
func (m *apiServiceManager) GetServiceFiles(serviceID string) []ServiceFileInfo {
	m.mu.RLock()
	_, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return nil
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	return buildFileTree(svcDir, "")
}

// buildFileTree 递归构建文件树
func buildFileTree(baseDir, relPath string) []ServiceFileInfo {
	fullPath := filepath.Join(baseDir, relPath)
	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil
	}
	var result []ServiceFileInfo
	for _, entry := range entries {
		// 跳过编译产物
		name := entry.Name()
		if name == "server.exe" || strings.HasSuffix(name, ".exe") {
			continue
		}
		childRel := name
		if relPath != "" {
			childRel = relPath + "/" + name
		}
		info := ServiceFileInfo{
			Name: name,
			Path: childRel,
			IsDir: entry.IsDir(),
		}
		if entry.IsDir() {
			info.Children = buildFileTree(baseDir, childRel)
		} else {
			stat, _ := entry.Info()
			if stat != nil {
				info.Size = stat.Size()
			}
		}
		result = append(result, info)
	}
	return result
}

// ReadServiceFile 读取服务文件内容
func (m *apiServiceManager) ReadServiceFile(serviceID, filePath string) ServiceResult {
	m.mu.RLock()
	_, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	fullPath := filepath.Join(svcDir, filePath)
	// 安全检查：确保路径在服务目录内
	if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(svcDir)) {
		return ServiceResult{Error: "非法路径"}
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return ServiceResult{Error: "读取文件失败: " + err.Error()}
	}
	return ServiceResult{Success: true, Message: string(data)}
}

// SaveServiceFile 保存服务文件内容
func (m *apiServiceManager) SaveServiceFile(serviceID, filePath, content string) ServiceResult {
	m.mu.RLock()
	svc, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	fullPath := filepath.Join(svcDir, filePath)
	// 安全检查：确保路径在服务目录内
	if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(svcDir)) {
		return ServiceResult{Error: "非法路径"}
	}
	// 确保目录存在
	os.MkdirAll(filepath.Dir(fullPath), 0755)
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return ServiceResult{Error: "保存文件失败: " + err.Error()}
	}

	// 如果保存的是 main.go，从文件内容反向解析路由 handler 同步到内存
	wasRunning := false
	if strings.HasSuffix(filePath, "main.go") {
		m.mu.Lock()
		syncRoutesFromCode(svc, content)
		svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
		m.saveServicesLocked()
		wasRunning = svc.Status == "running"
		if wasRunning {
			svc.Status = "compiling"
		}
		m.mu.Unlock()
	} else {
		m.mu.Lock()
		svc.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
		m.saveServicesLocked()
		wasRunning = svc.Status == "running"
		if wasRunning {
			svc.Status = "compiling"
		}
		m.mu.Unlock()
	}

	// 如果服务正在运行，保存后自动重启
	if wasRunning {
		m.addLog(serviceID, "info", "文件已保存，正在重启服务...")
		go func() {
			// 先停止旧进程
			m.mu.RLock()
			pid := svc.PID
			m.mu.RUnlock()
			if pid > 0 {
				m.stopProcess(pid)
			}
			// 重新启动
			m.StartService(serviceID)
		}()
		return ServiceResult{Success: true, Message: "文件已保存，服务正在重启..."}
	}

	return ServiceResult{Success: true, Message: "文件已保存"}
}

// CreateServiceFile 创建文件或目录
func (m *apiServiceManager) CreateServiceFile(serviceID, filePath string, isDir bool) ServiceResult {
	m.mu.RLock()
	_, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	fullPath := filepath.Join(svcDir, filePath)
	// 安全检查：确保路径在服务目录内
	if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(svcDir)) {
		return ServiceResult{Error: "非法路径"}
	}
	// 检查是否已存在
	if _, err := os.Stat(fullPath); err == nil {
		return ServiceResult{Error: "文件或目录已存在"}
	}
	if isDir {
		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return ServiceResult{Error: "创建目录失败: " + err.Error()}
		}
	} else {
		// 确保父目录存在
		os.MkdirAll(filepath.Dir(fullPath), 0755)
		if err := os.WriteFile(fullPath, []byte(""), 0644); err != nil {
			return ServiceResult{Error: "创建文件失败: " + err.Error()}
		}
	}
	return ServiceResult{Success: true, Message: "创建成功"}
}

// DeleteServiceFile 删除文件或目录
func (m *apiServiceManager) DeleteServiceFile(serviceID, filePath string) ServiceResult {
	m.mu.RLock()
	_, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	fullPath := filepath.Join(svcDir, filePath)
	// 安全检查：确保路径在服务目录内
	if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(svcDir)) {
		return ServiceResult{Error: "非法路径"}
	}
	// 不允许删除 main.go 和 go.mod
	if filePath == "main.go" || filePath == "go.mod" || filePath == "go.sum" {
		return ServiceResult{Error: "不允许删除核心文件"}
	}
	if err := os.RemoveAll(fullPath); err != nil {
		return ServiceResult{Error: "删除失败: " + err.Error()}
	}
	return ServiceResult{Success: true, Message: "删除成功"}
}

// RenameServiceFile 重命名文件或目录
func (m *apiServiceManager) RenameServiceFile(serviceID, oldPath, newName string) ServiceResult {
	m.mu.RLock()
	_, ok := m.services[serviceID]
	m.mu.RUnlock()
	if !ok {
		return ServiceResult{Error: "服务不存在"}
	}
	svcDir := filepath.Join(m.baseDir, serviceID)
	oldFullPath := filepath.Join(svcDir, oldPath)
	// 安全检查
	if !strings.HasPrefix(filepath.Clean(oldFullPath), filepath.Clean(svcDir)) {
		return ServiceResult{Error: "非法路径"}
	}
	// 不允许重命名核心文件
	if oldPath == "main.go" || oldPath == "go.mod" || oldPath == "go.sum" {
		return ServiceResult{Error: "不允许重命名核心文件"}
	}
	// 检查源文件是否存在
	if _, err := os.Stat(oldFullPath); err != nil {
		return ServiceResult{Error: "文件不存在"}
	}
	// 构建新路径
	dir := filepath.Dir(oldFullPath)
	newFullPath := filepath.Join(dir, newName)
	// 检查目标是否已存在
	if _, err := os.Stat(newFullPath); err == nil {
		return ServiceResult{Error: "目标名称已存在"}
	}
	if err := os.Rename(oldFullPath, newFullPath); err != nil {
		return ServiceResult{Error: "重命名失败: " + err.Error()}
	}
	return ServiceResult{Success: true, Message: "重命名成功"}
}

// ===== Wails 绑定方法 =====

func (a *App) GetApiServices() []ApiService {
	return apiMgr.GetServices()
}

func (a *App) GetApiService(id string) ApiService {
	return apiMgr.GetService(id)
}

func (a *App) CreateApiService(name string, description string, port int) ApiService {
	return apiMgr.CreateService(name, description, port)
}

func (a *App) UpdateApiService(svc ApiService) ServiceResult {
	return apiMgr.UpdateService(svc)
}

func (a *App) DeleteApiService(id string) ServiceResult {
	return apiMgr.DeleteService(id)
}

func (a *App) StartApiService(id string) ServiceResult {
	return apiMgr.StartService(id)
}

func (a *App) StopApiService(id string) ServiceResult {
	return apiMgr.StopService(id)
}

func (a *App) TestApiRoute(id string, method string, path string) ServiceResult {
	return apiMgr.TestService(id, method, path)
}

func (a *App) GetApiServiceLogs(id string) []ServiceLog {
	return apiMgr.GetServiceLogs(id)
}

func (a *App) GetServiceFiles(serviceID string) []ServiceFileInfo {
	return apiMgr.GetServiceFiles(serviceID)
}

func (a *App) ReadServiceFile(serviceID string, filePath string) ServiceResult {
	return apiMgr.ReadServiceFile(serviceID, filePath)
}

func (a *App) SaveServiceFile(serviceID string, filePath string, content string) ServiceResult {
	return apiMgr.SaveServiceFile(serviceID, filePath, content)
}

func (a *App) CreateServiceFile(serviceID string, filePath string, isDir bool) ServiceResult {
	return apiMgr.CreateServiceFile(serviceID, filePath, isDir)
}

func (a *App) DeleteServiceFile(serviceID string, filePath string) ServiceResult {
	return apiMgr.DeleteServiceFile(serviceID, filePath)
}

func (a *App) RenameServiceFile(serviceID string, oldPath string, newName string) ServiceResult {
	return apiMgr.RenameServiceFile(serviceID, oldPath, newName)
}

// ===== 日志写入器 =====

type serviceLogWriter struct {
	svcID string
	mgr   *apiServiceManager
	level string
}

func (w *serviceLogWriter) Write(p []byte) (n int, err error) {
	msg := strings.TrimSpace(string(p))
	if msg != "" {
		w.mgr.addLog(w.svcID, w.level, msg)
	}
	return len(p), nil
}
