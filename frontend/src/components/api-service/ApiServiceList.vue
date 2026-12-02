<script setup>
import { ref } from 'vue'
import {
  Server, Plus, Loader2, PanelRightClose, PanelRightOpen,
  FilePlus, FolderPlus,
} from 'lucide-vue-next'
import ServiceFileTree from './ServiceFileTree.vue'

const props = defineProps({
  services: { type: Array, default: () => [] },
  selectedServiceId: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  expandedServices: { type: Object, default: () => ({}) },
  serviceFileTrees: { type: Object, default: () => ({}) },
  expandedDirs: { type: Object, default: () => ({}) },
  currentFile: { type: String, default: '' },
})

const emit = defineEmits([
  'select-service',  // (id) => void
  'toggle-service-files', // (id) => void
  'toggle-dir',      // (path) => void
  'select-file',     // (svcId, path) => void
  'delete-file',     // (path) => void
  'context-menu',    // (event, svcId, dirPath) => void
  'create-file',     // (type) => void
  'show-create-form', // () => void
])

const showCreateForm = ref(false)
const newService = ref({ name: '', description: '', port: 8080 })

// 新建服务表单事件向上传递
const emitCreate = () => {
  emit('show-create-form')
}

function onFileTreeContextMenu(e, svcId, path) {
  emit('context-menu', e, svcId, path)
}

function onFileSelect(path) {
  // 通过 expandedServices 找到当前展开的服务 id
  // 实际调用时由父组件根据 selectedServiceId 处理
  emit('select-file', props.selectedServiceId, path)
}
</script>

<template>
  <div class="service-list-panel">
    <div class="panel-header">
      <h3><Server :size="16" /> 自定义服务</h3>
      <button class="btn btn-primary btn-sm" @click="emitCreate">
        <Plus :size="14" /> 新建
      </button>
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
        :class="['service-item', { active: selectedServiceId === svc.id }]"
        @click="emit('select-service', svc.id)"
      >
        <div class="service-item-header">
          <span class="service-name">{{ svc.name }}</span>
          <div class="service-item-right">
            <button
              class="expand-files-btn"
              :class="{ expanded: expandedServices[svc.id] }"
              @click.stop="emit('toggle-service-files', svc.id)"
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
        <div
          v-if="expandedServices[svc.id]"
          class="file-tree-container"
          @click.stop
          @contextmenu.prevent="onFileTreeContextMenu($event, svc.id, '')"
        >
          <div class="file-tree-toolbar">
            <button class="file-tree-action-btn" @click.stop="emit('create-file', 'file')" title="新建文件">
              <FilePlus :size="13" />
            </button>
            <button class="file-tree-action-btn" @click.stop="emit('create-file', 'folder')" title="新建文件夹">
              <FolderPlus :size="13" />
            </button>
          </div>
          <div v-if="!serviceFileTrees[svc.id] || serviceFileTrees[svc.id].length === 0" class="file-tree-empty">
            暂无文件，点击上方按钮新建
          </div>
          <ServiceFileTree
            v-else
            :nodes="serviceFileTrees[svc.id]"
            :expanded-dirs="expandedDirs"
            :current-file="currentFile"
            :depth="0"
            @toggle-dir="emit('toggle-dir', $event)"
            @select-file="onFileSelect"
            @delete-file="emit('delete-file', $event)"
            @context-menu="(e, path) => onFileTreeContextMenu(e, svc.id, path)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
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

.service-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.loading-text,
.empty-text {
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

.file-tree-empty {
  font-size: 12px;
  color: var(--text-light);
  text-align: center;
  padding: 12px 0;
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

.status-dot.running {
  background: var(--success);
  box-shadow: 0 0 6px var(--success);
}

.status-dot.stopped {
  background: #cbd5e1;
}

.status-dot.error {
  background: var(--danger);
}

.status-dot.compiling {
  background: var(--warning);
  animation: pulse 1s infinite;
}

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

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
