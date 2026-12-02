/**
 * Go 语言简易语法高亮
 * 通过正则匹配生成 HTML，支持：关键字、字符串、注释、数字、类型、函数名、包引用
 */

// Go 关键字
const KEYWORDS = [
  'break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else',
  'fallthrough', 'for', 'func', 'go', 'goto', 'if', 'import', 'interface',
  'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type',
  'var',
]

// Go 内置类型
const BUILTIN_TYPES = [
  'int', 'int8', 'int16', 'int32', 'int64',
  'uint', 'uint8', 'uint16', 'uint32', 'uint64',
  'float32', 'float64', 'complex64', 'complex128',
  'string', 'bool', 'byte', 'rune',
  'error', 'uintptr',
]

// Go 内置函数
const BUILTIN_FUNCS = [
  'len', 'cap', 'make', 'new', 'append', 'copy', 'delete', 'close',
  'panic', 'recover', 'print', 'println',
]

// 常量值
const CONSTANTS = ['nil', 'true', 'false', 'iota']

function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

/**
 * 对一行代码进行语法高亮
 * @param {string} line - 单行代码
 * @returns {string} HTML 字符串
 */
function highlightLine(line) {
  // 空行直接返回
  if (!line) return ''

  let result = ''
  let i = 0

  while (i < line.length) {
    // 行注释 //
    if (line[i] === '/' && line[i + 1] === '/') {
      result += `<span class="go-comment">${escapeHtml(line.substring(i))}</span>`
      break
    }

    // 字符串 "..." 或 `...`
    if (line[i] === '"' || line[i] === '`' || line[i] === "'") {
      const quote = line[i]
      let j = i + 1
      while (j < line.length && line[j] !== quote) {
        if (line[j] === '\\') j++ // 跳过转义
        j++
      }
      if (j < line.length) j++ // 包含闭合引号
      result += `<span class="go-string">${escapeHtml(line.substring(i, j))}</span>`
      i = j
      continue
    }

    // 数字
    if (/[0-9]/.test(line[i])) {
      let j = i
      while (j < line.length && /[0-9._xXa-fA-F]/.test(line[j])) j++
      result += `<span class="go-number">${escapeHtml(line.substring(i, j))}</span>`
      i = j
      continue
    }

    // 标识符
    if (/[a-zA-Z_]/.test(line[i])) {
      let j = i
      while (j < line.length && /[a-zA-Z0-9_]/.test(line[j])) j++
      const word = line.substring(i, j)

      // 检查后面是否跟着 ( → 函数调用
      let k = j
      while (k < line.length && line[k] === ' ') k++
      const isFuncCall = line[k] === '('

      // 检查后面是否跟着 . → 包名
      const isPackage = line[j] === '.'

      if (KEYWORDS.includes(word)) {
        result += `<span class="go-keyword">${word}</span>`
      } else if (BUILTIN_TYPES.includes(word)) {
        result += `<span class="go-type">${word}</span>`
      } else if (CONSTANTS.includes(word)) {
        result += `<span class="go-constant">${word}</span>`
      } else if (isFuncCall && BUILTIN_FUNCS.includes(word)) {
        result += `<span class="go-builtin">${word}</span>`
      } else if (isFuncCall) {
        result += `<span class="go-func">${word}</span>`
      } else if (isPackage) {
        result += `<span class="go-package">${word}</span>`
      } else {
        result += escapeHtml(word)
      }
      i = j
      continue
    }

    // 其他字符
    result += escapeHtml(line[i])
    i++
  }

  return result
}

/**
 * 对完整代码进行语法高亮
 * @param {string} code - 完整代码
 * @returns {string} HTML 字符串（含换行）
 */
export function highlightGoCode(code) {
  if (!code) return ''
  const lines = code.split('\n')
  return lines.map(highlightLine).join('\n')
}

/**
 * 高亮 CSS 样式类名，供组件在 <style> 中引用
 * 颜色主题：暗色背景（#1e293b）
 */
export const goHighlightCSS = `
.go-keyword { color: #c792ea; font-weight: 500; }
.go-string { color: #c3e88d; }
.go-comment { color: #546e7a; font-style: italic; }
.go-number { color: #f78c6c; }
.go-type { color: #ffcb6b; }
.go-constant { color: #f78c6c; font-weight: 500; }
.go-builtin { color: #82aaff; font-weight: 500; }
.go-func { color: #82aaff; }
.go-package { color: #ffcb6b; }
`
