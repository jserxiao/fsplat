<script setup>
import { FilePlus, FolderPlus, Edit3, Trash2 } from 'lucide-vue-next'

const props = defineProps({
  visible: { type: Boolean, default: false },
  x: { type: Number, default: 0 },
  y: { type: Number, default: 0 },
  // 是否显示重命名/删除（仅非根目录时显示）
  showItemActions: { type: Boolean, default: false },
})

const emit = defineEmits([
  'create-file',
  'create-folder',
  'rename',
  'delete',
  'close',
])
</script>

<template>
  <div
    v-if="visible"
    class="context-menu"
    :style="{ left: x + 'px', top: y + 'px' }"
    @click.stop
  >
    <div class="context-menu-item" @click="emit('create-file')">
      <FilePlus :size="14" />
      <span>新建文件</span>
    </div>
    <div class="context-menu-item" @click="emit('create-folder')">
      <FolderPlus :size="14" />
      <span>新建文件夹</span>
    </div>
    <template v-if="showItemActions">
      <div class="context-menu-item" @click="emit('rename')">
        <Edit3 :size="14" />
        <span>重命名</span>
      </div>
      <div class="context-menu-item danger" @click="emit('delete')">
        <Trash2 :size="14" />
        <span>删除</span>
      </div>
    </template>
  </div>
</template>

<style scoped>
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
</style>
