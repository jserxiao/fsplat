/**
 * 知识网络数据层
 *
 * 从课程 JSON（通过 Wails GetLessons API）获取数据，自动映射为知识网络节点。
 * 课程 JSON 中每个 lesson 包含以下知识网络扩展字段：
 *   - label: 图谱显示名称
 *   - linksTo: 关联节点 id 数组
 *   - codeExamples: [{ title, language, code }] 示例代码列表
 *
 * 分类数据（categories / categoryMap）为前端硬编码常量，与 data/categories.json 保持一致。
 * 用户自定义分类运行时通过 saveKnowledgeCategory 持久化到后端，前端通过响应式对象动态追加。
 *
 * 课程 JSON 和知识网络共享同一套数据源，实现单一数据维护。
 */

// 静态导入 Wails 生成的 Go 绑定（不使用动态 import()）
import { GetLessons, GetCategories, SaveLesson, DeleteLesson, SaveCategory, DeleteCategory } from '../../wailsjs/go/main/App'

// 节点分类及颜色 —— 与 data/categories.json 保持一致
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
 * 同时调用 GetCategories 将后端自定义分类合并到 categories / categoryMap
 * @returns {Promise<{ nodes: Array, edges: Array }>}
 */
export async function loadKnowledgeNetwork() {
  try {
    // 合并后端自定义分类到前端 categories / categoryMap
    const allCats = await GetCategories()
    if (allCats && allCats.length > 0) {
      for (const c of allCats) {
        if (!categories[c.key]) {
          categories[c.key] = { label: c.label, color: c.color, bgColor: c.bgColor }
        }
        if (!categoryMap[c.label]) {
          categoryMap[c.label] = c.key
        }
      }
    }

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

/**
 * 保存单个知识节点到后端（持久化到 JSON 文件）
 * @param {Object} node - 知识网络节点数据
 * @returns {Promise<{ success: boolean, message: string, error: string }>}
 */
export async function saveKnowledgeNode(node) {
  try {
    // 将知识网络节点转换回 Lesson 格式
    const lesson = {
      id: node.id,
      title: node._lessonTitle || node.label,
      category: categories[node.category]?.label || node._lessonCategory || node.category,
      difficulty: node._lessonDifficulty || '入门',
      order: node._lessonOrder || 99,
      description: node.description || '',
      content: node._lessonContent || '',
      example: node.example || '',
      label: node.label,
      linksTo: node.linksTo || [],
      codeExamples: node.codeExamples || [],
    }
    const result = await SaveLesson(lesson)
    return result
  } catch (err) {
    console.error('保存节点失败:', err)
    return { success: false, message: '保存失败', error: String(err) }
  }
}

/**
 * 保存自定义分类到后端（持久化到 categories.json）
 * @param {string} key - 分类 key
 * @param {string} label - 分类显示名
 * @param {string} color - 主色
 * @param {string} bgColor - 背景色
 * @returns {Promise<{ success: boolean, message: string, error: string }>}
 */
export async function saveKnowledgeCategory(key, label, color, bgColor) {
  try {
    const result = await SaveCategory({
      key,
      label,
      color,
      bgColor,
    })
    return result
  } catch (err) {
    console.error('保存分类失败:', err)
    return { success: false, message: '保存失败', error: String(err) }
  }
}

/**
 * 删除知识节点到后端（同时后端会清理其他节点中指向它的 linksTo）
 * @param {string} id - 节点 ID
 * @returns {Promise<{ success: boolean, message: string, error: string }>}
 */
export async function deleteKnowledgeNode(id) {
  try {
    const result = await DeleteLesson(id)
    return result
  } catch (err) {
    console.error('删除节点失败:', err)
    return { success: false, message: '删除失败', error: String(err) }
  }
}

/**
 * 删除自定义分类到后端（同时删除该分类下所有节点，并清理 linksTo）
 * @param {string} key - 分类 key
 * @returns {Promise<{ success: boolean, message: string, error: string }>}
 */
export async function deleteKnowledgeCategory(key) {
  try {
    const result = await DeleteCategory(key)
    return result
  } catch (err) {
    console.error('删除分类失败:', err)
    return { success: false, message: '删除失败', error: String(err) }
  }
}
