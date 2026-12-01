<script setup>
import { ref } from 'vue'
import { Upload, FileText, X, CheckCircle, AlertCircle, Download } from 'lucide-vue-next'
import { ImportLessons, ImportExercises, GetLessonTemplate, GetExerciseTemplate } from '../../wailsjs/go/main/App'

const emit = defineEmits(['imported', 'close'])

const activeTab = ref('lessons') // 'lessons' | 'exercises'
const jsonText = ref('')
const result = ref(null)
const loading = ref(false)
const dragOver = ref(false)

function close() {
  emit('close')
}

async function loadTemplate() {
  try {
    if (activeTab.value === 'lessons') {
      jsonText.value = await GetLessonTemplate()
    } else {
      jsonText.value = await GetExerciseTemplate()
    }
  } catch (e) {
    console.error('加载模板失败:', e)
  }
}

async function doImport() {
  if (!jsonText.value.trim()) {
    result.value = { success: false, message: '请输入 JSON 内容' }
    return
  }
  loading.value = true
  try {
    if (activeTab.value === 'lessons') {
      result.value = await ImportLessons(jsonText.value)
    } else {
      result.value = await ImportExercises(jsonText.value)
    }
    if (result.value.success) {
      emit('imported')
    }
  } catch (e) {
    result.value = { success: false, message: String(e) }
  } finally {
    loading.value = false
  }
}

function onDrop(e) {
  dragOver.value = false
  const files = e.dataTransfer.files
  if (files.length > 0) {
    const file = files[0]
    if (file.name.endsWith('.json')) {
      const reader = new FileReader()
      reader.onload = (ev) => {
        jsonText.value = ev.target.result
      }
      reader.readAsText(file)
    }
  }
}

function onFileSelect(e) {
  const files = e.target.files
  if (files.length > 0) {
    const file = files[0]
    const reader = new FileReader()
    reader.onload = (ev) => {
      jsonText.value = ev.target.result
    }
    reader.readAsText(file)
  }
}
</script>

<template>
  <div class="modal-overlay" @click.self="close">
    <div class="modal-box">
      <!-- 头部 -->
      <div class="modal-header">
        <div class="header-left">
          <Upload :size="20" class="header-icon" />
          <h3>导入课程 / 练习</h3>
        </div>
        <button class="close-btn" @click="close">
          <X :size="18" />
        </button>
      </div>

      <!-- Tab 切换 -->
      <div class="tab-bar">
        <a :class="['tab-item', { active: activeTab === 'lessons' }]" @click="activeTab = 'lessons'; result = null">
          <FileText :size="15" />
          课程 JSON
        </a>
        <a :class="['tab-item', { active: activeTab === 'exercises' }]" @click="activeTab = 'exercises'; result = null">
          <FileText :size="15" />
          练习 JSON
        </a>
      </div>

      <!-- 说明 -->
      <div class="info-bar">
        <span>粘贴 JSON 数组或拖拽 .json 文件到下方区域</span>
        <button class="btn btn-ghost btn-sm" @click="loadTemplate">
          <Download :size="14" />
          加载模板
        </button>
      </div>

      <!-- 拖放区 -->
      <div
        :class="['drop-zone', { dragover: dragOver }]"
        @dragover.prevent="dragOver = true"
        @dragleave.prevent="dragOver = false"
        @drop.prevent="onDrop"
      >
        <textarea
          v-model="jsonText"
          class="json-input"
          placeholder='[
  {
    "id": "my-lesson",
    "title": "自定义课程",
    "category": "05 SQL与迁移",
    "difficulty": "入门",
    "order": 99,
    "description": "课程简介",
    "content": "## Markdown 内容",
    "example": "SELECT 1;"
  }
]'
          spellcheck="false"
        ></textarea>
      </div>

      <!-- 隐藏文件输入 -->
      <input type="file" accept=".json" @change="onFileSelect" ref="fileInput" style="display:none" />

      <!-- 结果 -->
      <div v-if="result" :class="['result-box', result.success ? 'result-ok' : 'result-err']">
        <CheckCircle v-if="result.success" :size="16" />
        <AlertCircle v-else :size="16" />
        <span>{{ result.message }}</span>
        <span v-if="result.error" class="err-detail">{{ result.error }}</span>
      </div>

      <!-- 底部 -->
      <div class="modal-footer">
        <button class="btn btn-ghost" @click="close">取消</button>
        <button class="btn btn-primary" @click="doImport" :disabled="loading || !jsonText.trim()">
          <Upload :size="15" />
          {{ loading ? '导入中...' : '确认导入' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-box {
  background: white;
  border-radius: 10px;
  width: 640px;
  max-width: 90vw;
  max-height: 85vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-color);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.header-left h3 {
  font-size: 17px;
  font-weight: 600;
}

.header-icon {
  color: var(--primary);
}

.close-btn {
  background: none;
  border: none;
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  color: var(--text-secondary);
  transition: all 0.2s;
}

.close-btn:hover {
  background: #f1f5f9;
  color: var(--text-primary);
}

.tab-bar {
  display: flex;
  gap: 4px;
  padding: 12px 20px 0;
}

.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: 6px 6px 0 0;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-secondary);
  border-bottom: 2px solid transparent;
  transition: all 0.2s;
}

.tab-item:hover {
  background: #f8fafc;
}

.tab-item.active {
  color: var(--primary);
  border-bottom-color: var(--primary);
}

.info-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 20px;
  font-size: 13px;
  color: var(--text-light);
}

.drop-zone {
  margin: 0 20px;
  border: 2px dashed var(--border-color);
  border-radius: 8px;
  flex: 1;
  min-height: 240px;
  overflow: hidden;
  transition: border-color 0.2s;
}

.drop-zone.dragover {
  border-color: var(--primary);
  background: #eef2ff;
}

.json-input {
  width: 100%;
  height: 100%;
  min-height: 240px;
  border: none;
  outline: none;
  resize: none;
  padding: 14px 16px;
  font-family: "Fira Code", "Cascadia Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 1.6;
  background: transparent;
  color: var(--text-primary);
}

.result-box {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 12px 20px 0;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 14px;
}

.result-ok {
  background: #d1fae5;
  color: #065f46;
}

.result-err {
  background: #fee2e2;
  color: #991b1b;
}

.err-detail {
  font-size: 12px;
  opacity: 0.8;
  margin-left: 4px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 16px 20px;
  border-top: 1px solid var(--border-color);
  margin-top: 12px;
}
</style>
