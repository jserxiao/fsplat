<script setup>
import { AlertTriangle, CheckCircle2, Table2, Inbox } from 'lucide-vue-next'

const props = defineProps({
  result: { type: Object, default: null },
  maxHeight: { type: String, default: '400px' },
})

function formatCell(value) {
  if (value === null || value === undefined) return 'NULL'
  if (typeof value === 'number') {
    if (Number.isInteger(value)) return value.toString()
    return value.toFixed(2)
  }
  return String(value)
}

function cellClass(value) {
  if (value === null || value === undefined) return 'cell-null'
  return ''
}
</script>

<template>
  <div class="result-table-wrapper" :style="{ maxHeight }">
    <div v-if="result && result.error" class="result-error">
      <AlertTriangle :size="18" class="error-icon" />
      <span>{{ result.error }}</span>
    </div>
    
    <div v-else-if="result && result.columns && result.columns.length > 0" class="result-table-container">
      <div class="result-meta">
        <span class="result-message">{{ result.message }}</span>
      </div>
      <table class="result-table">
        <thead>
          <tr>
            <th class="row-index-col">#</th>
            <th v-for="col in result.columns" :key="col">{{ col }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, index) in result.rows" :key="index">
            <td class="row-index-col">{{ index + 1 }}</td>
            <td v-for="(cell, ci) in row" :key="ci" :class="cellClass(cell)">{{ formatCell(cell) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    
    <div v-else-if="result && result.message && !result.columns" class="result-info">
      <CheckCircle2 :size="18" class="info-icon" />
      <span>{{ result.message }}</span>
    </div>
    
    <div v-else-if="result && result.rows && result.rows.length === 0 && result.columns" class="result-empty">
      <Inbox :size="32" class="empty-icon" />
      <span>{{ result.message || '查询成功，但没有返回数据' }}</span>
    </div>
    
    <div v-else class="result-placeholder">
      <Table2 :size="36" class="placeholder-icon" />
      <span>执行 SQL 查看结果</span>
    </div>
  </div>
</template>

<style scoped>
.result-table-wrapper {
  overflow: auto;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  background: white;
}

.result-table-container {
  display: flex;
  flex-direction: column;
}

.result-meta {
  padding: 8px 12px;
  background: #f8fafc;
  border-bottom: 1px solid var(--border-color);
  font-size: 13px;
  color: var(--text-secondary);
}

.result-message {
  color: var(--success);
  font-weight: 500;
}

.result-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.result-table th {
  background: #f1f5f9;
  color: var(--text-primary);
  font-weight: 600;
  text-align: left;
  padding: 8px 12px;
  border-bottom: 2px solid var(--border-color);
  white-space: nowrap;
  position: sticky;
  top: 0;
  z-index: 1;
}

.result-table td {
  padding: 6px 12px;
  border-bottom: 1px solid var(--border-color);
  color: var(--text-primary);
  white-space: nowrap;
}

.result-table tbody tr:hover {
  background: #f8fafc;
}

.row-index-col {
  color: var(--text-light);
  text-align: right;
  user-select: none;
  width: 50px;
  min-width: 50px;
}

.cell-null {
  color: var(--text-light);
  font-style: italic;
}

.result-error {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 16px;
  color: var(--danger);
  background: #fef2f2;
  font-size: 14px;
}

.error-icon {
  flex-shrink: 0;
}

.result-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 16px;
  color: var(--success);
  background: #f0fdf4;
  font-size: 14px;
}

.info-icon {
  flex-shrink: 0;
}

.result-empty {
  padding: 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: var(--text-secondary);
}

.empty-icon {
  color: var(--text-light);
}

.result-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 48px;
  color: var(--text-light);
  height: 100%;
  min-height: 200px;
}

.placeholder-icon {
  color: #cbd5e1;
}
</style>
