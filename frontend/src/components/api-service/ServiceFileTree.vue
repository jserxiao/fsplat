<script setup>
import { ref } from 'vue'
import {
  ChevronRight, ChevronDown, Folder, FolderOpen, FileCode,
  Trash2, FilePlus, FolderPlus
} from 'lucide-vue-next'

const props = defineProps({
  nodes: { type: Array, default: () => [] },
  expandedDirs: { type: Object, default: () => ({}) },
  currentFile: { type: String, default: '' },
  // 深度（用于缩进）
  depth: { type: Number, default: 0 },
})

const emit = defineEmits([
  'toggle-dir',    // (path) => void
  'select-file',   // (path) => void
  'delete-file',   // (path) => void
  'context-menu',  // (event, path) => void
])

function onToggleDir(path) {
  emit('toggle-dir', path)
}

function onSelectFile(path) {
  emit('select-file', path)
}

function onDeleteFile(path) {
  emit('delete-file', path)
}

function onContextMenu(e, path) {
  emit('context-menu', e, path)
}

// 递归传递事件
function onChildToggleDir(path) {
  emit('toggle-dir', path)
}
function onChildSelectFile(path) {
  emit('select-file', path)
}
function onChildDeleteFile(path) {
  emit('delete-file', path)
}
function onChildContextMenu(e, path) {
  emit('context-menu', e, path)
}
</script>

<template>
  <div class="file-tree">
    <template v-for="node in nodes" :key="node.path">
      <!-- 目录节点 -->
      <div
        v-if="node.isDir"
        class="file-node dir-node"
        :style="{ paddingLeft: depth * 16 + 6 + 'px' }"
        @click.stop="onToggleDir(node.path)"
        @contextmenu.prevent="onContextMenu($event, node.path)"
      >
        <component :is="expandedDirs[node.path] ? ChevronDown : ChevronRight" :size="13" />
        <component :is="expandedDirs[node.path] ? FolderOpen : Folder" :size="13" />
        <span>{{ node.name }}</span>
        <button class="file-delete-btn" @click.stop="onDeleteFile(node.path)" title="删除">
          <Trash2 :size="11" />
        </button>
      </div>

      <!-- 文件节点 -->
      <div
        v-else
        class="file-node file-leaf"
        :style="{ paddingLeft: depth * 16 + 6 + 'px' }"
        @click.stop="onSelectFile(node.path)"
        @contextmenu.prevent="onContextMenu($event, node.path)"
      >
        <FileCode :size="13" />
        <span :class="{ active: currentFile === node.path }">{{ node.name }}</span>
        <button class="file-delete-btn" @click.stop="onDeleteFile(node.path)" title="删除">
          <Trash2 :size="11" />
        </button>
      </div>

      <!-- 递归子节点 -->
      <ServiceFileTree
        v-if="node.isDir && expandedDirs[node.path] && node.children"
        :nodes="node.children"
        :expanded-dirs="expandedDirs"
        :current-file="currentFile"
        :depth="depth + 1"
        @toggle-dir="onChildToggleDir"
        @select-file="onChildSelectFile"
        @delete-file="onChildDeleteFile"
        @context-menu="onChildContextMenu"
      />
    </template>
  </div>
</template>

<script>
// 组件名（用于递归引用）
export default {
  name: 'ServiceFileTree',
}
</script>

<style scoped>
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
</style>
