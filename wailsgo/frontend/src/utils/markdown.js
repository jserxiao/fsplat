// 简单的 Markdown 渲染函数
// 支持：标题、代码块、行内代码、表格、列表、粗体/斜体、引用

export function renderMarkdown(md) {
  if (!md) return ''
  
  // 先转义 HTML
  let html = md.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

  // 代码块 ```...```
  html = html.replace(/```(\w*)\n([\s\S]*?)```/g, (match, lang, code) => {
    return `<pre><code>${code.trim()}</code></pre>`
  })

  // 表格 (简化版：| col1 | col2 |)
  html = renderTable(html)

  // 标题
  html = html.replace(/^### (.+)$/gm, '<h3>$1</h3>')
  html = html.replace(/^## (.+)$/gm, '<h2>$1</h2>')
  html = html.replace(/^# (.+)$/gm, '<h1>$1</h1>')

  // 引用块
  html = html.replace(/^&gt; (.+)$/gm, '<blockquote>$1</blockquote>')

  // 粗体 **text**
  html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')

  // 斜体 *text* (但不匹配 ** 的情况)
  html = html.replace(/(?<!\*)\*(?!\*)(.+?)(?<!\*)\*(?!\*)/g, '<em>$1</em>')

  // 行内代码 `code`
  html = html.replace(/`([^`]+)`/g, '<code>$1</code>')

  // 列表 (无序)
  html = renderList(html)

  // 段落 (将连续非标签行包裹在 p 中)
  // 注意：需要跳过 <pre> 标签内部的多行内容
  const lines = html.split('\n')
  let inPre = false
  html = lines.map(line => {
    const trimmed = line.trim()

    // 跟踪 pre 标签状态
    if (trimmed.startsWith('<pre')) inPre = true
    if (trimmed.startsWith('</pre>')) inPre = false
    if (inPre || trimmed.startsWith('</pre>')) {
      return line  // pre 标签内部行原样返回
    }

    if (!trimmed) return ''
    // 已经是 HTML 标签的行不包裹
    if (/^<(h[1-6]|pre|ul|ol|li|blockquote|table|thead|tbody|tr|th|td|div|p)/.test(trimmed)) {
      return line
    }
    return `<p>${trimmed}</p>`
  }).join('\n')

  return html
}

function renderTable(html) {
  const lines = html.split('\n')
  let result = []
  let inTable = false
  let headerParsed = false

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].trim()
    
    // 检测表格行（包含 | 分隔）
    if (line.startsWith('|') && line.endsWith('|')) {
      // 检查是否是分隔行 |---|---|
      if (/^\|[\s-:]+\|/.test(line) && line.replace(/[^\-:| ]/g, '').length > 0) {
        headerParsed = true
        continue
      }
      
      if (!inTable) {
        inTable = true
        headerParsed = false
        result.push('<table>')
      }

      const cells = line.slice(1, -1).split('|').map(c => c.trim())
      
      if (!headerParsed) {
        result.push('<thead><tr>')
        cells.forEach(c => result.push(`<th>${c}</th>`))
        result.push('</tr></thead><tbody>')
      } else {
        result.push('<tr>')
        cells.forEach(c => result.push(`<td>${c}</td>`))
        result.push('</tr>')
      }
    } else {
      if (inTable) {
        result.push('</tbody></table>')
        inTable = false
        headerParsed = false
      }
      result.push(lines[i])
    }
  }
  
  if (inTable) {
    result.push('</tbody></table>')
  }

  return result.join('\n')
}

function renderList(html) {
  const lines = html.split('\n')
  let result = []
  let inList = false

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i].trim()
    
    // 无序列表项 - * +
    const ulMatch = line.match(/^[-*+]\s+(.+)$/)
    // 有序列表项 1. 2.
    const olMatch = line.match(/^\d+\.\s+(.+)$/)

    if (ulMatch) {
      if (!inList || inList !== 'ul') {
        if (inList) result.push(`</${inList}>`)
        inList = 'ul'
        result.push('<ul>')
      }
      result.push(`<li>${ulMatch[1]}</li>`)
    } else if (olMatch) {
      if (!inList || inList !== 'ol') {
        if (inList) result.push(`</${inList}>`)
        inList = 'ol'
        result.push('<ol>')
      }
      result.push(`<li>${olMatch[1]}</li>`)
    } else {
      if (inList) {
        result.push(`</${inList}>`)
        inList = false
      }
      result.push(lines[i])
    }
  }
  
  if (inList) {
    result.push(`</${inList}>`)
  }

  return result.join('\n')
}
