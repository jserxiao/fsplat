<script setup>
import { ref, watch, onMounted, nextTick } from 'vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '在此输入 SQL 语句...' },
  readonly: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])

const textarea = ref(null)
const lineNumbers = ref(null)
const localValue = ref(props.modelValue)
const lineCount = ref(1)

watch(() => props.modelValue, (val) => {
  localValue.value = val
  updateLineCount()
  nextTick(() => syncScroll())
})

function onInput(e) {
  localValue.value = e.target.value
  emit('update:modelValue', localValue.value)
  updateLineCount()
}

function updateLineCount() {
  const lines = localValue.value.split('\n')
  lineCount.value = lines.length
}

function syncScroll() {
  if (textarea.value && lineNumbers.value) {
    lineNumbers.value.scrollTop = textarea.value.scrollTop
  }
}

function onScroll() {
  syncScroll()
}

function handleTab(e) {
  e.preventDefault()
  const start = e.target.selectionStart
  const end = e.target.selectionEnd
  const val = localValue.value
  localValue.value = val.substring(0, start) + '  ' + val.substring(end)
  emit('update:modelValue', localValue.value)
  nextTick(() => {
    e.target.selectionStart = e.target.selectionEnd = start + 2
    updateLineCount()
  })
}

onMounted(() => {
  updateLineCount()
})

const lineNumbersList = () => {
  return Array.from({ length: lineCount.value }, (_, i) => i + 1)
}
</script>

<template>
  <div class="sql-editor">
    <div class="line-numbers" ref="lineNumbers">
      <div v-for="n in lineNumbersList()" :key="n" class="line-number">{{ n }}</div>
    </div>
    <textarea
      ref="textarea"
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
.sql-editor {
  display: flex;
  height: 100%;
  background: #1e293b;
  border-radius: var(--radius-sm);
  overflow: hidden;
  position: relative;
}

.line-numbers {
  width: 44px;
  min-width: 44px;
  background: #1e293b;
  padding: 12px 0;
  overflow: hidden;
  text-align: right;
  user-select: none;
}

.line-number {
  color: #475569;
  font-family: "Fira Code", "Consolas", monospace;
  font-size: 13px;
  line-height: 21px;
  padding-right: 10px;
}

.editor-textarea {
  flex: 1;
  background: #1e293b;
  color: #e2e8f0;
  border: none;
  outline: none;
  padding: 12px 16px;
  font-family: "Fira Code", "Consolas", "Courier New", monospace;
  font-size: 13px;
  line-height: 21px;
  resize: none;
  white-space: pre;
  overflow: auto;
}

.editor-textarea::placeholder {
  color: #475569;
}
</style>
