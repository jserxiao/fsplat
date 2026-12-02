<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  CircleCheck, Circle, Trash2, Play, CheckCheck, Lightbulb,
  FileText, Eye, EyeOff, PartyPopper, XCircle, AlertTriangle, ChevronDown
} from 'lucide-vue-next'
import SqlEditor from '../components/SqlEditor.vue'
import ResultTable from '../components/ResultTable.vue'
import { GetExercises, GetExercise, ValidateExercise, ExecuteSQL } from '../../wailsjs/go/main/App'

const exercises = ref([])
const selectedExerciseId = ref(null)
const selectedExercise = ref(null)
const sqlText = ref('')
const loading = ref(false)
const validation = ref(null)
const showHint = ref(false)
const showSolution = ref(false)
const showExpected = ref(false)
const completedExercises = ref(new Set())

const categories = computed(() => {
  const cats = [...new Set(exercises.value.map(e => e.category))]
  return cats
})

const exercisesByCategory = computed(() => {
  const groups = {}
  exercises.value.forEach(e => {
    if (!groups[e.category]) groups[e.category] = []
    groups[e.category].push(e)
  })
  Object.keys(groups).forEach(k => {
    groups[k].sort((a, b) => a.order - b.order)
  })
  return groups
})

const completedCount = computed(() => completedExercises.value.size)
const totalCount = computed(() => exercises.value.length)

onMounted(async () => {
  try {
    const data = await GetExercises()
    exercises.value = data || []
    if (exercises.value.length > 0) {
      selectExercise(exercises.value[0].id)
    }
  } catch (e) {
    console.error('加载练习失败:', e)
  }
})

async function selectExercise(id) {
  selectedExerciseId.value = id
  try {
    const ex = await GetExercise(id)
    selectedExercise.value = ex
    sqlText.value = ''
    validation.value = null
    showHint.value = false
    showSolution.value = false
    showExpected.value = false
  } catch (e) {
    console.error('加载练习详情失败:', e)
  }
}

async function runSQL() {
  if (!sqlText.value.trim()) return
  loading.value = true
  try {
    validation.value = await ValidateExercise(selectedExerciseId.value, sqlText.value)
    if (validation.value.success) {
      completedExercises.value.add(selectedExerciseId.value)
    }
  } catch (e) {
    validation.value = { error: String(e) }
  } finally {
    loading.value = false
  }
}

async function tryDirectRun() {
  if (!sqlText.value.trim()) return
  loading.value = true
  try {
    const result = await ExecuteSQL(sqlText.value)
    validation.value = {
      success: !result.error,
      message: result.message || result.error,
      error: result.error,
      yourResult: result,
    }
  } catch (e) {
    validation.value = { error: String(e) }
  } finally {
    loading.value = false
  }
}

function clearSQL() {
  sqlText.value = ''
  validation.value = null
}

function loadSolution() {
  if (selectedExercise.value?.solution) {
    sqlText.value = selectedExercise.value.solution
    showSolution.value = true
  }
}

function categoryTagClass(cat) {
  if (cat.startsWith('01')) return 'tag-design'
  if (cat.startsWith('02')) return 'tag-hardcore'
  if (cat.startsWith('03')) return 'tag-design'
  if (cat.startsWith('04')) return 'tag-design'
  if (cat.startsWith('05')) return 'tag-impl'
  if (cat.startsWith('06')) return 'tag-ops'
  if (cat.startsWith('07')) return 'tag-ops'
  if (cat.startsWith('08')) return 'tag-security'
  return 'tag-advanced'
}

function difficultyClass(diff) {
  if (diff === '入门') return 'tag-easy'
  if (diff === '进阶') return 'tag-medium'
  return 'tag-hard'
}

function isCompleted(id) {
  return completedExercises.value.has(id)
}
</script>

<template>
  <div class="exercise-view">
    <!-- 左侧练习列表 -->
    <div class="exercise-list">
      <div class="list-header">
        <h3>练习列表</h3>
        <div class="progress-info">
          <span>{{ completedCount }}/{{ totalCount }}</span>
        </div>
      </div>
      <div class="progress-bar">
        <div class="progress-fill" :style="{ width: totalCount > 0 ? (completedCount / totalCount * 100) + '%' : '0%' }"></div>
      </div>
      <div class="list-body">
        <div v-for="cat in categories" :key="cat" class="category-group">
          <div class="category-title">
            <span :class="['tag', categoryTagClass(cat)]">{{ cat }}</span>
          </div>
          <a
            v-for="ex in exercisesByCategory[cat]"
            :key="ex.id"
            :class="['exercise-item', { active: selectedExerciseId === ex.id }]"
            @click="selectExercise(ex.id)"
          >
            <CircleCheck v-if="isCompleted(ex.id)" :size="16" class="check-icon completed" />
            <Circle v-else :size="16" class="check-icon placeholder" />
            <span class="exercise-order">{{ ex.order }}</span>
            <span class="exercise-title">{{ ex.title }}</span>
          </a>
        </div>
      </div>
    </div>

    <!-- 右侧练习内容 -->
    <div class="exercise-content" v-if="selectedExercise">
      <div class="content-body">
        <!-- 练习信息 -->
        <div class="exercise-header">
          <div class="header-left">
            <h2>{{ selectedExercise.title }}</h2>
            <div class="exercise-tags">
              <span :class="['tag', categoryTagClass(selectedExercise.category)]">{{ selectedExercise.category }}</span>
              <span :class="['tag', difficultyClass(selectedExercise.difficulty)]">{{ selectedExercise.difficulty }}</span>
            </div>
          </div>
          <span v-if="isCompleted(selectedExerciseId)" class="completed-badge">
            <CircleCheck :size="14" />
            已完成
          </span>
        </div>

        <div class="exercise-desc">
          <div class="desc-label">题目要求</div>
          <div class="desc-text">{{ selectedExercise.description }}</div>
        </div>

        <!-- 提示 -->
        <div class="hint-section">
          <button class="btn btn-ghost btn-sm" @click="showHint = !showHint">
            <Lightbulb :size="14" />
            {{ showHint ? '隐藏提示' : '查看提示' }}
          </button>
          <div v-if="showHint" class="hint-box">
            <Lightbulb :size="16" class="hint-icon" />
            <span>{{ selectedExercise.hint }}</span>
          </div>
        </div>

        <!-- SQL 编辑器 -->
        <div class="editor-section">
          <div class="editor-toolbar">
            <span class="toolbar-title">编写 SQL</span>
            <div class="toolbar-actions">
              <button class="btn btn-ghost btn-sm" @click="clearSQL">
                <Trash2 :size="14" />
                清空
              </button>
              <button class="btn btn-ghost btn-sm" @click="tryDirectRun" :disabled="loading">
                <Play :size="14" />
                直接执行
              </button>
              <button class="btn btn-success btn-sm" @click="runSQL" :disabled="loading">
                <CheckCheck :size="14" />
                {{ loading ? '验证中...' : '提交验证' }}
              </button>
            </div>
          </div>
          <div class="editor-container">
            <SqlEditor v-model="sqlText" />
          </div>
        </div>

        <!-- 验证结果 -->
        <div v-if="validation" class="validation-section">
          <div v-if="validation.success" class="validation-success">
            <PartyPopper :size="18" class="result-icon" />
            <span>{{ validation.message }}</span>
          </div>
          <div v-else-if="validation.error" class="validation-error">
            <XCircle :size="18" class="result-icon" />
            <span>{{ validation.error }}</span>
          </div>
          <div v-else class="validation-fail">
            <AlertTriangle :size="18" class="result-icon" />
            <span>{{ validation.message }}</span>
          </div>

          <!-- 你的结果 -->
          <div v-if="validation.yourResult" class="result-block">
            <div class="result-block-header">
              <span>你的查询结果</span>
            </div>
            <ResultTable :result="validation.yourResult" max-height="250px" />
          </div>

          <!-- 期望结果 -->
          <div v-if="validation.expectedResult && !validation.success" class="result-block">
            <div class="result-block-header">
              <span>参考答案结果</span>
              <button class="btn btn-ghost btn-sm" @click="showExpected = !showExpected">
                <Eye v-if="!showExpected" :size="14" />
                <EyeOff v-else :size="14" />
                {{ showExpected ? '隐藏' : '显示' }}
              </button>
            </div>
            <ResultTable v-if="showExpected" :result="validation.expectedResult" max-height="250px" />
          </div>
        </div>

        <!-- 查看答案 -->
        <div class="solution-section">
          <button class="btn btn-ghost btn-sm" @click="showSolution = !showSolution">
            <FileText :size="14" />
            {{ showSolution ? '隐藏答案' : '查看答案' }}
          </button>
          <div v-if="showSolution" class="solution-box">
            <pre>{{ selectedExercise.solution }}</pre>
            <button class="btn btn-primary btn-sm" @click="loadSolution">
              <ChevronDown :size="14" />
              加载到编辑器
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.exercise-view {
  display: flex;
  height: 100%;
  overflow: hidden;
}

.exercise-list {
  width: 240px;
  min-width: 240px;
  background: white;
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.list-header {
  padding: 16px;
  padding-bottom: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.list-header h3 {
  font-size: 15px;
  font-weight: 600;
}

.progress-info {
  font-size: 13px;
  color: var(--text-secondary);
  font-weight: 600;
}

.progress-bar {
  height: 4px;
  background: #e2e8f0;
  margin: 0 16px 8px;
  border-radius: 2px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: var(--success);
  transition: width 0.3s;
  border-radius: 2px;
}

.list-body {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.category-group {
  margin-bottom: 12px;
}

.category-title {
  padding: 8px 8px 4px;
}

.exercise-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.2s;
  color: var(--text-primary);
}

.exercise-item:hover {
  background: #f1f5f9;
}

.exercise-item.active {
  background: #eef2ff;
  color: var(--primary);
  font-weight: 500;
}

.check-icon {
  flex-shrink: 0;
}

.check-icon.completed {
  color: var(--success);
}

.check-icon.placeholder {
  color: #cbd5e1;
}

.exercise-order {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
}

.exercise-title {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.exercise-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
  background: var(--bg-card);
}

.exercise-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 16px;
}

.header-left h2 {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 6px;
}

.exercise-tags {
  display: flex;
  gap: 6px;
}

.completed-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: #d1fae5;
  color: #059669;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
}

.exercise-desc {
  background: #f8fafc;
  border: 1px solid var(--border-color);
  border-radius: var(--radius);
  padding: 16px;
  margin-bottom: 16px;
}

.desc-label {
  font-size: 13px;
  color: var(--text-secondary);
  font-weight: 600;
  margin-bottom: 6px;
}

.desc-text {
  font-size: 15px;
  color: var(--text-primary);
  line-height: 1.6;
}

.hint-section {
  margin-bottom: 16px;
}

.hint-box {
  margin-top: 8px;
  padding: 12px 16px;
  background: #fef3c7;
  border: 1px solid #fde68a;
  border-radius: var(--radius-sm);
  color: #92400e;
  font-size: 14px;
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.hint-icon {
  flex-shrink: 0;
  margin-top: 1px;
  color: #d97706;
}

.editor-section {
  margin-bottom: 16px;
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
  height: 160px;
  min-height: 160px;
}

.validation-section {
  margin-bottom: 16px;
}

.validation-success {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #d1fae5;
  border: 1px solid #6ee7b7;
  border-radius: var(--radius-sm);
  color: #065f46;
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 12px;
}

.validation-error {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #fee2e2;
  border: 1px solid #fca5a5;
  border-radius: var(--radius-sm);
  color: #991b1b;
  font-size: 14px;
  margin-bottom: 12px;
}

.validation-fail {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #fef3c7;
  border: 1px solid #fde68a;
  border-radius: var(--radius-sm);
  color: #92400e;
  font-size: 14px;
  margin-bottom: 12px;
}

.result-icon {
  flex-shrink: 0;
}

.result-block {
  margin-bottom: 12px;
}

.result-block-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
}

.solution-section {
  margin-top: 16px;
}

.solution-box {
  margin-top: 8px;
  padding: 16px;
  background: #1e293b;
  border-radius: var(--radius-sm);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.solution-box pre {
  color: #e2e8f0;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
