<script setup>
import { computed } from 'vue'
import {
  Play, Square, Trash2, Save, Code2, Settings, Globe,
  CheckCircle2, AlertCircle, Loader2, Server, FileCode, Folder,
} from 'lucide-vue-next'
import CodeEditor from './CodeEditor.vue'
import ServiceConfigPanel from './ServiceConfigPanel.vue'
import LogPanel from './LogPanel.vue'

const props = defineProps({
  service: { type: Object, required: true },
  // 文件相关
  currentFile: { type: String, default: '' },
  currentFileContent: { type: String, default: '' },
  fileDirty: { type: Boolean, default: false },
  savingFile: { type: Boolean, default: false },
  sourceCodeMode: { type: Boolean, default: false },
  selectedFolder: { type: String, default: '' },
  // 路由相关
  expandedRoutes: { type: Object, default: () => ({}) },
  testResult: { type: Object, default: null },
  testingRoute: { type: String, default: '' },
  // 日志
  logs: { type: Array, default: () => [] },
  logPanelVisible: { type: Boolean, default: true },
})

const emit = defineEmits([
  'start-service',
  'stop-service',
  'delete-service',
  'save-service',
  'save-file',
  'toggle-source-mode',
  'toggle-log-panel',
  'clear-logs',
  'close-log-panel',
  // config panel 事件
  'add-route',
  'remove-route',
  'toggle-route',
  'test-route',
  'add-import',
  'remove-import',
  'open-import-picker',
  'copy-test',
  'add-env-var',
  'remove-env-var',
  'add-middleware',
  'remove-middleware',
  // file content change
  'file-content-change',
])

const statusColor = computed(() => {
  const s = props.service?.status
  if (s === 'running') return 'status-running'
  if (s === 'compiling') return 'status-compiling'
  if (s === 'error') return 'status-error'
  return 'status-stopped'
})

const serviceUrl = computed(() => {
  if (!props.service || props.service.status !== 'running') return ''
  return `http://localhost:${props.service.port}`
})
</script>

<template>
  <div class="service-detail-panel">
    <!-- 顶部工具栏 -->
    <div class="detail-toolbar">
      <div class="toolbar-left">
        <h2>{{ service.name }}</h2>
        <span :class="['status-badge', statusColor]">
          <component
            :is="service.status === 'running' ? CheckCircle2 : service.status === 'compiling' ? Loader2 : service.status === 'error' ? AlertCircle : Server"
            :size="13"
            :class="{ spin: service.status === 'compiling' }"
          />
          {{ service.status }}
        </span>
        <span v-if="service.pid" class="pid-badge">PID: {{ service.pid }}</span>
      </div>
      <div class="toolbar-right">
        <button v-if="service.status === 'running'" class="btn btn-danger btn-sm" @click="emit('stop-service')">
          <Square :size="14" /> 停止
        </button>
        <button v-else class="btn btn-success btn-sm" @click="emit('start-service')" :disabled="service.status === 'compiling'">
          <Play :size="14" /> 启动
        </button>
        <button
          :class="['btn btn-sm', logPanelVisible ? 'btn-primary' : 'btn-ghost']"
          @click="emit('toggle-log-panel')"
          :disabled="logs.length === 0 && service.status !== 'running'"
          title="运行日志"
        >
          日志
        </button>
        <button class="btn btn-ghost btn-sm" @click="emit('delete-service')">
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
            <input v-model="service.name" class="form-input" />
          </div>
          <div class="form-group">
            <label>监听端口</label>
            <input v-model.number="service.port" type="number" class="form-input" />
          </div>
          <div class="form-group full-width">
            <label>描述</label>
            <input v-model="service.description" class="form-input" />
          </div>
        </div>
      </div>

      <!-- 当前文件栏 -->
      <div class="current-file-bar">
        <div class="current-file-info">
          <component :is="selectedFolder ? Folder : FileCode" :size="14" />
          <span class="current-file-name">{{ selectedFolder || currentFile || 'main.go' }}</span>
          <span v-if="fileDirty" class="dirty-badge">未保存</span>
        </div>
        <div class="current-file-actions">
          <template v-if="!selectedFolder">
            <button
              :class="['btn btn-sm', sourceCodeMode ? 'btn-primary' : 'btn-ghost']"
              @click="emit('toggle-source-mode')"
              :title="sourceCodeMode ? '切换到配置模式' : '切换到源代码模式'"
            >
              <Code2 :size="14" /> {{ sourceCodeMode ? '配置模式' : '源代码' }}
            </button>
            <!-- 配置模式：保存配置 -->
            <button
              v-if="!sourceCodeMode"
              class="btn btn-primary btn-sm"
              @click="emit('save-service')"
            >
              <Save :size="12" /> 保存
            </button>
            <!-- 源代码模式：保存文件 -->
            <button
              v-if="sourceCodeMode"
              class="btn btn-ghost btn-sm"
              @click="emit('save-file')"
              :disabled="savingFile || !fileDirty"
            >
              <Save v-if="!savingFile" :size="12" /> 保存文件
            </button>
          </template>
        </div>
      </div>

      <!-- 选中文件夹时不展示配置/代码区域 -->
      <div v-if="selectedFolder" class="folder-empty-section">
        <Folder :size="32" />
        <p>已选中文件夹: {{ selectedFolder }}</p>
        <p class="folder-hint">请在左侧文件树中选择文件进行编辑</p>
      </div>

      <!-- 源代码编辑模式 -->
      <div v-if="sourceCodeMode && !selectedFolder" class="source-code-section">
        <CodeEditor
          :model-value="currentFileContent"
          @update:model-value="emit('update:currentFileContent', $event)"
          @change="emit('file-content-change')"
          :min-height="'380px'"
        />
      </div>

      <!-- 配置模式 -->
      <ServiceConfigPanel
        v-if="!sourceCodeMode && !selectedFolder"
        :service="service"
        :expanded-routes="expandedRoutes"
        :test-result="testResult"
        :testing-route="testingRoute"
        @add-route="emit('add-route', $event)"
        @remove-route="emit('remove-route', $event)"
        @toggle-route="emit('toggle-route', $event)"
        @test-route="emit('test-route', $event)"
        @add-import="emit('add-import')"
        @remove-import="emit('remove-import', $event)"
        @open-import-picker="emit('open-import-picker')"
        @copy-test="emit('copy-test')"
        @add-env-var="emit('add-env-var')"
        @remove-env-var="emit('remove-env-var', $event)"
        @add-middleware="emit('add-middleware')"
        @remove-middleware="emit('remove-middleware', $event)"
      />
    </div>

    <!-- 运行日志 -->
    <LogPanel
      :logs="logs"
      :visible="logPanelVisible && (service.status === 'running' || logs.length > 0)"
      @close="emit('close-log-panel')"
      @clear="emit('clear-logs')"
    />
  </div>
</template>

<style scoped>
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

/* 当前文件栏 - 滚动时吸附顶部 */
.current-file-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #f8fafc;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  position: sticky;
  top: 0;
  z-index: 10;
  margin-bottom: -4px;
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

.dirty-badge {
  font-size: 11px;
  font-weight: 600;
  color: #fff;
  background: var(--warning);
  padding: 1px 8px;
  border-radius: 10px;
  margin-left: 4px;
}

.current-file-actions {
  display: flex;
  align-items: center;
  gap: 8px;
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
  background: white;
  border: 1px solid var(--border-color);
  border-radius: var(--radius);
}

.folder-empty-section p {
  margin-top: 8px;
  font-size: 14px;
}

.folder-empty-section .folder-hint {
  font-size: 12px;
  color: #cbd5e1;
}

/* 源代码编辑器 */
.source-code-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 400px;
  background: white;
  border: 1px solid var(--border-color);
  border-radius: var(--radius);
  overflow: hidden;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
