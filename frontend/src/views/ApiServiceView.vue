<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Server, Plus, Play, Square, Trash2, Save, Route, Code2,
  Settings, ChevronRight, ChevronDown, Send, Terminal,
  Package, Globe, AlertCircle, CheckCircle2, Loader2, Copy, RefreshCw,
  LayoutTemplate, Folder, FolderOpen, FileCode, PanelRightClose, PanelRightOpen,
  FilePlus, FolderPlus, X
} from 'lucide-vue-next'
import {
  GetApiServices, GetApiService, CreateApiService, UpdateApiService,
  DeleteApiService, StartApiService, StopApiService, TestApiRoute,
  GetApiServiceLogs, GetServiceFiles, ReadServiceFile, SaveServiceFile,
  CreateServiceFile, DeleteServiceFile
} from '../../wailsjs/go/main/App'

const services = ref([])
const selectedService = ref(null)
const loading = ref(false)
const showCreateForm = ref(false)
const expandedRoutes = ref({})
const logs = ref([])
const testResult = ref(null)
const testingRoute = ref(null)
const logTimer = ref(null)

// ===== 文件管理状态 =====
const expandedServices = ref({})  // 记录哪些服务在列表中展开了文件树
const serviceFileTrees = ref({})  // 各服务的文件树数据
const currentFile = ref(null)      // 当前选中的文件路径
const currentFileContent = ref('') // 当前文件内容
const fileDirty = ref(false)       // 文件是否有未保存修改
const savingFile = ref(false)      // 正在保存文件
const expandedDirs = ref({})       // 文件树中展开的目录
const fileEditorCollapsed = ref(false)  // 文件编辑器是否折叠
const logPanelCollapsed = ref(false)    // 日志面板是否折叠
const fileEditorVisible = ref(true)     // 文件编辑器是否可见
const logPanelVisible = ref(true)       // 日志面板是否可见
const sourceCodeMode = ref(false)       // 源代码编辑模式（vs 配置模式）
const selectedFolder = ref('')          // 当前选中的文件夹（空表示选中了文件）
const showCreateFileDialog = ref(false) // 新建文件对话框
const createFileType = ref('file')     // file 或 folder
const createFileName = ref('')          // 新建文件名
const showImportPicker = ref(false)     // 导入包选择器
const contextMenu = ref({ visible: false, x: 0, y: 0, dirPath: '', svcId: '' }) // 文件夹右键菜单

// 新建服务表单
const newService = ref({
  name: '',
  description: '',
  port: 8080,
})

// 新建路由表单
const newRoute = ref({
  method: 'GET',
  path: '/api/hello',
  handler: '',
  desc: '',
})

const methods = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH']

// 接口模板
const routeTemplates = [
  {
    label: 'GET - 返回 JSON',
    method: 'GET',
    path: '/api/hello',
    desc: '返回简单 JSON',
    handler: '// 返回 JSON 响应\n// 可用: w (http.ResponseWriter), r (*http.Request)\n// 可用: jsonResp(w, data), parseJSON(r)\njsonResp(w, map[string]interface{}{\n\t\"message\": \"Hello World\",\n\t\"success\": true,\n\t\"time\":    time.Now().Format(\"2006-01-02 15:04:05\"),\n})',
  },
  {
    label: 'GET - 查询参数',
    method: 'GET',
    path: '/api/search',
    desc: '读取 URL 查询参数',
    handler: '// 从 URL 读取查询参数 ?q=keyword&page=1\nq := r.URL.Query().Get(\"q\")\npage := r.URL.Query().Get(\"page\")\nif q == \"\" {\n\tjsonResp(w, map[string]interface{}{\"error\": \"缺少参数 q\"}, http.StatusBadRequest)\n\treturn\n}\njsonResp(w, map[string]interface{}{\n\t\"query\":     q,\n\t\"page\":      page,\n\t\"results\":   []string{},\n\t\"success\":   true,\n})',
  },
  {
    label: 'GET - 路径参数',
    method: 'GET',
    path: '/api/users/:id',
    desc: '读取路径参数 :id',
    handler: '// 路径参数 :id 会被解析到 r.URL.Path 中\n// 对于 /api/users/123，通过路径分割提取\nparts := strings.Split(strings.Trim(r.URL.Path, \"/\"), \"/\")\nid := \"\"\nif len(parts) >= 3 {\n\tid = parts[2]\n}\nif id == \"\" {\n\tjsonResp(w, map[string]interface{}{\"error\": \"缺少 ID\"}, http.StatusBadRequest)\n\treturn\n}\njsonResp(w, map[string]interface{}{\n\t\"id\":      id,\n\t\"name\":    \"用户\" + id,\n\t\"success\": true,\n})',
  },
  {
    label: 'GET - 列表分页',
    method: 'GET',
    path: '/api/users',
    desc: '分页列表',
    handler: '// 分页参数 ?page=1&size=10\npageStr := r.URL.Query().Get(\"page\")\nsizeStr := r.URL.Query().Get(\"size\")\npage := 1\nsize := 10\nif pageStr != \"\" {\n\tpage, _ = strconv.Atoi(pageStr)\n}\nif sizeStr != \"\" {\n\tsize, _ = strconv.Atoi(sizeStr)\n}\n// 模拟数据\nusers := []map[string]interface{}{\n\t{\"id\": 1, \"name\": \"张三\"},\n\t{\"id\": 2, \"name\": \"李四\"},\n\t{\"id\": 3, \"name\": \"王五\"},\n}\njsonResp(w, map[string]interface{}{\n\t\"data\":       users,\n\t\"page\":       page,\n\t\"size\":       size,\n\t\"total\":      len(users),\n\t\"success\":    true,\n})',
  },
  {
    label: 'POST - 接收 JSON',
    method: 'POST',
    path: '/api/users',
    desc: '创建资源',
    handler: '// 解析请求体 JSON\nbody, err := parseJSON(r)\nif err != nil {\n\tjsonResp(w, map[string]interface{}{\"error\": \"JSON 解析失败\"}, http.StatusBadRequest)\n\treturn\n}\nname := \"\"\nif v, ok := body[\"name\"]; ok {\n\tname = fmt.Sprintf(\"%v\", v)\n}\nif name == \"\" {\n\tjsonResp(w, map[string]interface{}{\"error\": \"缺少 name 字段\"}, http.StatusBadRequest)\n\treturn\n}\njsonResp(w, map[string]interface{}{\n\t\"id\":      time.Now().Unix(),\n\t\"name\":    name,\n\t\"message\": \"创建成功\",\n\t\"success\": true,\n}, http.StatusCreated)\n}',
  },
  {
    label: 'POST - 表单提交',
    method: 'POST',
    path: '/api/login',
    desc: '表单登录',
    handler: '// 解析表单数据\nr.ParseForm()\nusername := r.FormValue(\"username\")\npassword := r.FormValue(\"password\")\nif username == \"\" || password == \"\" {\n\tjsonResp(w, map[string]interface{}{\n\t\t\"error\":   \"用户名和密码不能为空\",\n\t}, http.StatusBadRequest)\n\treturn\n}\n// 模拟验证\nif username == \"admin\" && password == \"123456\" {\n\tjsonResp(w, map[string]interface{}{\n\t\t\"token\":   \"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...\",\n\t\t\"message\": \"登录成功\",\n\t\t\"success\": true,\n\t})\n} else {\n\tjsonResp(w, map[string]interface{}{\n\t\t\"error\": \"用户名或密码错误\",\n\t}, http.StatusUnauthorized)\n}',
  },
  {
    label: 'POST - 文件上传',
    method: 'POST',
    path: '/api/upload',
    desc: '文件上传',
    handler: '// 限制上传大小 10MB\nr.ParseMultipartForm(10 << 20)\nfile, header, err := r.FormFile(\"file\")\nif err != nil {\n\tjsonResp(w, map[string]interface{}{\"error\": \"未找到上传文件\"}, http.StatusBadRequest)\n\treturn\n}\ndefer file.Close()\njsonResp(w, map[string]interface{}{\n\t\"filename\": header.Filename,\n\t\"size\":     header.Size,\n\t\"message\":  \"上传成功\",\n\t\"success\":  true,\n})',
  },
  {
    label: 'PUT - 更新资源',
    method: 'PUT',
    path: '/api/users/:id',
    desc: '更新用户',
    handler: '// 路径参数提取\nparts := strings.Split(strings.Trim(r.URL.Path, \"/\"), \"/\")\nid := \"\"\nif len(parts) >= 3 {\n\tid = parts[2]\n}\nif id == \"\" {\n\tjsonResp(w, map[string]interface{}{\"error\": \"缺少 ID\"}, http.StatusBadRequest)\n\treturn\n}\nbody, err := parseJSON(r)\nif err != nil {\n\tjsonResp(w, map[string]interface{}{\"error\": \"JSON 解析失败\"}, http.StatusBadRequest)\n\treturn\n}\njsonResp(w, map[string]interface{}{\n\t\"id\":      id,\n\t\"data\":     body,\n\t\"message\": \"更新成功\",\n\t\"success\": true,\n})',
  },
  {
    label: 'DELETE - 删除资源',
    method: 'DELETE',
    path: '/api/users/:id',
    desc: '删除用户',
    handler: 'parts := strings.Split(strings.Trim(r.URL.Path, \"/\"), \"/\")\nid := \"\"\nif len(parts) >= 3 {\n\tid = parts[2]\n}\nif id == \"\" {\n\tjsonResp(w, map[string]interface{}{\"error\": \"缺少 ID\"}, http.StatusBadRequest)\n\treturn\n}\njsonResp(w, map[string]interface{}{\n\t\"id\":      id,\n\t\"message\": \"删除成功\",\n\t\"success\": true,\n})',
  },
]

onMounted(async () => {
  window.addEventListener('click', closeContextMenu)
  await loadServices()
})

onUnmounted(() => {
  if (logTimer.value) clearInterval(logTimer.value)
  window.removeEventListener('click', closeContextMenu)
})

async function loadServices() {
  loading.value = true
  try {
    services.value = await GetApiServices() || []
    if (services.value.length > 0 && !selectedService.value) {
      await selectService(services.value[0].id)
    }
  } catch (e) {
    console.error('加载服务失败:', e)
  } finally {
    loading.value = false
  }
}

async function selectService(id) {
  selectedService.value = await GetApiService(id)
  logs.value = await GetApiServiceLogs(id) || []
  testResult.value = null
  sourceCodeMode.value = false
  // 自动展开文件树并加载 main.go
  expandedServices.value[id] = true
  await loadServiceFiles(id)
  await selectFile(id, 'main.go')
  // 如果服务在运行，启动日志轮询
  startLogPolling()
}

function startLogPolling() {
  if (logTimer.value) clearInterval(logTimer.value)
  if (selectedService.value && selectedService.value.status === 'running') {
    logTimer.value = setInterval(async () => {
      if (selectedService.value) {
        logs.value = await GetApiServiceLogs(selectedService.value.id) || []
        // 刷新状态
        const svc = await GetApiService(selectedService.value.id)
        selectedService.value = svc
        if (svc.status !== 'running') {
          clearInterval(logTimer.value)
          logTimer.value = null
        }
      }
    }, 2000)
  }
}

async function createService() {
  if (!newService.value.name.trim()) return
  const port = parseInt(newService.value.port)
  if (!port || port < 1 || port > 65535) {
    alert('端口号必须在 1-65535 之间')
    return
  }
  try {
    const svc = await CreateApiService(
      newService.value.name,
      newService.value.description,
      port
    )
    showCreateForm.value = false
    newService.value = { name: '', description: '', port: 8080 }
    await loadServices()
    await selectService(svc.id)
  } catch (e) {
    console.error('创建服务失败:', e)
  }
}

async function saveService() {
  if (!selectedService.value) return
  const result = await UpdateApiService(selectedService.value)
  if (result.error) {
    alert(result.error)
  }
  await loadServices()
  // 轻量刷新：只更新服务状态，不重置编辑模式
  const svcId = selectedService.value.id
  selectedService.value = await GetApiService(svcId)
  await loadServiceFiles(svcId)
  // 配置保存后 main.go 会被后端重新生成，强制刷新源代码内容
  if (currentFile.value) {
    fileDirty.value = false
    await refreshCurrentFileContent()
  }
}

// 刷新当前打开的文件内容
async function refreshCurrentFileContent() {
  if (!currentFile.value) return
  try {
    const result = await ReadServiceFile(selectedService.value.id, currentFile.value)
    if (!result.error) {
      currentFileContent.value = result.message
    }
  } catch (e) {
    console.error('刷新文件内容失败:', e)
  }
}

async function deleteService() {
  if (!selectedService.value) return
  if (!confirm('确定删除此服务？所有代码将被清除。')) return
  await DeleteApiService(selectedService.value.id)
  selectedService.value = null
  await loadServices()
}

async function startService() {
  if (!selectedService.value) return
  const port = parseInt(selectedService.value.port)
  if (!port || port < 1 || port > 65535) {
    alert('端口号必须在 1-65535 之间，请修改后重试')
    return
  }
  // 先保存
  await saveService()
  const result = await StartApiService(selectedService.value.id)
  if (result.error) {
    alert(result.error)
  }
  // 轻量刷新：只更新服务状态和日志，不重置编辑模式
  const svcId = selectedService.value.id
  selectedService.value = await GetApiService(svcId)
  logs.value = await GetApiServiceLogs(svcId) || []
  await loadServiceFiles(svcId)
  startLogPolling()
}

async function stopService() {
  if (!selectedService.value) return
  const svcId = selectedService.value.id
  await StopApiService(svcId)
  // 轻量刷新：只更新服务状态和日志，不重置编辑模式
  selectedService.value = await GetApiService(svcId)
  logs.value = await GetApiServiceLogs(svcId) || []
}

function addRoute() {
  if (!selectedService.value) return
  const route = {
    id: 'route_' + Date.now(),
    method: newRoute.value.method,
    path: newRoute.value.path,
    handler: newRoute.value.handler || '// 默认返回 JSON\njsonResp(w, map[string]interface{}{\n\t\"message\": \"Hello World\",\n\t\"success\": true,\n})',
    desc: newRoute.value.desc,
    response: '',
  }
  selectedService.value.routes = selectedService.value.routes || []
  selectedService.value.routes.push(route)
  // 自动展开新路由
  expandedRoutes.value[route.id] = true
  newRoute.value = { method: 'GET', path: '/api/hello', handler: '', desc: '' }
}

function applyTemplate(tpl) {
  if (!selectedService.value) return
  newRoute.value = {
    method: tpl.method,
    path: tpl.path,
    handler: tpl.handler,
    desc: tpl.desc,
  }
  // 直接添加到路由列表
  const route = {
    id: 'route_' + Date.now(),
    method: tpl.method,
    path: tpl.path,
    handler: tpl.handler,
    desc: tpl.desc,
    response: '',
  }
  selectedService.value.routes = selectedService.value.routes || []
  selectedService.value.routes.push(route)
  expandedRoutes.value[route.id] = true
}

function removeRoute(idx) {
  if (!selectedService.value) return
  selectedService.value.routes.splice(idx, 1)
}

function toggleRoute(id) {
  expandedRoutes.value[id] = !expandedRoutes.value[id]
}

async function testRoute(route) {
  if (!selectedService.value || selectedService.value.status !== 'running') {
    testResult.value = { error: '请先启动服务' }
    return
  }
  testingRoute.value = route.id
  try {
    const result = await TestApiRoute(selectedService.value.id, route.method, route.path)
    testResult.value = result
  } catch (e) {
    testResult.value = { error: String(e) }
  } finally {
    testingRoute.value = null
  }
}

function addImport() {
  if (!selectedService.value) return
  selectedService.value.imports = selectedService.value.imports || []
  selectedService.value.imports.push('')
}

function removeImport(idx) {
  selectedService.value.imports.splice(idx, 1)
}

function copyCode() {
  if (!testResult.value) return
  navigator.clipboard.writeText(testResult.value.message || testResult.value.error || '')
}

// ===== 文件管理逻辑 =====

// 展开/收起服务文件树
async function toggleServiceFiles(svcId) {
  expandedServices.value[svcId] = !expandedServices.value[svcId]
  if (expandedServices.value[svcId]) {
    await loadServiceFiles(svcId)
  }
}

// 加载服务文件树
async function loadServiceFiles(svcId) {
  try {
    const tree = await GetServiceFiles(svcId) || []
    serviceFileTrees.value[svcId] = tree
  } catch (e) {
    console.error('加载文件列表失败:', e)
    serviceFileTrees.value[svcId] = []
  }
}

// 展开/收起目录，同时选中该文件夹
function toggleDir(path) {
  expandedDirs.value[path] = !expandedDirs.value[path]
  if (expandedDirs.value[path]) {
    // 展开时选中该文件夹
    selectedFolder.value = path
    currentFile.value = null
    fileDirty.value = false
  }
}

// 选择文件并读取内容
async function selectFile(svcId, filePath) {
  if (fileDirty.value && !confirm('当前文件有未保存的修改，是否切换？')) return
  currentFile.value = filePath
  currentFileSelect.value = filePath
  selectedFolder.value = ''
  fileDirty.value = false
  fileEditorVisible.value = true
  try {
    const result = await ReadServiceFile(svcId, filePath)
    if (result.error) {
      currentFileContent.value = ''
      alert(result.error)
      return
    }
    currentFileContent.value = result.message
  } catch (e) {
    console.error('读取文件失败:', e)
    currentFileContent.value = ''
  }
}

// 文件内容变更
function onFileContentChange() {
  fileDirty.value = true
}

// 保存文件
async function saveCurrentFile() {
  if (!selectedService.value || !currentFile.value) return
  savingFile.value = true
  try {
    const wasRunning = selectedService.value.status === 'running'
    const result = await SaveServiceFile(
      selectedService.value.id,
      currentFile.value,
      currentFileContent.value
    )
    if (result.error) {
      alert(result.error)
    } else {
      fileDirty.value = false
      // 刷新文件树
      await loadServiceFiles(selectedService.value.id)
      // 刷新服务详情（路由 handler 已被后端从 main.go 反向解析同步）
      const svc = await GetApiService(selectedService.value.id)
      selectedService.value = svc

      // 如果服务之前在运行，轮询等待重启完成
      if (wasRunning) {
        startLogPolling()
      }
    }
  } catch (e) {
    console.error('保存文件失败:', e)
    alert('保存文件失败: ' + String(e))
  } finally {
    savingFile.value = false
  }
}

// 关闭文件编辑器
function closeFileEditor() {
  fileEditorVisible.value = false
}

// 切换源代码/配置模式
async function toggleSourceCodeMode() {
  if (sourceCodeMode.value) {
    // 从源代码切回配置模式
    sourceCodeMode.value = false
  } else {
    // 从配置切到源代码模式：加载当前选中文件（默认 main.go）
    if (!currentFile.value) {
      await selectFile(selectedService.value.id, 'main.go')
    }
    sourceCodeMode.value = true
  }
}

// 当前文件选择下拉框
const currentFileSelect = ref('main.go')

// 扁平化文件列表（排除目录和 main.go，只列出 .go 文件）
const flatFileList = computed(() => {
  if (!selectedService.value) return []
  const tree = serviceFileTrees.value[selectedService.value.id]
  if (!tree) return []
  const files = []
  function collect(nodes) {
    for (const node of nodes) {
      if (!node.isDir && node.name.endsWith('.go') && node.path !== 'main.go') {
        files.push(node)
      }
      if (node.isDir && node.children) collect(node.children)
    }
  }
  collect(tree)
  return files
})

// 文件下拉选择变化
async function onFileSelectChange() {
  if (!selectedService.value) return
  if (fileDirty.value && !confirm('当前文件有未保存的修改，是否切换？')) {
    currentFileSelect.value = currentFile.value || 'main.go'
    return
  }
  await selectFile(selectedService.value.id, currentFileSelect.value)
}

// 切换日志面板显示
function toggleLogPanel() {
  logPanelVisible.value = !logPanelVisible.value
  if (logPanelVisible.value) {
    logPanelCollapsed.value = false
  }
}

// 文件夹右键菜单
function onDirContextMenu(e, svcId, dirPath) {
  e.preventDefault()
  e.stopPropagation()
  contextMenu.value = {
    visible: true,
    x: e.clientX,
    y: e.clientY,
    dirPath,
    svcId,
  }
}

function closeContextMenu() {
  contextMenu.value.visible = false
}

// 从右键菜单新建文件/文件夹（在指定目录下）
function createInDir(type) {
  const dirPath = contextMenu.value.dirPath
  contextMenu.value.visible = false
  createFileType.value = type
  // 如果是根目录（空字符串），直接输入文件名；否则带上目录前缀
  createFileName.value = dirPath ? dirPath + '/' : ''
  showCreateFileDialog.value = true
}

// 新建文件对话框
function openCreateFileDialog(type) {
  createFileType.value = type
  createFileName.value = ''
  showCreateFileDialog.value = true
}

// 确认新建文件
async function confirmCreateFile() {
  if (!createFileName.value.trim() || !selectedService.value) return
  const svcId = selectedService.value.id
  const fileName = createFileName.value.trim()
  const isDir = createFileType.value === 'folder'
  const result = await CreateServiceFile(svcId, fileName, isDir)
  if (result.error) {
    alert(result.error)
    return
  }
  showCreateFileDialog.value = false
  await loadServiceFiles(svcId)
  // 如果是文件，自动打开
  if (!isDir) {
    await selectFile(svcId, fileName)
  }
}

// 删除文件
async function deleteServiceFile(filePath) {
  if (!selectedService.value) return
  if (!confirm(`确定删除 "${filePath}" ？`)) return
  const svcId = selectedService.value.id
  const result = await DeleteServiceFile(svcId, filePath)
  if (result.error) {
    alert(result.error)
    return
  }
  // 如果删除的是当前打开的文件，清空编辑器
  if (currentFile.value === filePath) {
    currentFile.value = null
    currentFileContent.value = ''
    fileDirty.value = false
  }
  await loadServiceFiles(svcId)
}

// 当前服务的文件树（用于导入包选择器）
const currentFileTree = computed(() => {
  if (!selectedService.value) return []
  return serviceFileTrees.value[selectedService.value.id] || []
})

// 导入包选择器：从文件树中选择自定义包
function openImportPicker() {
  if (!selectedService.value) return
  // 确保文件树已加载
  if (!serviceFileTrees.value[selectedService.value.id]) {
    loadServiceFiles(selectedService.value.id)
  }
  showImportPicker.value = true
}

// 选择自定义包导入
function pickPackage(pkgPath) {
  if (!selectedService.value) return
  selectedService.value.imports = selectedService.value.imports || []
  // 避免重复添加
  if (selectedService.value.imports.includes(pkgPath)) {
    showImportPicker.value = false
    return
  }
  selectedService.value.imports.push(pkgPath)
  showImportPicker.value = false
}

const statusColor = computed(() => {
  if (!selectedService.value) return ''
  const s = selectedService.value.status
  if (s === 'running') return 'status-running'
  if (s === 'compiling') return 'status-compiling'
  if (s === 'error') return 'status-error'
  return 'status-stopped'
})

const serviceUrl = computed(() => {
  if (!selectedService.value || selectedService.value.status !== 'running') return ''
  return `http://localhost:${selectedService.value.port}`
})
</script>

<template>
  <div class="api-service-view">
    <!-- 左侧：服务列表 -->
    <div class="service-list-panel">
      <div class="panel-header">
        <h3><Server :size="16" /> 自定义服务</h3>
        <button class="btn btn-primary btn-sm" @click="showCreateForm = !showCreateForm">
          <Plus :size="14" /> 新建
        </button>
      </div>

      <!-- 新建表单 -->
      <div v-if="showCreateForm" class="create-form">
        <input v-model="newService.name" placeholder="服务名称" class="form-input" />
        <input v-model="newService.description" placeholder="描述（可选）" class="form-input" />
        <div class="form-row">
          <input v-model.number="newService.port" type="number" placeholder="端口" class="form-input port-input" />
          <button class="btn btn-success btn-sm" @click="createService">创建</button>
        </div>
      </div>

      <div class="service-list">
        <div v-if="loading" class="loading-text">
          <Loader2 :size="16" class="spin" /> 加载中...
        </div>
        <div v-else-if="services.length === 0" class="empty-text">
          暂无服务，点击「新建」创建
        </div>
        <div
          v-for="svc in services"
          :key="svc.id"
          :class="['service-item', { active: selectedService?.id === svc.id }]"
          @click="selectService(svc.id)"
        >
          <div class="service-item-header">
            <span class="service-name">{{ svc.name }}</span>
            <div class="service-item-right">
              <button
                class="expand-files-btn"
                :class="{ expanded: expandedServices[svc.id] }"
                @click.stop="toggleServiceFiles(svc.id)"
                :title="expandedServices[svc.id] ? '收起文件' : '查看文件'"
              >
                <component :is="expandedServices[svc.id] ? PanelRightClose : PanelRightOpen" :size="14" />
              </button>
              <span :class="['status-dot', svc.status]"></span>
            </div>
          </div>
          <div class="service-meta">
            <span>端口 {{ svc.port }}</span>
            <span>{{ svc.routes?.length || 0 }} 路由</span>
          </div>
          <!-- 文件树展开区域 -->
          <div v-if="expandedServices[svc.id]" class="file-tree-container" @click.stop @contextmenu.prevent="onDirContextMenu($event, svc.id, '')">
            <div class="file-tree-toolbar">
              <button class="file-tree-action-btn" @click.stop="openCreateFileDialog('file')" title="新建文件">
                <FilePlus :size="13" />
              </button>
              <button class="file-tree-action-btn" @click.stop="openCreateFileDialog('folder')" title="新建文件夹">
                <FolderPlus :size="13" />
              </button>
            </div>
            <div v-if="!serviceFileTrees[svc.id] || serviceFileTrees[svc.id].length === 0" class="file-tree-empty">
              暂无文件，点击上方按钮新建
            </div>
            <div v-else class="file-tree">
              <template v-for="node in serviceFileTrees[svc.id]" :key="node.path">
                <div
                  v-if="node.isDir"
                  class="file-node dir-node"
                  @click.stop="toggleDir(node.path)"
                  @contextmenu.prevent="onDirContextMenu($event, svc.id, node.path)"
                >
                  <component :is="expandedDirs[node.path] ? ChevronDown : ChevronRight" :size="13" />
                  <component :is="expandedDirs[node.path] ? FolderOpen : Folder" :size="13" />
                  <span>{{ node.name }}</span>
                  <button class="file-delete-btn" @click.stop="deleteServiceFile(node.path)" title="删除">
                    <Trash2 :size="11" />
                  </button>
                </div>
                <div v-else class="file-node file-leaf" @click.stop="selectFile(svc.id, node.path)">
                  <FileCode :size="13" />
                  <span :class="{ active: currentFile === node.path }">{{ node.name }}</span>
                  <button class="file-delete-btn" @click.stop="deleteServiceFile(node.path)" title="删除">
                    <Trash2 :size="11" />
                  </button>
                </div>
                <!-- 递归子节点 -->
                <div v-if="node.isDir && expandedDirs[node.path]" class="file-children">
                  <template v-for="child in node.children" :key="child.path">
                    <div
                      v-if="child.isDir"
                      class="file-node dir-node"
                      @click.stop="toggleDir(child.path)"
                      @contextmenu.prevent="onDirContextMenu($event, svc.id, child.path)"
                    >
                      <component :is="expandedDirs[child.path] ? ChevronDown : ChevronRight" :size="13" />
                      <component :is="expandedDirs[child.path] ? FolderOpen : Folder" :size="13" />
                      <span>{{ child.name }}</span>
                      <button class="file-delete-btn" @click.stop="deleteServiceFile(child.path)" title="删除">
                        <Trash2 :size="11" />
                      </button>
                    </div>
                    <div v-else class="file-node file-leaf" @click.stop="selectFile(svc.id, child.path)">
                      <FileCode :size="13" />
                      <span :class="{ active: currentFile === child.path }">{{ child.name }}</span>
                      <button class="file-delete-btn" @click.stop="deleteServiceFile(child.path)" title="删除">
                        <Trash2 :size="11" />
                      </button>
                    </div>
                  </template>
                </div>
              </template>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 右侧：服务详情编辑 -->
    <div v-if="selectedService" class="service-detail-panel">
      <!-- 顶部工具栏 -->
      <div class="detail-toolbar">
        <div class="toolbar-left">
          <h2>{{ selectedService.name }}</h2>
          <span :class="['status-badge', statusColor]">
            <component :is="selectedService.status === 'running' ? CheckCircle2 : selectedService.status === 'compiling' ? Loader2 : selectedService.status === 'error' ? AlertCircle : Server" :size="13" :class="{ spin: selectedService.status === 'compiling' }" />
            {{ selectedService.status }}
          </span>
          <span v-if="selectedService.pid" class="pid-badge">PID: {{ selectedService.pid }}</span>
        </div>
        <div class="toolbar-right">
          <button v-if="selectedService.status === 'running'" class="btn btn-danger btn-sm" @click="stopService">
            <Square :size="14" /> 停止
          </button>
          <button v-else class="btn btn-success btn-sm" @click="startService" :disabled="selectedService.status === 'compiling'">
            <Play :size="14" /> 启动
          </button>
          <button
            :class="['btn btn-sm', logPanelVisible ? 'btn-primary' : 'btn-ghost']"
            @click="toggleLogPanel"
            :disabled="logs.length === 0 && selectedService.status !== 'running'"
            title="运行日志"
          >
            日志
          </button>
          <button class="btn btn-ghost btn-sm" @click="deleteService">
            <Trash2 :size="14" /> 删除
          </button>
        </div>
      </div>

      <!-- 运行地址 -->
      <div v-if="serviceUrl" class="service-url-bar">
        <Globe :size="14" />
        <span>{{ serviceUrl }}</span>
        <span class="url-hint">健康检查: {{ serviceUrl }}/health</span>
      </div>

      <div class="detail-body">
        <!-- 基本信息 -->
        <div class="section">
          <div class="section-title"><Settings :size="14" /> 基本信息</div>
          <div class="form-grid">
            <div class="form-group">
              <label>服务名称</label>
              <input v-model="selectedService.name" class="form-input" />
            </div>
            <div class="form-group">
              <label>监听端口</label>
              <input v-model.number="selectedService.port" type="number" class="form-input" />
            </div>
            <div class="form-group full-width">
              <label>描述</label>
              <input v-model="selectedService.description" class="form-input" />
            </div>
          </div>
        </div>

        <!-- 当前文件栏 -->
        <div class="section current-file-bar">
          <div class="current-file-info">
            <component :is="selectedFolder ? Folder : FileCode" :size="14" />
            <span class="current-file-name">{{ selectedFolder || currentFile || 'main.go' }}</span>
            <span v-if="fileDirty" class="dirty-badge">未保存</span>
          </div>
          <div class="current-file-actions">
            <template v-if="!selectedFolder">
              <button
                :class="['btn btn-sm', sourceCodeMode ? 'btn-primary' : 'btn-ghost']"
                @click="toggleSourceCodeMode"
                :title="sourceCodeMode ? '切换到配置模式' : '切换到源代码模式'"
              >
                <Code2 :size="14" /> {{ sourceCodeMode ? '配置模式' : '源代码' }}
              </button>
              <!-- 配置模式：保存配置 -->
              <button
                v-if="!sourceCodeMode"
                class="btn btn-primary btn-sm"
                @click="saveService"
              >
                <Save :size="12" /> 保存
              </button>
              <!-- 源代码模式：保存文件 -->
              <button
                v-if="sourceCodeMode"
                class="btn btn-ghost btn-sm"
                @click="saveCurrentFile"
                :disabled="savingFile || !fileDirty"
              >
                <Save v-if="!savingFile" :size="12" /> 保存文件
              </button>
            </template>
          </div>
        </div>

        <!-- 选中文件夹时不展示配置/代码区域 -->
        <div v-if="selectedFolder" class="section folder-empty-section">
          <Folder :size="32" />
          <p>已选中文件夹: {{ selectedFolder }}</p>
          <p class="folder-hint">请在左侧文件树中选择文件进行编辑</p>
        </div>

        <!-- 源代码编辑模式 -->
        <div v-if="sourceCodeMode && !selectedFolder" class="section source-code-section">
          <textarea
            v-model="currentFileContent"
            class="code-textarea source-code-editor"
            @input="onFileContentChange"
            spellcheck="false"
          ></textarea>
        </div>

        <!-- 配置模式（导入包/全局代码/路由） -->
        <template v-if="!sourceCodeMode && !selectedFolder">
        <!-- 导入包 -->
        <div class="section">
          <div class="section-title">
            <Package :size="14" /> 导入包 (Go Imports)
            <button class="btn btn-ghost btn-sm add-btn" @click="addImport"><Plus :size="12" /> 手动添加</button>
            <button class="btn btn-ghost btn-sm" @click="openImportPicker"><FolderPlus :size="12" /> 从文件选择</button>
          </div>
          <div v-if="!selectedService.imports || selectedService.imports.length === 0" class="empty-hint">
            无额外导入包（标准库 net/http, encoding/json 等已内置）
          </div>
          <div v-for="(imp, idx) in selectedService.imports" :key="idx" class="import-row">
            <input v-model="selectedService.imports[idx]" class="form-input code-input" placeholder="github.com/gin-gonic/gin" />
            <button class="btn btn-ghost btn-sm" @click="removeImport(idx)"><Trash2 :size="12" /></button>
          </div>
        </div>

        <!-- 全局代码 -->
        <div class="section">
          <div class="section-title"><Code2 :size="14" /> 全局变量/初始化代码</div>
          <textarea
            v-model="selectedService.globalCode"
            class="code-textarea"
            placeholder="// 全局变量，如数据库连接、配置等&#10;var db *sql.DB&#10;// 或者初始化函数&#10;func init() {&#10;    // ...&#10;}"
            rows="5"
          ></textarea>
        </div>

        <!-- 路由列表 -->
        <div class="section">
          <div class="section-title"><Route :size="14" /> 接口路由 ({{ selectedService.routes?.length || 0 }})</div>

          <!-- 接口模板 -->
          <div class="templates-bar">
            <div class="templates-label">
              <LayoutTemplate :size="13" />
              <span>快速模板</span>
            </div>
            <div class="templates-list">
              <a
                v-for="tpl in routeTemplates"
                :key="tpl.label"
                class="template-chip"
                @click="applyTemplate(tpl)"
              >
                <span :class="['tpl-method', tpl.method.toLowerCase()]">{{ tpl.method }}</span>
                <span class="tpl-label">{{ tpl.label.replace(tpl.method + ' - ', '') }}</span>
              </a>
            </div>
          </div>

          <!-- 添加路由表单 -->
          <div class="add-route-form">
            <select v-model="newRoute.method" class="method-select">
              <option v-for="m in methods" :key="m" :value="m">{{ m }}</option>
            </select>
            <input v-model="newRoute.path" class="form-input path-input" placeholder="/api/users/:id" />
            <input v-model="newRoute.desc" class="form-input desc-input" placeholder="接口描述（可选）" />
            <button class="btn btn-primary btn-sm" @click="addRoute"><Plus :size="14" /> 添加</button>
          </div>

          <!-- 路由列表 -->
          <div v-if="!selectedService.routes || selectedService.routes.length === 0" class="empty-hint">
            暂无路由，添加第一条 API 吧
          </div>
          <div v-for="(route, idx) in selectedService.routes" :key="route.id" class="route-card">
            <div class="route-header" @click="toggleRoute(route.id)">
              <component :is="expandedRoutes[route.id] ? ChevronDown : ChevronRight" :size="16" />
              <span :class="['method-tag', route.method.toLowerCase()]">{{ route.method }}</span>
              <span class="route-path">{{ route.path }}</span>
              <span v-if="route.desc" class="route-desc">{{ route.desc }}</span>
              <div class="route-actions" @click.stop>
                <button
                  class="btn btn-ghost btn-sm"
                  @click="testRoute(route)"
                  :disabled="testingRoute === route.id || selectedService.status !== 'running'"
                  title="测试"
                >
                  <Send v-if="testingRoute !== route.id" :size="12" />
                  <Loader2 v-else :size="12" class="spin" />
                </button>
                <button class="btn btn-ghost btn-sm danger" @click="removeRoute(idx)"><Trash2 :size="12" /></button>
              </div>
            </div>
            <div v-if="expandedRoutes[route.id]" class="route-body">
              <label class="code-label">处理函数 (Go 代码)</label>
              <textarea
                v-model="route.handler"
                class="code-textarea handler-code"
                placeholder="// 在此编写 Go 处理代码&#10;// 可用变量: w (http.ResponseWriter), r (*http.Request)&#10;// 可用函数: jsonResp(w, data), parseJSON(r)&#10;jsonResp(w, map[string]interface{}{&#10;    &quot;message&quot;: &quot;Hello World&quot;,&#10;    &quot;success&quot;: true,&#10;})"
                rows="8"
              ></textarea>
            </div>
          </div>
        </div>

        <!-- 测试结果 -->
        <div v-if="testResult" class="section">
          <div class="section-title">
            <Terminal :size="14" /> 测试结果
            <button class="btn btn-ghost btn-sm" @click="copyCode"><Copy :size="12" /> 复制</button>
          </div>
          <pre :class="['test-output', testResult.error ? 'error-output' : '']">{{ testResult.error || testResult.message }}</pre>
        </div>
        </template>

      </div>

      <!-- 运行日志（固定底部） -->
      <div v-if="logPanelVisible && (selectedService.status === 'running' || logs.length > 0)" :class="['bottom-panel log-panel', { collapsed: logPanelCollapsed }]">
        <div class="bottom-panel-header" @click="logPanelCollapsed = !logPanelCollapsed">
          <component :is="logPanelCollapsed ? ChevronRight : ChevronDown" :size="14" />
          <span class="bottom-panel-title">运行日志</span>
          <button class="btn btn-ghost btn-sm bottom-panel-action" @click.stop="logs = []" title="清空">
            <RefreshCw :size="12" />
          </button>
          <button class="btn btn-ghost btn-sm bottom-panel-close" @click.stop="logPanelVisible = false" title="关闭">
            <X :size="14" />
          </button>
        </div>
        <div v-show="!logPanelCollapsed" class="bottom-panel-body log-container">
          <div v-for="(log, idx) in logs" :key="idx" :class="['log-line', log.level]">
            <span class="log-time">{{ log.time }}</span>
            <span class="log-level">[{{ log.level }}]</span>
            <span class="log-msg">{{ log.message }}</span>
          </div>
          <div v-if="logs.length === 0" class="log-empty">暂无日志</div>
        </div>
      </div>
    </div>

    <!-- 文件夹右键菜单 -->
    <div
      v-if="contextMenu.visible"
      class="context-menu"
      :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }"
      @click.stop
    >
      <div class="context-menu-item" @click="createInDir('file')">
        <FilePlus :size="14" />
        <span>新建文件</span>
      </div>
      <div class="context-menu-item" @click="createInDir('folder')">
        <FolderPlus :size="14" />
        <span>新建文件夹</span>
      </div>
      <div v-if="contextMenu.dirPath" class="context-menu-item danger" @click="deleteServiceFile(contextMenu.dirPath); closeContextMenu()">
        <Trash2 :size="14" />
        <span>删除文件夹</span>
      </div>
    </div>

    <!-- 新建文件对话框 -->
    <div v-if="showCreateFileDialog" class="modal-overlay" @click="showCreateFileDialog = false">
      <div class="modal-content" @click.stop>
        <h3>{{ createFileType === 'folder' ? '新建文件夹' : '新建文件' }}</h3>
        <input
          v-model="createFileName"
          class="form-input code-input"
          :placeholder="createFileType === 'folder' ? '文件夹名，如 utils' : '文件名，如 utils/helper.go'"
          @keyup.enter="confirmCreateFile"
          autofocus
        />
        <div class="modal-actions">
          <button class="btn btn-ghost btn-sm" @click="showCreateFileDialog = false">取消</button>
          <button class="btn btn-primary btn-sm" @click="confirmCreateFile">创建</button>
        </div>
      </div>
    </div>

    <!-- 导入包选择器 -->
    <div v-if="showImportPicker" class="modal-overlay" @click="showImportPicker = false">
      <div class="modal-content" @click.stop>
        <h3>从文件中选择自定义包</h3>
        <p class="modal-hint">选择目录（作为包导入）或 .go 文件，点击即可添加到导入列表</p>
        <div v-if="currentFileTree.length === 0" class="empty-hint">
          暂无可用文件或目录，请先在文件列表中创建
        </div>
        <div v-else class="package-tree">
          <template v-for="node in currentFileTree" :key="node.path">
            <!-- 一级目录 -->
            <div v-if="node.isDir" class="pkg-tree-node dir" @click.stop="toggleDir(node.path)">
              <component :is="expandedDirs[node.path] ? ChevronDown : ChevronRight" :size="13" />
              <Folder :size="14" />
              <span class="pkg-tree-name">{{ node.name }}</span>
              <button class="pkg-pick-btn" @click.stop="pickPackage('./' + node.path)" title="导入此包">导入</button>
            </div>
            <!-- 一级文件 -->
            <div v-else-if="node.name.endsWith('.go')" class="pkg-tree-node file" @click.stop="pickPackage('./' + node.path)">
              <span class="pkg-tree-indent"></span>
              <FileCode :size="14" />
              <span class="pkg-tree-name">{{ node.name }}</span>
            </div>
            <!-- 二级子节点 -->
            <div v-if="node.isDir && expandedDirs[node.path]" class="pkg-tree-children">
              <template v-for="child in node.children" :key="child.path">
                <div v-if="child.isDir" class="pkg-tree-node dir" @click.stop="toggleDir(child.path)">
                  <span class="pkg-tree-indent"></span>
                  <component :is="expandedDirs[child.path] ? ChevronDown : ChevronRight" :size="13" />
                  <Folder :size="14" />
                  <span class="pkg-tree-name">{{ child.name }}</span>
                  <button class="pkg-pick-btn" @click.stop="pickPackage('./' + child.path)" title="导入此包">导入</button>
                </div>
                <div v-else-if="child.name.endsWith('.go')" class="pkg-tree-node file" @click.stop="pickPackage('./' + child.path)">
                  <span class="pkg-tree-indent"></span>
                  <span class="pkg-tree-indent"></span>
                  <FileCode :size="14" />
                  <span class="pkg-tree-name">{{ child.name }}</span>
                </div>
              </template>
            </div>
          </template>
        </div>
        <div class="modal-actions">
          <button class="btn btn-ghost btn-sm" @click="showImportPicker = false">关闭</button>
        </div>
      </div>
    </div>

    <!-- 空状态 -->
    <div v-if="!selectedService" class="empty-detail">
      <Server :size="48" class="empty-icon" />
      <h3>自定义服务</h3>
      <p>可视化创建 Go HTTP 服务，支持自定义路由、导入包、编写处理函数</p>
      <button class="btn btn-primary" @click="showCreateForm = true">
        <Plus :size="16" /> 创建第一个服务
      </button>
    </div>
  </div>
</template>

<style scoped>
.api-service-view {
  display: flex;
  height: 100%;
  overflow: hidden;
}

/* 左侧服务列表 */
.service-list-panel {
  width: 260px;
  min-width: 260px;
  background: white;
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.panel-header {
  padding: 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--border-color);
}

.panel-header h3 {
  font-size: 15px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.create-form {
  padding: 12px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-row {
  display: flex;
  gap: 8px;
}

.port-input {
  width: 80px !important;
}

.service-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.loading-text, .empty-text {
  padding: 16px;
  text-align: center;
  color: var(--text-light);
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.service-item {
  padding: 12px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.2s;
  margin-bottom: 4px;
}

.service-item:hover {
  background: #f1f5f9;
}

.service-item.active {
  background: #eef2ff;
  border-left: 3px solid var(--primary);
}

.service-item-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.service-item-right {
  display: flex;
  align-items: center;
  gap: 6px;
}

/* 文件展开按钮 */
.expand-files-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  background: white;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.2s ease;
  flex-shrink: 0;
  padding: 0;
}

.expand-files-btn:hover {
  border-color: var(--primary);
  color: var(--primary);
  background: #eef2ff;
  transform: scale(1.08);
}

.expand-files-btn.expanded {
  border-color: var(--primary);
  color: white;
  background: var(--primary);
}

.expand-files-btn.expanded:hover {
  background: #4338ca;
}

/* 文件树容器 */
.file-tree-container {
  margin-top: 8px;
  padding: 8px;
  background: #f8fafc;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-color);
  max-height: 280px;
  overflow-y: auto;
}

.file-tree-toolbar {
  display: flex;
  gap: 4px;
  margin-bottom: 6px;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--border-color);
}

.file-tree-action-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--border-color);
  border-radius: 5px;
  background: white;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s;
  padding: 0;
}

.file-tree-action-btn:hover {
  border-color: var(--primary);
  color: var(--primary);
  background: #eef2ff;
}

.file-delete-btn {
  margin-left: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-light);
  cursor: pointer;
  transition: all 0.15s;
  padding: 0;
  opacity: 0;
}

.file-node:hover .file-delete-btn {
  opacity: 1;
}

.file-delete-btn:hover {
  background: #fee2e2;
  color: var(--danger);
}

.file-tree-empty {
  font-size: 12px;
  color: var(--text-light);
  text-align: center;
  padding: 12px 0;
}

.file-tree {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.file-node {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 6px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: background 0.15s;
  color: var(--text-secondary);
}

.file-node:hover {
  background: #e2e8f0;
}

.dir-node {
  font-weight: 600;
  color: var(--text-primary);
}

.file-leaf span.active {
  color: var(--primary);
  font-weight: 600;
}

.file-leaf span {
  font-family: "Fira Code", monospace;
}

.file-children {
  padding-left: 16px;
  display: flex;
  flex-direction: column;
  gap: 1px;
  border-left: 1px dashed var(--border-color);
  margin-left: 12px;
}

/* 文件编辑器 - 已移到底部面板 */
.file-editor-textarea {
  min-height: 300px;
  font-size: 13px !important;
  line-height: 1.65 !important;
  tab-size: 4;
  border: none !important;
  border-radius: 0 !important;
}

.dirty-badge {
  font-size: 11px;
  font-weight: 600;
  color: #fff;
  background: var(--warning);
  padding: 1px 8px;
  border-radius: 10px;
  margin-left: 4px;
}

.service-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.status-dot.running { background: var(--success); box-shadow: 0 0 6px var(--success); }
.status-dot.stopped { background: #cbd5e1; }
.status-dot.error { background: var(--danger); }
.status-dot.compiling { background: var(--warning); animation: pulse 1s infinite; }

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.service-meta {
  font-size: 12px;
  color: var(--text-light);
  margin-top: 4px;
  display: flex;
  gap: 12px;
}

/* 右侧详情 */
.service-detail-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.detail-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: white;
  border-bottom: 1px solid var(--border-color);
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.toolbar-left h2 {
  font-size: 18px;
  font-weight: 700;
}

.status-badge {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 10px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 600;
}

.status-running { background: #d1fae5; color: #065f46; }
.status-stopped { background: #f1f5f9; color: #64748b; }
.status-error { background: #fee2e2; color: #991b1b; }
.status-compiling { background: #fef3c7; color: #92400e; }

.pid-badge {
  font-size: 12px;
  color: var(--text-light);
  background: var(--bg-code);
  padding: 2px 8px;
  border-radius: 4px;
}

.toolbar-right {
  display: flex;
  gap: 8px;
}

.service-url-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 20px;
  background: #eef2ff;
  color: var(--primary);
  font-size: 13px;
  font-weight: 500;
  border-bottom: 1px solid var(--border-color);
}

.url-hint {
  margin-left: auto;
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 400;
}

.detail-body {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.section {
  background: white;
  border: 1px solid var(--border-color);
  border-radius: var(--radius);
  padding: 16px;
}

.section-title {
  font-size: 14px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
  color: var(--text-primary);
}

.add-btn {
  margin-left: auto;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-group label {
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 500;
}

.full-width {
  grid-column: span 2;
}

.form-input {
  padding: 8px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  font-size: 14px;
  outline: none;
  transition: border 0.2s;
  background: white;
}

.form-input:focus {
  border-color: var(--primary);
}

.code-input {
  font-family: "Fira Code", monospace;
  font-size: 13px;
}

.import-row {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

.code-textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  font-family: "Fira Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 1.6;
  resize: vertical;
  outline: none;
  background: #1e293b;
  color: #e2e8f0;
  border-color: #334155;
}

.code-textarea:focus {
  border-color: var(--primary);
}

.empty-hint {
  font-size: 13px;
  color: var(--text-light);
  padding: 8px 0;
}

/* 模板条 */
.templates-bar {
  margin-bottom: 12px;
}

.templates-label {
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 600;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.templates-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.template-chip {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border: 1px solid var(--border-color);
  border-radius: 16px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
  background: white;
  color: var(--text-secondary);
}

.template-chip:hover {
  border-color: var(--primary);
  background: #eef2ff;
  color: var(--primary);
}

.tpl-method {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 5px;
  border-radius: 3px;
}

.tpl-method.get { background: #d1fae5; color: #065f46; }
.tpl-method.post { background: #dbeafe; color: #1e40af; }
.tpl-method.put { background: #fef3c7; color: #92400e; }
.tpl-method.delete { background: #fee2e2; color: #991b1b; }
.tpl-method.patch { background: #ede9fe; color: #5b21b6; }

/* 路由 */
.add-route-form {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.method-select {
  padding: 6px 10px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  font-size: 13px;
  font-weight: 600;
  background: white;
  outline: none;
}

.path-input {
  flex: 1;
  font-family: "Fira Code", monospace !important;
}

.desc-input {
  width: 180px !important;
}

.route-card {
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  margin-bottom: 8px;
  overflow: hidden;
}

.route-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  cursor: pointer;
  transition: background 0.2s;
}

.route-header:hover {
  background: #f8fafc;
}

.method-tag {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 3px;
  min-width: 50px;
  text-align: center;
}

.method-tag.get { background: #d1fae5; color: #065f46; }
.method-tag.post { background: #dbeafe; color: #1e40af; }
.method-tag.put { background: #fef3c7; color: #92400e; }
.method-tag.delete { background: #fee2e2; color: #991b1b; }
.method-tag.patch { background: #ede9fe; color: #5b21b6; }

.route-path {
  font-family: "Fira Code", monospace;
  font-size: 13px;
  font-weight: 500;
}

.route-desc {
  font-size: 12px;
  color: var(--text-light);
  margin-left: 8px;
}

.route-actions {
  margin-left: auto;
  display: flex;
  gap: 4px;
}

.route-actions .danger:hover {
  color: var(--danger);
}

.route-body {
  padding: 12px;
  border-top: 1px solid var(--border-color);
  background: #f8fafc;
}

.code-label {
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 500;
  display: block;
  margin-bottom: 6px;
}

/* 测试输出 */
.test-output {
  background: #1e293b;
  color: #4ade80;
  padding: 12px 16px;
  border-radius: var(--radius-sm);
  font-family: "Fira Code", monospace;
  font-size: 13px;
  line-height: 1.6;
  overflow-x: auto;
  white-space: pre-wrap;
  word-break: break-all;
}

.error-output {
  color: #f87171;
}

/* 底部面板通用样式 */
.bottom-panel {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--border-color);
  max-height: 320px;
}

.bottom-panel.collapsed {
  max-height: 40px;
}

.bottom-panel-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 20px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  flex-shrink: 0;
  user-select: none;
  transition: background 0.15s;
}

.bottom-panel-header:hover {
  background: #f1f5f9;
}

.bottom-panel-title {
  font-family: "Fira Code", monospace;
  font-size: 12px;
}

.bottom-panel-action {
  margin-left: auto;
}

.bottom-panel-close {
  margin-left: 4px;
  flex-shrink: 0;
}

.log-count-badge-inline {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 8px;
  background: var(--danger);
  color: white;
  font-size: 10px;
  font-weight: 700;
  margin-left: 4px;
}

.bottom-panel-body {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

/* 文件编辑器面板 */
.file-editor-panel {
  background: #1e293b;
  border-top: 2px solid var(--primary);
}

.file-editor-panel .bottom-panel-header {
  color: #c7d2fe;
  background: #1e293b;
  border-bottom: 1px solid #334155;
}

.file-editor-panel .bottom-panel-header:hover {
  background: #243044;
}

/* 日志面板 */
.log-panel {
  background: #0f172a;
  border-top: 2px solid #334155;
}

.log-panel .bottom-panel-header {
  color: #94a3b8;
  background: #0f172a;
  border-bottom: 1px solid #1e293b;
}

.log-panel .bottom-panel-header:hover {
  background: #162032;
}

.log-count-badge {
  font-size: 10px;
  font-weight: 700;
  color: #cbd5e1;
  background: #1e293b;
  padding: 1px 7px;
  border-radius: 10px;
}

/* 日志容器 */
.log-container {
  flex: 1;
  overflow-y: auto;
  padding: 6px 16px;
  background: #0f172a;
}

.log-empty {
  font-size: 12px;
  color: #475569;
  text-align: center;
  padding: 12px 0;
}

.log-line {
  font-family: "Fira Code", monospace;
  font-size: 12px;
  line-height: 1.8;
  display: flex;
  gap: 8px;
}

.log-time {
  color: #64748b;
  flex-shrink: 0;
}

.log-level {
  flex-shrink: 0;
  font-weight: 600;
}

.log-line.info .log-level { color: #38bdf8; }
.log-line.error .log-level { color: #f87171; }
.log-line.warn .log-level { color: #fbbf24; }

.log-msg {
  color: #e2e8f0;
  white-space: pre-wrap;
  word-break: break-all;
}

/* 空状态 */
.empty-detail {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--text-light);
}

.empty-icon {
  color: var(--border-color);
  margin-bottom: 8px;
}

.empty-detail h3 {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-secondary);
}

.empty-detail p {
  font-size: 14px;
  text-align: center;
  max-width: 400px;
}

/* 右键菜单 */
.context-menu {
  position: fixed;
  z-index: 2000;
  background: white;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
  padding: 4px;
  min-width: 140px;
}

.context-menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  font-size: 13px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.12s;
  color: var(--text-secondary);
}

.context-menu-item:hover {
  background: #eef2ff;
  color: var(--primary);
}

.context-menu-item.danger:hover {
  background: #fee2e2;
  color: var(--danger);
}

/* 模态弹窗 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: var(--radius);
  padding: 24px;
  min-width: 360px;
  max-width: 500px;
  max-height: 70vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
}

.modal-content h3 {
  font-size: 16px;
  font-weight: 700;
  margin-bottom: 12px;
}

.modal-hint {
  font-size: 12px;
  color: var(--text-light);
  margin-bottom: 12px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}

/* 包选择器树形结构 */
.package-tree {
  max-height: 350px;
  overflow-y: auto;
  font-size: 13px;
}

.pkg-tree-node {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 5px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.12s;
  color: var(--text-secondary);
}

.pkg-tree-node:hover {
  background: #f0f4ff;
}

.pkg-tree-node.file:hover {
  color: var(--primary);
}

.pkg-tree-node.dir:hover {
  background: #f0f4ff;
}

.pkg-tree-indent {
  display: inline-block;
  width: 16px;
  min-width: 16px;
}

.pkg-tree-name {
  flex: 1;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pkg-pick-btn {
  border: 1px solid var(--primary);
  background: white;
  color: var(--primary);
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.12s;
}

.pkg-pick-btn:hover {
  background: var(--primary);
  color: white;
}

.pkg-tree-children {
  padding-left: 4px;
}

/* 文件夹空状态 */
.folder-empty-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 24px;
  color: var(--text-light);
  text-align: center;
}

.folder-empty-section p {
  margin-top: 8px;
  font-size: 14px;
}

.folder-empty-section .folder-hint {
  font-size: 12px;
  color: var(--text-lighter);
}

/* 当前文件栏 */
.current-file-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #f8fafc;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
}

.current-file-info {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-secondary);
}

.current-file-name {
  font-family: "Fira Code", monospace;
  font-size: 13px;
  font-weight: 600;
}

.current-file-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-select {
  width: 220px;
  padding: 4px 8px;
  font-size: 12px;
}

/* 源代码编辑器 */
.source-code-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 400px;
}

.source-code-editor {
  flex: 1;
  min-height: 380px;
  font-family: "Fira Code", monospace;
  font-size: 13px;
  line-height: 1.6;
  background: #1e293b;
  color: #e2e8f0;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  padding: 12px;
  resize: none;
  tab-size: 4;
}

.source-code-editor:focus {
  outline: none;
  border-color: var(--primary);
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
