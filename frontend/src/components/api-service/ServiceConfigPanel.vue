<script setup>
import { ref, computed } from 'vue'
import {
  Plus, Trash2, Save, Route, Code2, Package, LayoutTemplate,
  ChevronRight, ChevronDown, Send, Loader2, Copy, Terminal,
  Settings, Layers, FolderPlus, ListTree, ShieldCheck,
} from 'lucide-vue-next'
import CodeEditor from './CodeEditor.vue'

const props = defineProps({
  service: { type: Object, required: true },
  expandedRoutes: { type: Object, default: () => ({}) },
  testResult: { type: Object, default: null },
  testingRoute: { type: String, default: '' },
})

const emit = defineEmits([
  'save',           // () => void
  'add-route',      // (route) => void
  'remove-route',   // (idx) => void
  'toggle-route',   // (id) => void
  'test-route',     // (route) => void
  'add-import',     // () => void
  'remove-import',  // (idx) => void
  'open-import-picker', // () => void
  'copy-test',      // () => void
  'add-env-var',    // () => void
  'remove-env-var', // (idx) => void
  'add-middleware', // () => void
  'remove-middleware', // (idx) => void
])

// ===== 参数类型选项 =====
const paramTypes = ['string', 'int', 'float', 'bool', 'json']
const paramLocations = ['query', 'path', 'body', 'header']

// 记录参数旧名称，用于改名时同步 handler 代码
const paramNameOldMap = new WeakMap()

// 参数名改变时，同步更新 handler 代码中的旧参数名引用
function onParamNameChange(route, param) {
  const oldName = paramNameOldMap.get(param)
  const newName = param.name
  if (oldName && oldName !== newName && route.handler) {
    // 替换 handler 代码中 "oldName" 形式的引用（字符串字面量）
    route.handler = route.handler.split('"' + oldName + '"').join('"' + newName + '"')
  }
  paramNameOldMap.set(param, newName)
}

// 参数名输入框获得焦点时记录当前值
function onParamNameFocus(param) {
  paramNameOldMap.set(param, param.name)
}

// ===== 路由参数管理 =====
function addRouteParam(route) {
  route.params = route.params || []
  route.params.push({ name: '', type: 'string', location: 'query', required: false, default: '', desc: '' })
}

function removeRouteParam(route, idx) {
  route.params.splice(idx, 1)
}

// 从路径自动提取路径参数
function extractPathParams(path) {
  const parts = path.split('/')
  const params = []
  for (const p of parts) {
    if (p.startsWith(':') && p.length > 1) {
      params.push(p.substring(1))
    }
  }
  return params
}

// 自动同步路径参数到参数列表
function syncPathParams(route) {
  if (!route.path) return
  const pathParamNames = extractPathParams(route.path)
  route.params = route.params || []
  // 添加缺失的路径参数
  for (const name of pathParamNames) {
    if (!route.params.some(p => p.name === name && p.location === 'path')) {
      route.params.push({ name, type: 'string', location: 'path', required: true, default: '', desc: '' })
    }
  }
  // 移除不存在的路径参数
  route.params = route.params.filter(p => p.location !== 'path' || pathParamNames.includes(p.name))
}

// 路由模板数据
const methods = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH']
const newRoute = ref({ method: 'GET', path: '/api/hello', handler: '', desc: '' })

const routeTemplates = [
  {
    label: 'GET - 返回 JSON',
    method: 'GET', path: '/api/hello', desc: '返回简单 JSON',
    handler: '// 返回 JSON 响应\njsonResp(w, map[string]interface{}{\n\t"message": "Hello World",\n\t"success": true,\n\t"time":    time.Now().Format("2006-01-02 15:04:05"),\n})',
  },
  {
    label: 'GET - 查询参数',
    method: 'GET', path: '/api/search', desc: '读取 URL 查询参数',
    handler: 'q := r.URL.Query().Get("q")\npage := r.URL.Query().Get("page")\njsonResp(w, map[string]interface{}{\n\t"query":   q,\n\t"page":    page,\n\t"results": []string{},\n\t"success": true,\n})',
    params: [
      { name: 'q', type: 'string', location: 'query', required: true, default: '', desc: '搜索关键词' },
      { name: 'page', type: 'int', location: 'query', required: false, default: '1', desc: '页码' },
    ],
  },
  {
    label: 'GET - 路径参数',
    method: 'GET', path: '/api/users/:id', desc: '读取路径参数 :id',
    handler: 'parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")\nid := ""\nif len(parts) >= 3 {\n\tid = parts[2]\n}\njsonResp(w, map[string]interface{}{\n\t"id":      id,\n\t"name":    "用户" + id,\n\t"success": true,\n})',
    params: [
      { name: 'id', type: 'int', location: 'path', required: true, default: '', desc: '用户ID' },
    ],
  },
  {
    label: 'POST - 接收 JSON',
    method: 'POST', path: '/api/users', desc: '创建资源',
    handler: 'body, err := parseJSON(r)\nif err != nil {\n\tjsonResp(w, map[string]interface{}{"error": "JSON 解析失败"}, http.StatusBadRequest)\n\treturn\n}\nname := ""\nif v, ok := body["name"]; ok {\n\tname = fmt.Sprintf("%v", v)\n}\njsonResp(w, map[string]interface{}{\n\t"id":      time.Now().Unix(),\n\t"name":    name,\n\t"success": true,\n}, http.StatusCreated)',
    autoValidate: false,
    params: [
      { name: 'name', type: 'string', location: 'body', required: true, default: '', desc: '用户名' },
      { name: 'email', type: 'string', location: 'body', required: false, default: '', desc: '邮箱' },
    ],
  },
  {
    label: 'POST - 表单提交',
    method: 'POST', path: '/api/login', desc: '表单登录',
    handler: 'r.ParseForm()\nusername := r.FormValue("username")\npassword := r.FormValue("password")\nif username == "admin" && password == "123456" {\n\tjsonResp(w, map[string]interface{}{\n\t\t"token":   "token...",\n\t\t"success": true,\n\t})\n} else {\n\tjsonResp(w, map[string]interface{}{"error": "密码错误"}, http.StatusUnauthorized)\n}',
    autoValidate: false,
    params: [
      { name: 'username', type: 'string', location: 'body', required: true, default: '', desc: '用户名' },
      { name: 'password', type: 'string', location: 'body', required: true, default: '', desc: '密码' },
    ],
  },
  {
    label: 'DELETE - 删除资源',
    method: 'DELETE', path: '/api/users/:id', desc: '删除用户',
    handler: 'parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")\nid := ""\nif len(parts) >= 3 {\n\tid = parts[2]\n}\njsonResp(w, map[string]interface{}{\n\t"id":      id,\n\t"message": "删除成功",\n\t"success": true,\n})',
    params: [
      { name: 'id', type: 'int', location: 'path', required: true, default: '', desc: '用户ID' },
    ],
  },
]

function applyTemplate(tpl) {
  const route = {
    id: 'route_' + Date.now(),
    method: tpl.method,
    path: tpl.path,
    handler: tpl.handler,
    desc: tpl.desc,
    response: '',
    params: tpl.params ? tpl.params.map(p => ({ ...p })) : [],
    autoValidate: tpl.autoValidate !== undefined ? tpl.autoValidate : true,
  }
  props.service.routes = props.service.routes || []
  props.service.routes.push(route)
  emit('toggle-route', route.id)
}

function addRoute() {
  const route = {
    id: 'route_' + Date.now(),
    method: newRoute.value.method,
    path: newRoute.value.path,
    handler: newRoute.value.handler || '',
    desc: newRoute.value.desc,
    response: '',
    params: [],
    autoValidate: true,
  }
  // 自动提取路径参数
  syncPathParams(route)
  props.service.routes = props.service.routes || []
  props.service.routes.push(route)
  emit('toggle-route', route.id)
  newRoute.value = { method: 'GET', path: '/api/hello', handler: '', desc: '' }
}
</script>

<template>
  <div class="config-panel">
    <!-- 环境变量 -->
    <div class="section">
      <div class="section-title">
        <Settings :size="14" /> 环境变量
        <button class="btn btn-ghost btn-sm add-btn" @click="emit('add-env-var')">
          <Plus :size="12" /> 添加
        </button>
      </div>
      <div v-if="!service.envVars || service.envVars.length === 0" class="empty-hint">
        无环境变量（服务启动时通过 os.Getenv 读取）
      </div>
      <div v-for="(ev, idx) in service.envVars" :key="idx" class="env-var-row">
        <input v-model="ev.key" class="form-input env-key-input" placeholder="KEY" />
        <span class="env-sep">=</span>
        <input v-model="ev.value" class="form-input env-val-input" placeholder="value" />
        <button class="btn btn-ghost btn-sm" @click="emit('remove-env-var', idx)">
          <Trash2 :size="12" />
        </button>
      </div>
    </div>

    <!-- 导入包 -->
    <div class="section">
      <div class="section-title">
        <Package :size="14" /> 导入包
        <button class="btn btn-ghost btn-sm add-btn" @click="emit('add-import')">
          <Plus :size="12" /> 手动添加
        </button>
        <button class="btn btn-ghost btn-sm" @click="emit('open-import-picker')">
          <FolderPlus :size="12" /> 从文件选择
        </button>
      </div>
      <div v-if="!service.imports || service.imports.length === 0" class="empty-hint">
        无额外导入包（标准库 net/http, encoding/json 等已内置）
      </div>
      <div v-for="(imp, idx) in service.imports" :key="idx" class="import-row">
        <input v-model="service.imports[idx]" class="form-input code-input" placeholder="github.com/gin-gonic/gin" />
        <button class="btn btn-ghost btn-sm" @click="emit('remove-import', idx)">
          <Trash2 :size="12" />
        </button>
      </div>
    </div>

    <!-- 全局代码 -->
    <div class="section">
      <div class="section-title"><Code2 :size="14" /> 全局变量/初始化代码</div>
      <CodeEditor
        v-model="service.globalCode"
        :min-height="'120px'"
        placeholder="// 全局变量，如数据库连接、配置等"
      />
    </div>

    <!-- 中间件 -->
    <div class="section">
      <div class="section-title">
        <Layers :size="14" /> 中间件
        <button class="btn btn-ghost btn-sm add-btn" @click="emit('add-middleware')">
          <Plus :size="12" /> 添加
        </button>
      </div>
      <div v-if="!service.middleware || service.middleware.length === 0" class="empty-hint">
        无自定义中间件（内置 CORS 和日志中间件）
      </div>
      <div v-for="(mw, idx) in service.middleware" :key="idx" class="middleware-row">
        <CodeEditor
          v-model="service.middleware[idx]"
          :min-height="'140px'"
          placeholder="// 编写中间件函数..."
          class="middleware-editor"
        />
        <button class="btn btn-ghost btn-sm" @click="emit('remove-middleware', idx)">
          <Trash2 :size="12" />
        </button>
      </div>
    </div>

    <!-- 路由列表 -->
    <div class="section">
      <div class="section-title">
        <Route :size="14" /> 接口路由 ({{ service.routes?.length || 0 }})
      </div>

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
        <input v-model="newRoute.path" class="form-input path-input" placeholder="/api/users/:id" @input="syncPathParams(newRoute)" />
        <input v-model="newRoute.desc" class="form-input desc-input" placeholder="接口描述（可选）" />
        <button class="btn btn-primary btn-sm" @click="addRoute">
          <Plus :size="14" /> 添加
        </button>
      </div>

      <!-- 路由列表 -->
      <div v-if="!service.routes || service.routes.length === 0" class="empty-hint">
        暂无路由，添加第一条 API 吧
      </div>
      <div v-for="(route, idx) in service.routes" :key="route.id" class="route-card">
        <div class="route-header" @click="emit('toggle-route', route.id)">
          <component :is="expandedRoutes[route.id] ? ChevronDown : ChevronRight" :size="16" />
          <span :class="['method-tag', route.method.toLowerCase()]">{{ route.method }}</span>
          <span class="route-path">{{ route.path }}</span>
          <span v-if="route.desc" class="route-desc">{{ route.desc }}</span>
          <div class="route-actions" @click.stop>
            <button
              class="btn btn-ghost btn-sm"
              @click="emit('test-route', route)"
              :disabled="testingRoute === route.id || service.status !== 'running'"
              title="测试"
            >
              <Send v-if="testingRoute !== route.id" :size="12" />
              <Loader2 v-else :size="12" class="spin" />
            </button>
            <button class="btn btn-ghost btn-sm danger" @click="emit('remove-route', idx)">
              <Trash2 :size="12" />
            </button>
          </div>
        </div>
        <div v-if="expandedRoutes[route.id]" class="route-body">
          <!-- 参数配置 -->
          <div class="params-section">
            <div class="params-header">
              <ListTree :size="14" />
              <span class="code-label" style="margin-bottom:0">接口参数</span>
              <span class="params-count" v-if="route.params && route.params.length">({{ route.params.length }})</span>
              <button class="btn btn-ghost btn-sm add-param-btn" @click="addRouteParam(route)">
                <Plus :size="12" /> 添加参数
              </button>
            </div>
            <div v-if="!route.params || route.params.length === 0" class="empty-hint">
              无参数配置（路径参数会自动识别）
            </div>
            <!-- 参数表头 -->
            <div v-if="route.params && route.params.length > 0" class="param-row param-header-row">
              <span class="param-col-name">参数名</span>
              <span class="param-col-type">类型</span>
              <span class="param-col-loc">位置</span>
              <span class="param-col-req">必填</span>
              <span class="param-col-default">默认值</span>
              <span class="param-col-desc">描述</span>
              <span class="param-col-action"></span>
            </div>
            <!-- 参数列表 -->
            <div v-for="(param, pidx) in route.params" :key="pidx" class="param-row">
              <input
                v-model="param.name"
                class="param-input param-col-name"
                placeholder="参数名"
                @focus="onParamNameFocus(param)"
                @change="onParamNameChange(route, param)"
              />
              <select v-model="param.type" class="param-select param-col-type">
                <option v-for="t in paramTypes" :key="t" :value="t">{{ t }}</option>
              </select>
              <select v-model="param.location" class="param-select param-col-loc">
                <option v-for="l in paramLocations" :key="l" :value="l">{{ l }}</option>
              </select>
              <label class="param-checkbox param-col-req">
                <input type="checkbox" v-model="param.required" />
              </label>
              <input v-model="param.default" class="param-input param-col-default" placeholder="默认值" />
              <input v-model="param.desc" class="param-input param-col-desc" placeholder="参数说明" />
              <button class="btn btn-ghost btn-sm danger param-col-action" @click="removeRouteParam(route, pidx)">
                <Trash2 :size="12" />
              </button>
            </div>
          </div>

          <!-- 自动校验开关 -->
          <div class="auto-validate-row">
            <ShieldCheck :size="14" />
            <label class="auto-validate-label">
              <input type="checkbox" v-model="route.autoValidate" />
              <span>自动参数校验</span>
            </label>
            <span class="auto-validate-hint" v-if="route.autoValidate">
              勾选必填的参数将自动生成缺失校验代码（返回 400 错误）
            </span>
          </div>

          <!-- 处理函数 -->
          <label class="code-label" style="margin-top: 12px">
            处理函数
            <span class="handler-hint" v-if="route.autoValidate && route.params && route.params.some(p => p.required)">
              （已自动生成参数校验，下方编写业务逻辑）
            </span>
          </label>
          <CodeEditor
            v-model="route.handler"
            :min-height="'200px'"
            placeholder="// 在此编写 Go 处理代码"
          />
        </div>
      </div>
    </div>

    <!-- 测试结果 -->
    <div v-if="testResult" class="section">
      <div class="section-title">
        <Terminal :size="14" /> 测试结果
        <button class="btn btn-ghost btn-sm add-btn" @click="emit('copy-test')">
          <Copy :size="12" /> 复制
        </button>
      </div>
      <pre :class="['test-output', testResult.error ? 'error-output' : '']">{{ testResult.error || testResult.message }}</pre>
    </div>
  </div>
</template>

<style scoped>
.config-panel {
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

.empty-hint {
  font-size: 13px;
  color: var(--text-light);
  padding: 8px 0;
}

/* 表单元素 */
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

/* 环境变量行 */
.env-var-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
}

.env-key-input {
  width: 180px;
  font-family: "Fira Code", monospace;
  font-size: 13px;
}

.env-sep {
  color: var(--text-light);
  font-family: "Fira Code", monospace;
}

.env-val-input {
  flex: 1;
  font-family: "Fira Code", monospace;
  font-size: 13px;
}

/* 参数配置区 */
.params-section {
  background: white;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  padding: 10px;
  margin-bottom: 8px;
}

.params-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
}

.params-count {
  font-size: 12px;
  color: var(--text-light);
  font-weight: 400;
}

.add-param-btn {
  margin-left: auto;
  font-size: 12px;
}

.param-row {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-bottom: 4px;
}

.param-header-row {
  font-size: 11px;
  color: var(--text-light);
  font-weight: 600;
  padding: 2px 0;
  margin-bottom: 6px;
  border-bottom: 1px solid var(--border-color);
}

.param-header-row > span {
  text-align: center;
}

.param-input {
  padding: 5px 8px;
  border: 1px solid var(--border-color);
  border-radius: 4px;
  font-size: 12px;
  outline: none;
  background: white;
  transition: border 0.2s;
}

.param-input:focus {
  border-color: var(--primary);
}

.param-select {
  padding: 5px 6px;
  border: 1px solid var(--border-color);
  border-radius: 4px;
  font-size: 12px;
  background: white;
  outline: none;
  cursor: pointer;
}

.param-checkbox {
  display: flex;
  align-items: center;
  justify-content: center;
}

.param-checkbox input {
  width: 14px;
  height: 14px;
  cursor: pointer;
}

.param-col-name { width: 90px; }
.param-col-type { width: 70px; }
.param-col-loc { width: 70px; }
.param-col-req { width: 36px; text-align: center; }
.param-col-default { width: 80px; }
.param-col-desc { flex: 1; min-width: 100px; }
.param-col-action { width: 28px; flex-shrink: 0; }

/* 中间件行 */
.middleware-row {
  display: flex;
  gap: 6px;
  margin-bottom: 8px;
  align-items: stretch;
}

.middleware-editor {
  flex: 1;
}

/* 自动校验开关 */
.auto-validate-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: var(--radius-sm);
  margin-bottom: 8px;
  font-size: 13px;
  color: #166534;
}

.auto-validate-label {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  font-weight: 600;
}

.auto-validate-label input {
  width: 14px;
  height: 14px;
  cursor: pointer;
}

.auto-validate-hint {
  font-size: 11px;
  color: #15803d;
  opacity: 0.8;
}

/* 处理函数提示 */
.handler-hint {
  font-size: 11px;
  color: var(--text-light);
  font-weight: 400;
  margin-left: 4px;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
