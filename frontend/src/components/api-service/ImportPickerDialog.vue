<script setup>
import { ref } from 'vue'
import {
  ChevronRight, ChevronDown, Folder, FileCode,
} from 'lucide-vue-next'
import ModalDialog from './ModalDialog.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  fileTree: { type: Array, default: () => [] },
  expandedDirs: { type: Object, default: () => ({}) },
})

const emit = defineEmits([
  'close',
  'pick',     // (pkgPath) => void
  'toggle-dir', // (path) => void
])
</script>

<template>
  <ModalDialog
    :visible="visible"
    title="从文件中选择自定义包"
    hint="选择目录（作为包导入）或 .go 文件，点击即可添加到导入列表"
    @close="emit('close')"
  >
    <div v-if="fileTree.length === 0" class="empty-hint">
      暂无可用文件或目录，请先在文件列表中创建
    </div>
    <div v-else class="package-tree">
      <template v-for="node in fileTree" :key="node.path">
        <!-- 一级目录 -->
        <div v-if="node.isDir" class="pkg-tree-node dir" @click.stop="emit('toggle-dir', node.path)">
          <component :is="expandedDirs[node.path] ? ChevronDown : ChevronRight" :size="13" />
          <Folder :size="14" />
          <span class="pkg-tree-name">{{ node.name }}</span>
          <button class="pkg-pick-btn" @click.stop="emit('pick', './' + node.path)" title="导入此包">导入</button>
        </div>
        <!-- 一级文件 -->
        <div v-else-if="node.name.endsWith('.go')" class="pkg-tree-node file" @click.stop="emit('pick', './' + node.path)">
          <span class="pkg-tree-indent"></span>
          <FileCode :size="14" />
          <span class="pkg-tree-name">{{ node.name }}</span>
        </div>
        <!-- 二级子节点 -->
        <div v-if="node.isDir && expandedDirs[node.path]" class="pkg-tree-children">
          <template v-for="child in (node.children || [])" :key="child.path">
            <div v-if="child.isDir" class="pkg-tree-node dir" @click.stop="emit('toggle-dir', child.path)">
              <span class="pkg-tree-indent"></span>
              <component :is="expandedDirs[child.path] ? ChevronDown : ChevronRight" :size="13" />
              <Folder :size="14" />
              <span class="pkg-tree-name">{{ child.name }}</span>
              <button class="pkg-pick-btn" @click.stop="emit('pick', './' + child.path)" title="导入此包">导入</button>
            </div>
            <div v-else-if="child.name.endsWith('.go')" class="pkg-tree-node file" @click.stop="emit('pick', './' + child.path)">
              <span class="pkg-tree-indent"></span>
              <span class="pkg-tree-indent"></span>
              <FileCode :size="14" />
              <span class="pkg-tree-name">{{ child.name }}</span>
            </div>
          </template>
        </div>
      </template>
    </div>
    <template #actions>
      <button class="btn btn-ghost btn-sm" @click="emit('close')">关闭</button>
    </template>
  </ModalDialog>
</template>

<style scoped>
.empty-hint {
  font-size: 13px;
  color: var(--text-light);
  padding: 8px 0;
}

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
</style>
