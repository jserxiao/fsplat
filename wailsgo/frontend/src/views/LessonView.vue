<script setup>
import { ref, computed, onMounted } from 'vue'
import { Play, Trash2, ArrowDownToLine, Code2 } from 'lucide-vue-next'
import SqlEditor from '../components/SqlEditor.vue'
import ResultTable from '../components/ResultTable.vue'
import { renderMarkdown } from '../utils/markdown'
import { ExecuteSQL, GetLessons, GetLesson } from '../../wailsjs/go/main/App'

const lessons = ref([])
const selectedLessonId = ref(null)
const selectedLesson = ref(null)
const lessonContent = ref('')
const sqlText = ref('')
const queryResult = ref(null)
const loading = ref(false)
const showExample = ref(false)

const categories = computed(() => {
  const cats = [...new Set(lessons.value.map(l => l.category))]
  cats.sort((a, b) => {
    // 提取分类前缀数字（如 "01" → 1）进行排序
    const numA = parseInt(a.substring(0, 2), 10) || 0
    const numB = parseInt(b.substring(0, 2), 10) || 0
    if (numA !== numB) return numA - numB
    return a.localeCompare(b)
  })
  return cats
})

const lessonsByCategory = computed(() => {
  const groups = {}
  lessons.value.forEach(l => {
    if (!groups[l.category]) groups[l.category] = []
    groups[l.category].push(l)
  })
  Object.keys(groups).forEach(k => {
    groups[k].sort((a, b) => a.order - b.order)
  })
  return groups
})

onMounted(async () => {
  try {
    const data = await GetLessons()
    lessons.value = data || []
    if (lessons.value.length > 0) {
      selectLesson(lessons.value[0].id)
    }
  } catch (e) {
    console.error('加载课程失败:', e)
  }
})

async function selectLesson(id) {
  selectedLessonId.value = id
  try {
    const lesson = await GetLesson(id)
    selectedLesson.value = lesson
    lessonContent.value = renderMarkdown(lesson.content)
    sqlText.value = lesson.example || ''
    queryResult.value = null
    showExample.value = false
  } catch (e) {
    console.error('加载课程详情失败:', e)
  }
}

async function runSQL() {
  if (!sqlText.value.trim()) return
  loading.value = true
  try {
    queryResult.value = await ExecuteSQL(sqlText.value)
  } catch (e) {
    queryResult.value = { error: String(e) }
  } finally {
    loading.value = false
  }
}

function loadExample() {
  if (selectedLesson.value?.example) {
    sqlText.value = selectedLesson.value.example
  }
}

function clearSQL() {
  sqlText.value = ''
  queryResult.value = null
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
</script>

<template>
  <div class="lesson-view">
    <!-- 左侧课程列表 -->
    <div class="lesson-list">
      <div class="list-header">
        <h3>课程列表</h3>
        <span class="lesson-count">{{ lessons.length }} 节</span>
      </div>
      <div class="list-body">
        <div v-for="cat in categories" :key="cat" class="category-group">
          <div class="category-title">
            <span :class="['tag', categoryTagClass(cat)]">{{ cat }}</span>
          </div>
          <a
            v-for="lesson in lessonsByCategory[cat]"
            :key="lesson.id"
            :class="['lesson-item', { active: selectedLessonId === lesson.id }]"
            @click="selectLesson(lesson.id)"
          >
            <span class="lesson-order">{{ lesson.order }}</span>
            <span class="lesson-title">{{ lesson.title }}</span>
          </a>
        </div>
      </div>
    </div>

    <!-- 右侧课程内容 -->
    <div class="lesson-content">
      <div v-if="selectedLesson" class="content-body">
        <!-- 课程信息 -->
        <div class="lesson-header">
          <h2>{{ selectedLesson.title }}</h2>
          <div class="lesson-tags">
            <span :class="['tag', categoryTagClass(selectedLesson.category)]">{{ selectedLesson.category }}</span>
            <span :class="['tag', difficultyClass(selectedLesson.difficulty)]">{{ selectedLesson.difficulty }}</span>
          </div>
        </div>

        <p class="lesson-desc">{{ selectedLesson.description }}</p>

        <!-- Markdown 内容 -->
        <div class="markdown" v-html="lessonContent"></div>

        <!-- 示例代码 -->
        <div v-if="selectedLesson.example" class="example-section">
          <div class="example-header">
            <h4><Code2 :size="16" class="header-icon" />示例 SQL</h4>
            <button class="btn btn-ghost btn-sm" @click="loadExample">
              <ArrowDownToLine :size="14" />
              加载到编辑器
            </button>
          </div>
          <pre class="example-code">{{ selectedLesson.example }}</pre>
        </div>

        <!-- SQL 编辑器 -->
        <div class="editor-section">
          <div class="editor-toolbar">
            <span class="toolbar-title">动手练习</span>
            <div class="toolbar-actions">
              <button class="btn btn-ghost btn-sm" @click="clearSQL">
                <Trash2 :size="14" />
                清空
              </button>
              <button class="btn btn-primary btn-sm" @click="runSQL" :disabled="loading">
                <Play :size="14" />
                {{ loading ? '执行中...' : '执行 SQL' }}
              </button>
            </div>
          </div>
          <div class="editor-container">
            <SqlEditor v-model="sqlText" />
          </div>
        </div>

        <!-- 结果 -->
        <div class="result-section">
          <div class="result-header">
            <h4>执行结果</h4>
          </div>
          <ResultTable :result="queryResult" max-height="300px" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.lesson-view {
  display: flex;
  height: 100%;
  overflow: hidden;
}

.lesson-list {
  width: 240px;
  min-width: 240px;
  background: white;
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.list-header {
  padding: 16px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.list-header h3 {
  font-size: 15px;
  font-weight: 600;
}

.lesson-count {
  font-size: 12px;
  color: var(--text-light);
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

.lesson-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.2s;
  color: var(--text-primary);
}

.lesson-item:hover {
  background: #f1f5f9;
}

.lesson-item.active {
  background: #eef2ff;
  color: var(--primary);
  font-weight: 500;
}

.lesson-order {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: #e2e8f0;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
}

.lesson-item.active .lesson-order {
  background: var(--primary);
  color: white;
}

.lesson-title {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.lesson-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
  background: var(--bg-card);
}

.lesson-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.lesson-header h2 {
  font-size: 22px;
  font-weight: 700;
}

.lesson-tags {
  display: flex;
  gap: 6px;
}

.lesson-desc {
  color: var(--text-secondary);
  margin-bottom: 20px;
  font-size: 14px;
}

.example-section {
  margin: 20px 0;
}

.example-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.example-header h4 {
  font-size: 15px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.header-icon {
  color: var(--text-secondary);
}

.example-code {
  background: #1e293b;
  color: #e2e8f0;
  padding: 14px 18px;
  border-radius: var(--radius-sm);
  font-size: 13px;
  line-height: 1.6;
  overflow-x: auto;
  white-space: pre;
}

.editor-section {
  margin: 20px 0;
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
  height: 180px;
  min-height: 180px;
}

.result-section {
  margin-top: 16px;
}

.result-header {
  margin-bottom: 8px;
}

.result-header h4 {
  font-size: 15px;
  font-weight: 600;
}
</style>
