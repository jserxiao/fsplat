<script setup>
import { ref } from 'vue'
import { ChevronRight, ChevronDown, RefreshCw, X } from 'lucide-vue-next'

const props = defineProps({
  logs: { type: Array, default: () => [] },
  visible: { type: Boolean, default: true },
})

const emit = defineEmits([
  'close',    // () => void
  'clear',    // () => void
])

const collapsed = ref(false)

function toggleCollapse() {
  collapsed.value = !collapsed.value
}
</script>

<template>
  <div
    v-if="visible"
    :class="['bottom-panel log-panel', { collapsed }]"
  >
    <div class="bottom-panel-header" @click="toggleCollapse">
      <component :is="collapsed ? ChevronRight : ChevronDown" :size="14" />
      <span class="bottom-panel-title">运行日志</span>
      <button class="btn btn-ghost btn-sm bottom-panel-action" @click.stop="emit('clear')" title="清空">
        <RefreshCw :size="12" />
      </button>
      <button class="btn btn-ghost btn-sm bottom-panel-close" @click.stop="emit('close')" title="关闭">
        <X :size="14" />
      </button>
    </div>
    <div v-show="!collapsed" class="bottom-panel-body log-container">
      <div v-for="(log, idx) in logs" :key="idx" :class="['log-line', log.level]">
        <span class="log-time">{{ log.time }}</span>
        <span class="log-level">[{{ log.level }}]</span>
        <span class="log-msg">{{ log.message }}</span>
      </div>
      <div v-if="logs.length === 0" class="log-empty">暂无日志</div>
    </div>
  </div>
</template>

<style scoped>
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
  background: #162032;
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

.bottom-panel-body {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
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
</style>
