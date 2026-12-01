<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Server, Plus, Play, Square, Trash2, Save, Route, Code2,
  Settings, ChevronRight, ChevronDown, Send, Terminal,
  Package, Globe, AlertCircle, CheckCircle2, Loader2, Copy, RefreshCw,
  LayoutTemplate
} from 'lucide-vue-next'
import {
  GetApiServices, GetApiService, CreateApiService, UpdateApiService,
  DeleteApiService, StartApiService, StopApiService, TestApiRoute,
  GetApiServiceLogs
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
  await loadServices()
})

onUnmounted(() => {
  if (logTimer.value) clearInterval(logTimer.value)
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
  await selectService(selectedService.value.id)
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
  await selectService(selectedService.value.id)
}

async function stopService() {
  if (!selectedService.value) return
  await StopApiService(selectedService.value.id)
  await selectService(selectedService.value.id)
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
            <span :class="['status-dot', svc.status]"></span>
          </div>
          <div class="service-meta">
            <span>端口 {{ svc.port }}</span>
            <span>{{ svc.routes?.length || 0 }} 路由</span>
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
          <button class="btn btn-ghost btn-sm" @click="saveService">
            <Save :size="14" /> 保存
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

        <!-- 导入包 -->
        <div class="section">
          <div class="section-title">
            <Package :size="14" /> 导入包 (Go Imports)
            <button class="btn btn-ghost btn-sm add-btn" @click="addImport"><Plus :size="12" /> 添加</button>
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

        <!-- 运行日志 -->
        <div v-if="selectedService.status === 'running' || logs.length > 0" class="section">
          <div class="section-title">
            <Terminal :size="14" /> 运行日志
            <button class="btn btn-ghost btn-sm" @click="logs = []"><RefreshCw :size="12" /></button>
          </div>
          <div class="log-container">
            <div v-for="(log, idx) in logs" :key="idx" :class="['log-line', log.level]">
              <span class="log-time">{{ log.time }}</span>
              <span class="log-level">[{{ log.level }}]</span>
              <span class="log-msg">{{ log.message }}</span>
            </div>
            <div v-if="logs.length === 0" class="empty-hint">暂无日志</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 空状态 -->
    <div v-else class="empty-detail">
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

/* 日志 */
.log-container {
  max-height: 300px;
  overflow-y: auto;
  background: #1e293b;
  border-radius: var(--radius-sm);
  padding: 8px 12px;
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

.log-line.info .log-level { color: #60a5fa; }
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

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
