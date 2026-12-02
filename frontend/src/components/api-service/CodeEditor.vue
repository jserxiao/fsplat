<script setup>
import { ref, watch, computed, nextTick, onMounted } from 'vue'
import { highlightGoCode, goHighlightCSS } from '../../utils/goHighlight.js'

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '' },
  readonly: { type: Boolean, default: false },
  minHeight: { type: String, default: '200px' },
  language: { type: String, default: 'go' },
})

const emit = defineEmits(['update:modelValue', 'change'])

const textareaRef = ref(null)
const highlightRef = ref(null)
const lineNumbersRef = ref(null)
const localValue = ref(props.modelValue)

// 同步外部值变化
watch(() => props.modelValue, (val) => {
  if (val !== localValue.value) {
    localValue.value = val
  }
})

// 高亮后的 HTML
const highlightedCode = computed(() => {
  return highlightGoCode(localValue.value || '')
})

// 行号列表
const lineCount = computed(() => {
  const lines = (localValue.value || '').split('\n')
  return lines.length
})

const lineNumbersList = computed(() => {
  return Array.from({ length: lineCount.value }, (_, i) => i + 1)
})

function onInput(e) {
  localValue.value = e.target.value
  emit('update:modelValue', localValue.value)
  emit('change')
}

function onScroll() {
  if (highlightRef.value && textareaRef.value) {
    highlightRef.value.scrollTop = textareaRef.value.scrollTop
    highlightRef.value.scrollLeft = textareaRef.value.scrollLeft
  }
  if (lineNumbersRef.value && textareaRef.value) {
    lineNumbersRef.value.scrollTop = textareaRef.value.scrollTop
  }
}

// Tab 键支持：插入 4 空格
function handleTab(e) {
  if (props.readonly) return
  e.preventDefault()
  const ta = e.target
  const start = ta.selectionStart
  const end = ta.selectionEnd
  const val = localValue.value
  const indent = '    '
  localValue.value = val.substring(0, start) + indent + val.substring(end)
  emit('update:modelValue', localValue.value)
  emit('change')
  nextTick(() => {
    ta.selectionStart = ta.selectionEnd = start + indent.length
  })
}

// 同步滚动位置
onMounted(() => {
  onScroll()
})
</script>

<template>
  <div class="code-editor" :style="{ minHeight }">
    <!-- 行号栏 -->
    <div class="line-numbers" ref="lineNumbersRef">
      <div v-for="n in lineNumbersList" :key="n" class="line-number">{{ n }}</div>
    </div>

    <!-- 高亮显示层 -->
    <div class="highlight-layer" ref="highlightRef">
      <pre class="highlight-pre" v-html="highlightedCode + '\n'"></pre>
    </div>

    <!-- textarea 输入层（透明文字） -->
    <textarea
      ref="textareaRef"
      :value="localValue"
      :placeholder="placeholder"
      :readonly="readonly"
      class="editor-textarea"
      spellcheck="false"
      @input="onInput"
      @scroll="onScroll"
      @keydown.tab="handleTab"
    ></textarea>
  </div>
</template>

<style scoped>
.code-editor {
  display: flex;
  position: relative;
  background: #1e293b;
  border-radius: var(--radius-sm);
  overflow: hidden;
  flex: 1;
}

.line-numbers {
  width: 48px;
  min-width: 48px;
  background: #161e2e;
  padding: 12px 0;
  overflow: hidden;
  text-align: right;
  user-select: none;
  flex-shrink: 0;
}

.line-number {
  color: #475569;
  font-family: "Fira Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 21px;
  padding-right: 10px;
}

/* 高亮显示层 */
.highlight-layer {
  position: absolute;
  left: 48px;
  top: 0;
  right: 0;
  bottom: 0;
  overflow: auto;
  pointer-events: none;
}

.highlight-pre {
  margin: 0;
  padding: 12px 16px;
  font-family: "Fira Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 21px;
  white-space: pre;
  color: #e2e8f0;
  min-height: 100%;
}

/* textarea 输入层（文字透明，覆盖在高亮层上） */
.editor-textarea {
  position: absolute;
  left: 48px;
  top: 0;
  right: 0;
  bottom: 0;
  width: calc(100% - 48px);
  background: transparent;
  color: transparent;
  caret-color: #e2e8f0;
  border: none;
  outline: none;
  padding: 12px 16px;
  font-family: "Fira Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 21px;
  resize: none;
  white-space: pre;
  overflow: auto;
}

.editor-textarea::placeholder {
  color: #475569;
}

.editor-textarea::selection {
  background: rgba(79, 70, 229, 0.3);
}

/* Go 语法高亮颜色 */
:deep(.go-keyword) { color: #c792ea; font-weight: 500; }
:deep(.go-string) { color: #c3e88d; }
:deep(.go-comment) { color: #546e7a; font-style: italic; }
:deep(.go-number) { color: #f78c6c; }
:deep(.go-type) { color: #ffcb6b; }
:deep(.go-constant) { color: #f78c6c; font-weight: 500; }
:deep(.go-builtin) { color: #82aaff; font-weight: 500; }
:deep(.go-func) { color: #82aaff; }
:deep(.go-package) { color: #ffcb6b; }
</style>
