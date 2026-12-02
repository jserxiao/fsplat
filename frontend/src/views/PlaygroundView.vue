<script setup>
import { ref, onMounted } from 'vue'
import {
  RotateCcw, Table2, Columns3, Play, Trash2, X,
  History, LayoutTemplate, Database, CheckCircle2
} from 'lucide-vue-next'
import SqlEditor from '../components/SqlEditor.vue'
import ResultTable from '../components/ResultTable.vue'
import { ExecuteSQL, ResetDatabase, GetTableList, GetTableSchema, GetTableData } from '../../wailsjs/go/main/App'

const sqlText = ref('')
const queryResult = ref(null)
const loading = ref(false)
const tables = ref([])
const selectedTable = ref(null)
const tableSchema = ref(null)
const history = ref([])
const resetMsg = ref('')

const sqlTemplates = [
  { label: '查询所有员工', sql: 'SELECT * FROM employees;' },
  { label: '部门工资统计', sql: "SELECT department AS 部门, COUNT(*) AS 人数, AVG(salary) AS 平均工资, MAX(salary) AS 最高工资, MIN(salary) AS 最低工资 FROM employees GROUP BY department;" },
  { label: 'JOIN 查询', sql: "SELECT e.name, e.salary, d.location, d.budget FROM employees e INNER JOIN departments d ON e.department = d.name ORDER BY d.location, e.salary DESC;" },
  { label: '订单统计', sql: "SELECT status AS 状态, COUNT(*) AS 数量, SUM(amount) AS 总金额 FROM orders GROUP BY status ORDER BY 总金额 DESC;" },
  { label: '高于平均工资', sql: "SELECT name, department, salary FROM employees WHERE salary > (SELECT AVG(salary) FROM employees) ORDER BY salary DESC;" },
  { label: '薪资等级', sql: "SELECT name, salary, CASE WHEN salary >= 20000 THEN '高薪' WHEN salary >= 15000 THEN '中薪' WHEN salary >= 10000 THEN '一般' ELSE '低薪' END AS 薪资等级 FROM employees ORDER BY salary DESC;" },
  { label: '学生选课成绩', sql: "SELECT s.name AS 学生, c.name AS 课程, e.score AS 成绩 FROM students s JOIN enrollments e ON s.id = e.student_id JOIN courses c ON e.course_id = c.id ORDER BY s.name;" },
  { label: '课程平均分', sql: "SELECT c.name AS 课程, AVG(e.score) AS 平均分, COUNT(*) AS 选课人数 FROM courses c JOIN enrollments e ON c.id = e.course_id GROUP BY c.id ORDER BY 平均分 DESC;" },
  { label: '商品分类树', sql: "SELECT c1.name AS 一级分类, c2.name AS 二级分类, COUNT(p.id) AS 商品数 FROM categories c1 JOIN categories c2 ON c2.parent_id = c1.id LEFT JOIN products p ON p.category_id = c2.id GROUP BY c2.id ORDER BY c1.name;" },
  { label: '表结构列表', sql: "SELECT name, type FROM sqlite_master WHERE type IN ('table','view','index') ORDER BY type, name;" },
]

onMounted(async () => {
  await loadTables()
})

async function loadTables() {
  try {
    const result = await GetTableList()
    tables.value = result.rows ? result.rows.map(r => r[0]) : []
  } catch (e) {
    console.error('加载表列表失败:', e)
  }
}

async function runSQL() {
  if (!sqlText.value.trim()) return
  loading.value = true
  try {
    queryResult.value = await ExecuteSQL(sqlText.value)
    if (!queryResult.value.error) {
      history.value.unshift({
        sql: sqlText.value,
        time: new Date().toLocaleTimeString(),
      })
      if (history.value.length > 20) history.value = history.value.slice(0, 20)
      const upperSQL = sqlText.value.toUpperCase().trim()
      if (upperSQL.startsWith('CREATE TABLE') || upperSQL.startsWith('DROP TABLE')) {
        await loadTables()
      }
    }
  } catch (e) {
    queryResult.value = { error: String(e) }
  } finally {
    loading.value = false
  }
}

async function resetDB() {
  try {
    await ResetDatabase()
    resetMsg.value = '数据库已重置！'
    queryResult.value = null
    await loadTables()
    setTimeout(() => { resetMsg.value = '' }, 3000)
  } catch (e) {
    resetMsg.value = '重置失败: ' + String(e)
  }
}

async function viewTable(tableName) {
  selectedTable.value = tableName
  sqlText.value = `SELECT * FROM ${tableName} LIMIT 50;`
  await runSQL()
}

async function viewSchema(tableName) {
  try {
    const result = await GetTableSchema(tableName)
    tableSchema.value = { table: tableName, result }
  } catch (e) {
    tableSchema.value = { result: { error: String(e) } }
  }
}

function loadTemplate(template) {
  sqlText.value = template.sql
}

function loadHistory(item) {
  sqlText.value = item.sql
}

function clearAll() {
  sqlText.value = ''
  queryResult.value = null
}
</script>

<template>
  <div class="playground-view">
    <!-- 左侧：数据库结构 -->
    <div class="db-panel">
      <div class="panel-header">
        <h3>数据库结构</h3>
        <button class="btn btn-ghost btn-sm" @click="resetDB" title="重置数据库">
          <RotateCcw :size="14" />
          重置
        </button>
      </div>
      <div v-if="resetMsg" class="reset-msg">
        <CheckCircle2 :size="14" class="reset-icon" />
        {{ resetMsg }}
      </div>
      <div class="panel-body">
        <div class="tables-list">
          <div v-for="table in tables" :key="table" class="table-item">
            <div class="table-name" @click="viewTable(table)">
              <Table2 :size="15" class="table-icon" />
              <span>{{ table }}</span>
            </div>
            <button class="btn btn-ghost btn-sm schema-btn" @click="viewSchema(table)">
              <Columns3 :size="12" />
              结构
            </button>
          </div>
        </div>
        
        <!-- SQL 模板 -->
        <div class="templates-section">
          <div class="section-title">
            <LayoutTemplate :size="13" class="section-icon" />
            快速模板
          </div>
          <a v-for="t in sqlTemplates" :key="t.label" class="template-item" @click="loadTemplate(t)">
            {{ t.label }}
          </a>
        </div>

        <!-- 历史记录 -->
        <div v-if="history.length > 0" class="history-section">
          <div class="section-title">
            <History :size="13" class="section-icon" />
            执行历史
          </div>
          <a v-for="(item, idx) in history" :key="idx" class="history-item" @click="loadHistory(item)">
            <span class="history-time">{{ item.time }}</span>
            <span class="history-sql">{{ item.sql.substring(0, 40) }}...</span>
          </a>
        </div>
      </div>
    </div>

    <!-- 右侧：编辑器和结果 -->
    <div class="playground-main">
      <!-- SQL 编辑器 -->
      <div class="editor-section">
        <div class="editor-toolbar">
          <span class="toolbar-title">SQL 查询</span>
          <div class="toolbar-actions">
            <button class="btn btn-ghost btn-sm" @click="clearAll">
              <Trash2 :size="14" />
              清空
            </button>
            <button class="btn btn-primary btn-sm" @click="runSQL" :disabled="loading">
              <Play :size="14" />
              {{ loading ? '执行中...' : '执行 (Ctrl+Enter)' }}
            </button>
          </div>
        </div>
        <div class="editor-container">
          <SqlEditor v-model="sqlText" @keydown.ctrl.enter="runSQL" />
        </div>
      </div>

      <!-- 表结构弹窗 -->
      <div v-if="tableSchema" class="schema-popup">
        <div class="schema-header">
          <span>
            <Columns3 :size="14" class="schema-header-icon" />
            {{ tableSchema.table }} 表结构
          </span>
          <button class="close-btn" @click="tableSchema = null">
            <X :size="16" />
          </button>
        </div>
        <ResultTable :result="tableSchema.result" max-height="200px" />
      </div>

      <!-- 结果 -->
      <div class="result-section">
        <div class="result-header">
          <Database :size="15" class="result-header-icon" />
          <span>查询结果</span>
        </div>
        <ResultTable :result="queryResult" max-height="100%" />
      </div>
    </div>
  </div>
</template>

<style scoped>
.playground-view {
  display: flex;
  height: 100%;
  overflow: hidden;
}

.db-panel {
  width: 240px;
  min-width: 240px;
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
}

.reset-msg {
  padding: 8px 16px;
  background: #d1fae5;
  color: #065f46;
  font-size: 13px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 6px;
}

.reset-icon {
  flex-shrink: 0;
}

.panel-body {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.tables-list {
  margin-bottom: 16px;
}

.table-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 8px;
  border-radius: var(--radius-sm);
}

.table-item:hover {
  background: #f1f5f9;
}

.table-name {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  flex: 1;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
  padding: 4px 0;
}

.table-icon {
  color: var(--text-secondary);
  flex-shrink: 0;
}

.schema-btn {
  font-size: 12px;
  padding: 2px 8px;
}

.templates-section, .history-section {
  margin-top: 16px;
}

.section-title {
  font-size: 12px;
  color: var(--text-secondary);
  font-weight: 600;
  text-transform: uppercase;
  padding: 8px;
  letter-spacing: 0.5px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.section-icon {
  color: var(--text-light);
}

.template-item {
  display: block;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: 13px;
  color: var(--text-primary);
  transition: background 0.2s;
}

.template-item:hover {
  background: #eef2ff;
  color: var(--primary);
}

.history-item {
  display: flex;
  flex-direction: column;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  gap: 2px;
}

.history-item:hover {
  background: #f1f5f9;
}

.history-time {
  font-size: 11px;
  color: var(--text-light);
}

.history-sql {
  font-size: 12px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: "Fira Code", monospace;
}

.playground-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 16px;
  gap: 12px;
}

.editor-section {
  display: flex;
  flex-direction: column;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.toolbar-title {
  font-size: 15px;
  font-weight: 600;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
}

.editor-container {
  height: 200px;
  min-height: 200px;
}

.schema-popup {
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  background: white;
  overflow: hidden;
}

.schema-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #f8fafc;
  border-bottom: 1px solid var(--border-color);
  font-size: 14px;
  font-weight: 600;
}

.schema-header span {
  display: flex;
  align-items: center;
  gap: 6px;
}

.schema-header-icon {
  color: var(--text-secondary);
}

.close-btn {
  background: none;
  border: none;
  cursor: pointer;
  color: var(--text-secondary);
  display: flex;
  align-items: center;
  padding: 0;
}

.close-btn:hover {
  color: var(--danger);
}

.result-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.result-header {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.result-header-icon {
  color: var(--text-secondary);
}
</style>
