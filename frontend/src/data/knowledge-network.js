/**
 * 知识网络数据层
 *
 * 改造后：不再维护独立的节点数组，而是从课程 JSON（通过 Wails GetLessons API）获取数据，
 * 自动映射为知识网络节点。课程 JSON 中每个 lesson 包含以下知识网络扩展字段：
 *   - label: 图谱显示名称
 *   - linksTo: 关联节点 id 数组
 *   - codeExamples: [{ title, language, code }] 示例代码列表
 *
 * 课程 JSON 和知识网络共享同一套数据源，实现单一数据维护。
 */

// 节点分类及颜色 —— 与课程分类一致
export const categories = {
  '01_data_modeling':   { label: '01 数据建模',     color: '#e74c3c', bgColor: '#fdf2f2' },
  '02_concurrency':     { label: '02 并发与幂等',    color: '#e67e22', bgColor: '#fef5eb' },
  '03_api_design':      { label: '03 API设计',      color: '#2ecc71', bgColor: '#f0fdf4' },
  '04_auth':            { label: '04 认证与授权',    color: '#3498db', bgColor: '#eff6ff' },
  '05_sql_migration':   { label: '05 SQL与迁移',    color: '#9b59b6', bgColor: '#faf5ff' },
  '06_deploy':          { label: '06 部署与环境',    color: '#1abc9c', bgColor: '#f0fdfa' },
  '07_observability':   { label: '07 可观测',       color: '#f39c12', bgColor: '#fef9e7' },
  '08_security':        { label: '08 安全',         color: '#8e44ad', bgColor: '#faf5ff' },
}

// 中文分类名 → key 的映射
const categoryMap = {
  '01 数据建模':    '01_data_modeling',
  '02 并发与幂等':  '02_concurrency',
  '03 API设计':    '03_api_design',
  '04 认证与授权':  '04_auth',
  '05 SQL与迁移':  '05_sql_migration',
  '06 部署与环境':  '06_deploy',
  '07 可观测':     '07_observability',
  '08 安全':       '08_security',
}

/**
 * 将课程数据（Lesson[]）映射为知识网络节点
 */
function lessonsToNodes(lessons) {
  return lessons.map(l => {
    const catKey = categoryMap[l.category] || '01_data_modeling'
    return {
      id: l.id,
      label: l.label || l.title,
      category: catKey,
      description: l.description || '',
      example: l.example || '',
      linksTo: l.linksTo || [],
      codeExamples: l.codeExamples || [],
      // 保留课程原始字段，便于知识网络节点点击后跳转课程
      _lessonTitle: l.title,
      _lessonCategory: l.category,
      _lessonDifficulty: l.difficulty,
      _lessonOrder: l.order,
      _lessonContent: l.content,
    }
  })
}

/**
 * 从节点列表自动生成边
 */
function generateEdges(nodes) {
  const edgeSet = new Set()
  const result = []
  for (const node of nodes) {
    for (const targetId of (node.linksTo || [])) {
      const key = `${node.id}->${targetId}`
      if (!edgeSet.has(key)) {
        edgeSet.add(key)
        result.push({ source: node.id, target: targetId })
      }
    }
  }
  return result
}

/**
 * 异步加载知识网络数据
 * 通过 Wails 的 GetLessons API 获取所有课程数据，映射为知识网络格式
 * @returns {Promise<{ nodes: Array, edges: Array }>}
 */
export async function loadKnowledgeNetwork() {
  try {
    // 动态导入 Wails 生成的 Go 绑定
    const { GetLessons } = await import('../../wailsjs/go/main/App.js')
    const lessons = await GetLessons()
    if (!lessons || lessons.length === 0) {
      return { nodes: [], edges: [] }
    }
    const nodes = lessonsToNodes(lessons)
    const edges = generateEdges(nodes)
    return { nodes, edges }
  } catch (err) {
    console.error('加载知识网络数据失败:', err)
    return { nodes: [], edges: [] }
  }
}
