<script setup>
import { ref, onMounted, onUnmounted, watch, computed, nextTick } from 'vue'
import G6 from '@antv/g6'
import { X, ExternalLink, Search, Network, Edit3, Save, Plus, Trash2, ChevronDown, Link2, FilePlus } from 'lucide-vue-next'
import { loadKnowledgeNetwork, categories as staticCategories, saveKnowledgeNode, saveKnowledgeCategory, deleteKnowledgeNode, deleteKnowledgeCategory } from '../../data/knowledge-network'

const props = defineProps({
  visible: { type: Boolean, default: false },
})

const emit = defineEmits(['close'])

const containerRef = ref(null)
const graphRef = ref(null)
const selectedNode = ref(null)
const searchQuery = ref('')
const activeCategory = ref(null)
const zoomLevel = ref(100)
const isEditing = ref(false)
const isCreating = ref(false) // 新增节点模式
const editForm = ref(null)
const showLinkPicker = ref(false) // 关联选择器
const linkSearchQuery = ref('') // 关联搜索

// 响应式分类列表（可动态新增大类）
const categories = ref({ ...staticCategories })

// 预设颜色池（新增大类时自动分配）
const colorPool = [
  { color: '#e74c3c', bgColor: '#fdf2f2' },
  { color: '#e67e22', bgColor: '#fef5eb' },
  { color: '#2ecc71', bgColor: '#f0fdf4' },
  { color: '#3498db', bgColor: '#eff6ff' },
  { color: '#9b59b6', bgColor: '#faf5ff' },
  { color: '#1abc9c', bgColor: '#f0fdfa' },
  { color: '#f39c12', bgColor: '#fef9e7' },
  { color: '#8e44ad', bgColor: '#faf5ff' },
  { color: '#34495e', bgColor: '#f8fafc' },
  { color: '#d35400', bgColor: '#fef5eb' },
  { color: '#16a085', bgColor: '#f0fdfa' },
  { color: '#c0392b', bgColor: '#fdf2f2' },
]

// 新增大类弹窗状态
const showAddCategory = ref(false)
const newCategoryName = ref('')
const newCategoryColorIdx = ref(0)

const colorOptions = computed(() =>
  colorPool.map((c, i) => ({ idx: i, ...c, used: isColorUsed(c.color) }))
)

function isColorUsed(color) {
  return Object.values(categories.value).some(c => c.color === color)
}

function openAddCategory() {
  // 自动选下一个未使用的颜色
  const idx = colorPool.findIndex((c, i) => !isColorUsed(c.color))
  newCategoryColorIdx.value = idx >= 0 ? idx : 0
  newCategoryName.value = ''
  showAddCategory.value = true
}

function confirmAddCategory() {
  const name = newCategoryName.value.trim()
  if (!name) return

  // 生成唯一 key
  const existingKeys = Object.keys(categories.value)
  const maxNum = existingKeys.reduce((max, k) => {
    const m = k.match(/^(\d+)/)
    return m ? Math.max(max, parseInt(m[1])) : max
  }, 0)
  const paddedNum = String(maxNum + 1).padStart(2, '0')
  const key = `${paddedNum}_${name.replace(/\s+/g, '_').toLowerCase()}`

  const colorData = colorPool[newCategoryColorIdx.value] || colorPool[0]
  categories.value[key] = {
    label: name,
    color: colorData.color,
    bgColor: colorData.bgColor,
  }

  showAddCategory.value = false
  newCategoryName.value = ''

  // 保存到后端文件
  saveKnowledgeCategory(key, name, colorData.color, colorData.bgColor).then(result => {
    if (result.success) {
      console.log('分类已保存到文件:', result.message)
    } else {
      console.error('分类保存失败:', result.error)
    }
  })

  // 重建图谱以显示新大类
  nextTick(() => {
    destroyGraph()
    setTimeout(initGraph, 100)
  })
}

function cancelAddCategory() {
  showAddCategory.value = false
  newCategoryName.value = ''
}
const dataLoaded = ref(false)

// 深拷贝节点数据，使其可编辑（初始为空，异步加载后填充）
const localNodes = ref([])
const localEdges = ref([])

/**
 * 异步加载知识网络数据
 */
async function fetchData() {
  const { nodes: knNodes, edges: knEdges } = await loadKnowledgeNetwork()
  // loadKnowledgeNetwork 已将后端自定义分类合并到 staticCategories，同步到响应式 categories
  categories.value = { ...staticCategories }
  localNodes.value = knNodes
  localEdges.value = knEdges
  dataLoaded.value = true
}

// 过滤后的节点
const filteredNodes = computed(() => {
  let result = localNodes.value
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(n =>
      n.label.toLowerCase().includes(q) ||
      n.description.toLowerCase().includes(q)
    )
  }
  if (activeCategory.value) {
    result = result.filter(n => n.category === activeCategory.value)
  }
  return result
})

// 当前选中节点关联的节点
const linkedNodes = computed(() => {
  if (!selectedNode.value) return []
  const linkedIds = new Set()
  localEdges.value.forEach(e => {
    if (e.source === selectedNode.value.id) linkedIds.add(e.target)
    if (e.target === selectedNode.value.id) linkedIds.add(e.source)
  })
  return localNodes.value.filter(n => linkedIds.has(n.id))
})

// 编辑表单中当前关联的节点列表
const editLinkedNodes = computed(() => {
  if (!editForm.value) return []
  const linkedIds = new Set()
  localEdges.value.forEach(e => {
    if (e.source === editForm.value.id) linkedIds.add(e.target)
    if (e.target === editForm.value.id) linkedIds.add(e.source)
  })
  return localNodes.value.filter(n => linkedIds.has(n.id))
})

// 可添加关联的候选节点（排除自身和已关联的）
const linkableNodes = computed(() => {
  if (!editForm.value) return []
  const linkedIds = new Set()
  localEdges.value.forEach(e => {
    if (e.source === editForm.value.id) linkedIds.add(e.target)
    if (e.target === editForm.value.id) linkedIds.add(e.source)
  })
  let candidates = localNodes.value.filter(n => n.id !== editForm.value.id && !linkedIds.has(n.id))
  if (linkSearchQuery.value.trim()) {
    const q = linkSearchQuery.value.toLowerCase()
    candidates = candidates.filter(n => n.label.toLowerCase().includes(q))
  }
  return candidates
})

// 统计信息
const stats = computed(() => {
  const total = localNodes.value.length
  const byCategory = {}
  for (const key of Object.keys(categories.value)) {
    byCategory[key] = localNodes.value.filter(n => n.category === key).length
  }
  return { total, byCategory }
})

// G6 自定义节点：圆圈内显示文字（知识点小圆）
function registerCircleTextNode() {
  G6.registerNode('circle-text', {
    draw(cfg, group) {
      const hasLabel = cfg.label && cfg.label.length > 0
      // 根据标签长度动态调整大小
      const labelLen = hasLabel ? cfg.label.length : 0
      const baseSize = Math.max(46, Math.min(76, 36 + labelLen * 6))
      const size = cfg.size || baseSize
      const radius = size / 2

      // 外圆
      group.addShape('circle', {
        attrs: {
          x: 0,
          y: 0,
          r: radius,
          fill: cfg.style?.fill || '#eef2ff',
          stroke: cfg.style?.stroke || '#6366f1',
          lineWidth: cfg.style?.lineWidth || 2,
          cursor: 'pointer',
        },
        draggable: true,
        name: 'node-circle',
      })

      // 文字标签（放在圆圈内）
      if (hasLabel) {
        let displayLabel = cfg.label
        const maxChars = Math.floor(radius / 6)
        if (displayLabel.length > maxChars) {
          displayLabel = displayLabel.substring(0, maxChars) + '…'
        }

        group.addShape('text', {
          attrs: {
            x: 0,
            y: 0,
            text: displayLabel,
            textAlign: 'center',
            textBaseline: 'middle',
            fontSize: cfg.labelCfg?.style?.fontSize || 10,
            fill: cfg.labelCfg?.style?.fill || '#475569',
            fontWeight: cfg.labelCfg?.style?.fontWeight || 600,
            cursor: 'pointer',
          },
          draggable: true,
          name: 'node-text',
        })
      }

      return group
    },
    setState(name, value, item) {
      if (!item) return
      const group = item.getContainer()
      const circleShape = group.find(elem => elem.get('name') === 'node-circle')
      if (!circleShape) return

      if (name === 'selected' && value) {
        circleShape.attr({
          shadowBlur: 20,
          shadowColor: '#6366f1',
          lineWidth: 3,
        })
      } else if (name === 'selected' && !value) {
        circleShape.attr({
          shadowBlur: 0,
          lineWidth: 2,
        })
      } else if (name === 'active' && value) {
        circleShape.attr({
          shadowBlur: 15,
          shadowColor: '#22c55e',
          lineWidth: 2,
        })
      } else if (name === 'active' && !value) {
        if (!item.hasState('selected')) {
          circleShape.attr({
            shadowBlur: 0,
            lineWidth: 2,
          })
        }
      } else if (name === 'inactive' && value) {
        circleShape.attr({
          opacity: 0.2,
        })
      } else if (name === 'inactive' && !value) {
        circleShape.attr({
          opacity: 1,
        })
      }
    },
  }, 'single-node')
}

// G6 自定义 Combo：大类包裹圆
function registerCategoryCombo() {
  G6.registerCombo('category-circle', {
    // 覆盖基类的 drawLabel，阻止 G6 在顶部重复绘制标题
    drawLabel(cfg, group) {
      return null
    },
    updateLabel(cfg, item) {
      // 不执行任何操作
    },
    draw(cfg, group) {
      const padding = cfg.padding || 50
      const r = Math.max(cfg.r || 120, padding)

      // 大圆背景（半透明）
      const circle = group.addShape('circle', {
        attrs: {
          x: 0,
          y: 0,
          r,
          fill: cfg.style?.fill || '#f1f5f9',
          stroke: cfg.style?.stroke || '#cbd5e1',
          lineWidth: cfg.style?.lineWidth || 2,
          lineDash: cfg.style?.lineDash || [8, 4],
          opacity: cfg.style?.opacity ?? 0.5,
          cursor: 'pointer',
        },
        draggable: true,
        name: 'combo-circle',
      })

      // 分类标签（显示在大圆正中心）
      if (cfg.label) {
        group.addShape('text', {
          attrs: {
            x: 0,
            y: 0,
            text: cfg.label,
            textAlign: 'center',
            textBaseline: 'middle',
            fontSize: cfg.labelCfg?.style?.fontSize || 14,
            fill: cfg.labelCfg?.style?.fill || '#64748b',
            fontWeight: cfg.labelCfg?.style?.fontWeight || 700,
            cursor: 'pointer',
          },
          draggable: true,
          name: 'combo-text',
        })
      }

      return circle
    },
    setState(name, value, item) {
      if (!item) return
      const group = item.getContainer()
      const circleShape = group.find(elem => elem.get('name') === 'combo-circle')
      if (!circleShape) return

      if (name === 'active' && value) {
        circleShape.attr({
          opacity: 0.7,
          lineWidth: 3,
          lineDash: [],
        })
      } else if (name === 'active' && !value) {
        circleShape.attr({
          opacity: 0.5,
          lineWidth: 2,
          lineDash: [8, 4],
        })
      } else if (name === 'inactive' && value) {
        circleShape.attr({
          opacity: 0.1,
        })
      } else if (name === 'inactive' && !value) {
        circleShape.attr({
          opacity: 0.5,
        })
      }
    },
  }, 'circle')
}

let resizeObserver = null
let forceAnimationId = null

/**
 * 自定义力导向模拟（大圆 + 小圆双层级物理引擎）：
 *
 * 大圆层级：
 * - 大圆向画布中心做轻微引力回归 + 随机微动
 * - 大圆之间硬碰撞反弹（保证不重叠）
 *
 * 小圆层级：
 * - 小圆在大圆内以恒定速度随机方向匀速运动
 * - 碰到其他小圆 → 弹性碰撞改变方向
 * - 碰到大圆边界 → 法线反射改变方向
 * - 大圆移动时小圆跟随平移
 */
function startForceSimulation(graph, comboCenters, comboRadiusMap, catGroups) {
  if (forceAnimationId) {
    cancelAnimationFrame(forceAnimationId)
    forceAnimationId = null
  }

  // ===== 小圆数据 =====
  const nodeComboMap = {}
  const nodeRadius = 28
  Object.keys(catGroups).forEach(catKey => {
    catGroups[catKey].forEach(n => {
      nodeComboMap[n.id] = catKey
    })
  })

  const nodeVel = {}    // { id: { vx, vy } }
  const nodePos = {}    // { id: { x, y } }

  // 小圆初始速度：随机方向 + 恒定速率
  const SMALL_SPEED = 1.5 // 小圆匀速运动速率（px/帧）

  graph.getNodes().forEach(n => {
    const model = n.getModel()
    if (model && nodeComboMap[model.id]) {
      nodePos[model.id] = { x: model.x, y: model.y }
      const ang = Math.random() * Math.PI * 2
      nodeVel[model.id] = { vx: Math.cos(ang) * SMALL_SPEED, vy: Math.sin(ang) * SMALL_SPEED }
    }
  })
  const nodeIds = Object.keys(nodePos)

  // ===== 大圆数据 =====
  const comboKeys = Object.keys(comboCenters)

  // 记录大圆初始位置作为「锚点」，大圆在锚点附近微动
  const comboAnchor = {} // { catKey: { x, y } }
  const comboState = {}  // { catKey: { x, y, vx, vy, r } }
  comboKeys.forEach(catKey => {
    comboAnchor[catKey] = { x: comboCenters[catKey].x, y: comboCenters[catKey].y }
    comboState[catKey] = {
      x: comboCenters[catKey].x,
      y: comboCenters[catKey].y,
      vx: 0,
      vy: 0,
      r: comboRadiusMap[catKey],
    }
  })

  // 画布中心（大圆向中心回归）
  const cw = graph.get('width') / 2
  const ch = graph.get('height') / 2

  // ===== 大圆力参数 =====
  const bGap = 25          // 大圆间最小间距
  const bReturnForce = 0.008 // 向锚点回归的弹簧力
  const bCenterForce = 0.003 // 向画布中心的微弱引力
  const bJitter = 0.15    // 随机扰动
  const bDamping = 0.95   // 阻尼
  const bMaxSpeed = 0.8   // 最大速度（很慢）

  // ===== 小圆参数 =====
  const sMinDist = 58     // 小圆间硬碰撞距离
  const titleRadius = 38  // 大圆标题障碍半径（小圆会碰撞到标题）

  function setSmallSpeed(v, vx, vy) {
    const s = Math.sqrt(vx * vx + vy * vy)
    if (s < 0.01) {
      const a = Math.random() * Math.PI * 2
      v.vx = Math.cos(a) * SMALL_SPEED
      v.vy = Math.sin(a) * SMALL_SPEED
    } else {
      v.vx = (vx / s) * SMALL_SPEED
      v.vy = (vy / s) * SMALL_SPEED
    }
  }

  function tick() {
    // ==========================================
    // 第一阶段：大圆物理（向中心微动 + 碰撞）
    // ==========================================

    // 1a. 大圆间硬碰撞
    for (let i = 0; i < comboKeys.length; i++) {
      for (let j = i + 1; j < comboKeys.length; j++) {
        const c1 = comboState[comboKeys[i]]
        const c2 = comboState[comboKeys[j]]
        let dx = c1.x - c2.x
        let dy = c1.y - c2.y
        let dist = Math.sqrt(dx * dx + dy * dy)
        if (dist < 0.1) {
          dx = (Math.random() - 0.5)
          dy = (Math.random() - 0.5)
          dist = 0.1
        }

        const minDist = c1.r + c2.r + bGap
        if (dist < minDist) {
          const overlap = (minDist - dist) / 2
          const nx = dx / dist
          const ny = dy / dist
          c1.x += nx * overlap
          c1.y += ny * overlap
          c2.x -= nx * overlap
          c2.y -= ny * overlap
          // 弹性碰撞反弹
          const v1n = c1.vx * nx + c1.vy * ny
          const v2n = c2.vx * nx + c2.vy * ny
          c1.vx += (v2n - v1n) * nx
          c1.vy += (v2n - v1n) * ny
          c2.vx -= (v2n - v1n) * nx
          c2.vy -= (v2n - v1n) * ny
        }
      }
    }

    // 1b. 大圆：向锚点回归 + 向画布中心引力 + 随机扰动 + 阻尼 + 限速
    comboKeys.forEach(catKey => {
      const c = comboState[catKey]
      const anchor = comboAnchor[catKey]

      // 向锚点的弹簧力（让大圆在初始位置附近微动）
      c.vx += (anchor.x - c.x) * bReturnForce
      c.vy += (anchor.y - c.y) * bReturnForce

      // 向画布中心的微弱引力（让大圆整体向中心靠拢）
      c.vx += (cw - c.x) * bCenterForce
      c.vy += (ch - c.y) * bCenterForce

      // 随机扰动
      c.vx += (Math.random() - 0.5) * bJitter
      c.vy += (Math.random() - 0.5) * bJitter

      // 阻尼
      c.vx *= bDamping
      c.vy *= bDamping

      // 限速
      const spd = Math.sqrt(c.vx * c.vx + c.vy * c.vy)
      if (spd > bMaxSpeed) {
        c.vx = (c.vx / spd) * bMaxSpeed
        c.vy = (c.vy / spd) * bMaxSpeed
      }

      // 更新位置
      c.x += c.vx
      c.y += c.vy
    })

    // ==========================================
    // 第二阶段：小圆物理（匀速运动 + 碰撞改向）
    // ==========================================

    // 2a. 小圆间硬碰撞 → 弹性碰撞改变方向（同一 combo 内）
    for (let i = 0; i < nodeIds.length; i++) {
      for (let j = i + 1; j < nodeIds.length; j++) {
        const id1 = nodeIds[i]
        const id2 = nodeIds[j]
        if (nodeComboMap[id1] !== nodeComboMap[id2]) continue

        const p1 = nodePos[id1]
        const p2 = nodePos[id2]
        let dx = p1.x - p2.x
        let dy = p1.y - p2.y
        let dist = Math.sqrt(dx * dx + dy * dy)
        if (dist < 0.1) {
          dx = (Math.random() - 0.5)
          dy = (Math.random() - 0.5)
          dist = 0.1
        }

        if (dist < sMinDist) {
          const nx = dx / dist
          const ny = dy / dist
          // 分离位置
          const overlap = (sMinDist - dist) / 2
          p1.x += nx * overlap
          p1.y += ny * overlap
          p2.x -= nx * overlap
          p2.y -= ny * overlap
          // 弹性碰撞：交换沿法线的速度分量
          const v1 = nodeVel[id1]
          const v2 = nodeVel[id2]
          const v1n = v1.vx * nx + v1.vy * ny
          const v2n = v2.vx * nx + v2.vy * ny
          const dv = v2n - v1n
          v1.vx += dv * nx
          v1.vy += dv * ny
          v2.vx -= dv * nx
          v2.vy -= dv * ny
          // 碰撞后重新归一化到恒定速率
          setSmallSpeed(v1, v1.vx, v1.vy)
          setSmallSpeed(v2, v2.vx, v2.vy)
        }
      }
    }

    // 2b. 小圆：跟随大圆 + 匀速运动 + 标题碰撞 + 边界反射
    nodeIds.forEach(id => {
      const v = nodeVel[id]
      const p = nodePos[id]
      const catKey = nodeComboMap[id]
      const c = comboState[catKey]
      const innerR = Math.max(15, c.r - nodeRadius - 10)

      // 跟随大圆平移
      p.x += c.vx
      p.y += c.vy

      // 匀速运动
      p.x += v.vx
      p.y += v.vy

      // 碰撞大圆中心的标题（圆形障碍物）
      const tdx = p.x - c.x
      const tdy = p.y - c.y
      const tdist = Math.sqrt(tdx * tdx + tdy * tdy)
      if (tdist < titleRadius + nodeRadius) {
        const collisionDist = titleRadius + nodeRadius
        const nx = tdx / (tdist < 0.1 ? 0.1 : tdist)
        const ny = tdy / (tdist < 0.1 ? 0.1 : tdist)
        // 推到障碍物表面之外
        p.x = c.x + nx * collisionDist
        p.y = c.y + ny * collisionDist
        // 法线反射
        const vn = v.vx * nx + v.vy * ny
        v.vx -= 2 * vn * nx
        v.vy -= 2 * vn * ny
        setSmallSpeed(v, v.vx, v.vy)
      }

      // 约束在大圆内 + 碰到边界法线反射
      const dx = p.x - c.x
      const dy = p.y - c.y
      const distFromCenter = Math.sqrt(dx * dx + dy * dy)
      if (distFromCenter > innerR) {
        const nx = dx / distFromCenter
        const ny = dy / distFromCenter
        // 拉回边界
        p.x = c.x + nx * innerR
        p.y = c.y + ny * innerR
        // 法线反射：v' = v - 2(v·n)n
        const vn = v.vx * nx + v.vy * ny
        v.vx -= 2 * vn * nx
        v.vy -= 2 * vn * ny
        // 重新归一化到恒定速率
        setSmallSpeed(v, v.vx, v.vy)
      }
    })

    // ==========================================
    // 第三阶段：同步到 G6
    // ==========================================

    comboKeys.forEach(catKey => {
      const c = comboState[catKey]
      const comboItem = graph.findById(`combo-${catKey}`)
      if (comboItem) {
        const model = comboItem.getModel()
        model.x = c.x
        model.y = c.y
      }
      comboCenters[catKey].x = c.x
      comboCenters[catKey].y = c.y
    })

    nodeIds.forEach(id => {
      const g6Node = graph.findById(id)
      if (g6Node) {
        const model = g6Node.getModel()
        model.x = nodePos[id].x
        model.y = nodePos[id].y
      }
    })

    graph.refreshPositions()

    forceAnimationId = requestAnimationFrame(tick)
  }

  forceAnimationId = requestAnimationFrame(tick)
}

/**
 * 停止力导向动画
 */
function stopForceSimulation() {
  if (forceAnimationId) {
    cancelAnimationFrame(forceAnimationId)
    forceAnimationId = null
  }
}

function initGraph() {
  if (!containerRef.value) return

  // 确保之前的实例已销毁
  if (graphRef.value) {
    try {
      graphRef.value.destroy()
    } catch (e) {
      // ignore
    }
    graphRef.value = null
  }

  const width = containerRef.value.offsetWidth
  const height = containerRef.value.offsetHeight

  if (width < 10 || height < 10) {
    // 容器还没准备好，延迟重试
    setTimeout(initGraph, 100)
    return
  }

  // 注册自定义节点和 Combo
  registerCircleTextNode()
  registerCategoryCombo()

  // ===== 自定义布局：大圆不重叠 + 小圆在大圆内排列 =====

  // 按分类分组节点
  const catGroups = {} // { catKey: [nodeData, ...] }
  localNodes.value.forEach(n => {
    if (!catGroups[n.category]) catGroups[n.category] = []
    catGroups[n.category].push(n)
  })

  // 为所有分类创建 combo（包括没有节点的新分类）
  const activeCatKeys = Object.keys(categories.value)
  const numCats = activeCatKeys.length

  // 计算每个分类大圆的半径（根据节点数，空分类给默认半径）
  const comboRadiusMap = {} // { catKey: radius }
  activeCatKeys.forEach(catKey => {
    const count = (catGroups[catKey] || []).length
    comboRadiusMap[catKey] = Math.max(110, 55 + Math.sqrt(Math.max(count, 1)) * 32)
  })

  // 大圆圆心：最大的在画布中心，其余按大小递减螺旋向外排列
  const gap = 30 // 大圆之间的最小间距

  // 按半径从大到小排序
  const sortedKeys = [...activeCatKeys].sort((a, b) => comboRadiusMap[b] - comboRadiusMap[a])

  const comboCenters = {} // { catKey: { x, y } }
  const cx = width / 2
  const cy = height / 2

  if (sortedKeys.length === 1) {
    comboCenters[sortedKeys[0]] = { x: cx, y: cy }
  } else {
    // 第一个（最大的）放正中心
    comboCenters[sortedKeys[0]] = { x: cx, y: cy }

    // 其余围绕中心螺旋向外排列
    // 用极坐标：angle 递增，radius 逐层扩大
    let angle = -Math.PI / 2 // 从正上方开始
    let layer = 0            // 当前圈层
    let layerCount = 0       // 当前圈已放置数量
    let layerCapacity = 6    // 第一圈放 6 个

    for (let i = 1; i < sortedKeys.length; i++) {
      const catKey = sortedKeys[i]
      const myR = comboRadiusMap[catKey]

      // 计算排列半径：中心大圆半径 + 当前大圆半径 + gap
      const centerR = comboRadiusMap[sortedKeys[0]]
      let arrangeR = centerR + myR + gap

      // 如果不在第一圈，还要加上圈层间距
      if (layer > 0) {
        // 找同圈层中最大的半径作为基准
        arrangeR += layer * (comboRadiusMap[sortedKeys[1]] + gap * 0.5)
      }

      comboCenters[catKey] = {
        x: cx + Math.cos(angle) * arrangeR,
        y: cy + Math.sin(angle) * arrangeR,
      }

      angle += (Math.PI * 2) / layerCapacity
      layerCount++
      if (layerCount >= layerCapacity) {
        // 进入下一圈
        layer++
        layerCount = 0
        layerCapacity += 6 // 每圈多 6 个位置
        angle = -Math.PI / 2
      }
    }
  }

  // 为每个分类创建 combo 数据（fixed 让大圆位置不被力导向移动）
  const combos = activeCatKeys.map(catKey => {
    const cat = categories.value[catKey]
    const r = comboRadiusMap[catKey]
    const center = comboCenters[catKey]
    return {
      id: `combo-${catKey}`,
      label: cat.label,
      type: 'category-circle',
      r,
      x: center.x,
      y: center.y,
      padding: 30,
      style: {
        fill: cat.bgColor,
        stroke: cat.color,
        lineWidth: 2,
        lineDash: [8, 4],
        opacity: 0.35,
      },
      labelCfg: {
        style: {
          fill: cat.color,
          fontSize: 13,
          fontWeight: 700,
        },
      },
    }
  })

  // 小圆在大圆内部随机初始位置（后续用力导向布局产生动态）
  const nodePositions = {} // { nodeId: { x, y } }
  activeCatKeys.forEach(catKey => {
    const nodes = catGroups[catKey] || []
    const center = comboCenters[catKey]
    const bigR = comboRadiusMap[catKey]
    const smallR = 28
    const innerR = Math.max(20, bigR - smallR - 20)

    nodes.forEach((node) => {
      // 在大圆内部随机散布
      const angle = Math.random() * Math.PI * 2
      const dist = Math.sqrt(Math.random()) * innerR // sqrt 保证均匀分布
      nodePositions[node.id] = {
        x: center.x + Math.cos(angle) * dist,
        y: center.y + Math.sin(angle) * dist,
      }
    })
  })

  const graph = new G6.Graph({
    container: containerRef.value,
    width,
    height,
    modes: {
      default: [
        'drag-canvas',
        'zoom-canvas',
        'drag-node',
      ],
    },
    // 不使用 G6 内置布局，手动用 requestAnimationFrame 驱动自定义力导向
    defaultNode: {
      type: 'circle-text',
      size: 56,
      style: {
        cursor: 'pointer',
      },
    },
    defaultEdge: {
      type: 'line',
      style: {
        stroke: '#cbd5e1',
        lineWidth: 1.5,
        endArrow: {
          path: G6.Arrow.triangle(6, 6, 8),
          fill: '#cbd5e1',
        },
      },
    },
    defaultCombo: {
      type: 'category-circle',
      collideStrength: 1,
    },
    nodeStateStyles: {},
    edgeStateStyles: {
      active: {
        stroke: '#6366f1',
        lineWidth: 2.5,
        endArrow: {
          path: G6.Arrow.triangle(6, 6, 8),
          fill: '#6366f1',
        },
      },
      inactive: {
        opacity: 0.1,
      },
    },
    comboStateStyles: {
      active: {
        opacity: 0.6,
        lineWidth: 3,
      },
      inactive: {
        opacity: 0.08,
      },
    },
  })

  // 准备数据（节点初始随机在大圆内，力导向会让它们动态排列）
  const data = {
    nodes: localNodes.value.map(n => {
      const cat = categories.value[n.category] || { color: '#999', bgColor: '#f1f5f9' }
      const pos = nodePositions[n.id] || { x: width / 2, y: height / 2 }
      return {
        id: n.id,
        label: n.label,
        comboId: `combo-${n.category}`,
        x: pos.x,
        y: pos.y,
        style: {
          fill: cat.bgColor,
          stroke: cat.color,
          lineWidth: 2,
        },
        labelCfg: {
          style: {
            fill: cat.color,
            fontSize: 10,
            fontWeight: 600,
          },
        },
      }
    }),
    edges: localEdges.value.map(e => ({
      source: e.source,
      target: e.target,
    })),
    combos,
  }

  graph.data(data)
  graph.render()

  // ===== 自定义力导向动画：小圆在大圆内部动态运动，被约束在大圆边界内 =====
  startForceSimulation(graph, comboCenters, comboRadiusMap, catGroups)

  // 点击节点
  graph.on('node:click', (evt) => {
    const node = evt.item
    const model = node.getModel()
    const nodeData = localNodes.value.find(n => n.id === model.id)
    if (nodeData) {
      selectNode(nodeData)
    }
  })

  // hover 效果
  graph.on('node:mouseenter', (evt) => {
    const node = evt.item
    graph.setItemState(node, 'active', true)
  })

  graph.on('node:mouseleave', (evt) => {
    const node = evt.item
    graph.setItemState(node, 'active', false)
  })

  // 点击 combo：高亮该分类
  graph.on('combo:click', (evt) => {
    const combo = evt.item
    const model = combo.getModel()
    const catKey = model.id.replace('combo-', '')
    if (catKey && categories.value[catKey]) {
      filterByCategory(catKey)
    }
  })

  // combo hover 效果
  graph.on('combo:mouseenter', (evt) => {
    const combo = evt.item
    graph.setItemState(combo, 'active', true)
  })

  graph.on('combo:mouseleave', (evt) => {
    const combo = evt.item
    if (!activeCategory.value || combo.getModel().id !== `combo-${activeCategory.value}`) {
      graph.setItemState(combo, 'active', false)
    }
  })

  graphRef.value = graph

  // 响应窗口变化
  if (containerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (graphRef.value && containerRef.value) {
        graphRef.value.changeSize(
          containerRef.value.offsetWidth,
          containerRef.value.offsetHeight
        )
      }
    })
    resizeObserver.observe(containerRef.value)
  }
}

function destroyGraph() {
  stopForceSimulation()
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (graphRef.value) {
    try {
      graphRef.value.destroy()
    } catch (e) {
      // ignore
    }
    graphRef.value = null
  }
}

function selectNode(nodeData) {
  // 退出编辑模式
  isEditing.value = false
  selectedNode.value = nodeData
  const graph = graphRef.value
  if (!graph) return

  // 清除所有状态（包括 combo）
  graph.getNodes().forEach(n => {
    graph.setItemState(n, 'selected', false)
    graph.setItemState(n, 'inactive', false)
  })
  graph.getEdges().forEach(e => {
    graph.setItemState(e, 'active', false)
    graph.setItemState(e, 'inactive', false)
  })
  graph.getCombos().forEach(c => {
    graph.setItemState(c, 'active', false)
    graph.setItemState(c, 'inactive', false)
  })

  // 高亮选中节点
  const selectedNodeModel = graph.findById(nodeData.id)
  if (selectedNodeModel) {
    graph.setItemState(selectedNodeModel, 'selected', true)
  }

  // 找到关联的节点和边
  const linkedIds = new Set()
  linkedIds.add(nodeData.id)
  localEdges.value.forEach(e => {
    if (e.source === nodeData.id) linkedIds.add(e.target)
    if (e.target === nodeData.id) linkedIds.add(e.source)
  })

  // 暗化无关节点
  graph.getNodes().forEach(n => {
    const model = n.getModel()
    if (!linkedIds.has(model.id)) {
      graph.setItemState(n, 'inactive', true)
    }
  })

  // 高亮选中节点所属的 combo，暗化其他 combo
  graph.getCombos().forEach(c => {
    const comboModel = c.getModel()
    const comboCat = comboModel.id.replace('combo-', '')
    if (comboCat === nodeData.category) {
      graph.setItemState(c, 'active', true)
    } else {
      graph.setItemState(c, 'inactive', true)
    }
  })

  // 高亮相关边
  graph.getEdges().forEach(e => {
    const model = e.getModel()
    if (model.source === nodeData.id || model.target === nodeData.id) {
      graph.setItemState(e, 'active', true)
    } else {
      graph.setItemState(e, 'inactive', true)
    }
  })
}

function navigateToNode(nodeId) {
  const nodeData = localNodes.value.find(n => n.id === nodeId)
  if (nodeData) {
    selectNode(nodeData)
    const graph = graphRef.value
    if (graph) {
      const node = graph.findById(nodeId)
      if (node) {
        graph.focusItem(node, true, { easing: 'easeCubic', duration: 500 })
      }
    }
  }
}

function zoomIn() {
  const graph = graphRef.value
  if (graph) {
    const zoom = graph.getZoom()
    graph.zoomTo(zoom * 1.2)
    zoomLevel.value = Math.round(graph.getZoom() * 100)
  }
}

function zoomOut() {
  const graph = graphRef.value
  if (graph) {
    const zoom = graph.getZoom()
    graph.zoomTo(zoom / 1.2)
    zoomLevel.value = Math.round(graph.getZoom() * 100)
  }
}

function fitView() {
  const graph = graphRef.value
  if (graph) {
    graph.fitView(40)
    zoomLevel.value = Math.round(graph.getZoom() * 100)
  }
}

function filterByCategory(catKey) {
  activeCategory.value = activeCategory.value === catKey ? null : catKey
  const graph = graphRef.value
  if (!graph) return

  if (activeCategory.value) {
    graph.getNodes().forEach(n => {
      const model = n.getModel()
      const nodeData = localNodes.value.find(nd => nd.id === model.id)
      if (nodeData && nodeData.category !== activeCategory.value) {
        graph.setItemState(n, 'inactive', true)
      } else {
        graph.setItemState(n, 'inactive', false)
      }
    })
    // 高亮选中分类的 combo，暗化其他 combo
    graph.getCombos().forEach(c => {
      const comboModel = c.getModel()
      if (comboModel.id === `combo-${activeCategory.value}`) {
        graph.setItemState(c, 'active', true)
        graph.setItemState(c, 'inactive', false)
      } else {
        graph.setItemState(c, 'inactive', true)
        graph.setItemState(c, 'active', false)
      }
    })
  } else {
    graph.getNodes().forEach(n => {
      graph.setItemState(n, 'inactive', false)
    })
    graph.getCombos().forEach(c => {
      graph.setItemState(c, 'inactive', false)
      graph.setItemState(c, 'active', false)
    })
  }
}

function clearSearch() {
  searchQuery.value = ''
  activeCategory.value = null
  selectedNode.value = null
  isEditing.value = false
  const graph = graphRef.value
  if (graph) {
    graph.getNodes().forEach(n => {
      graph.setItemState(n, 'selected', false)
      graph.setItemState(n, 'inactive', false)
      graph.setItemState(n, 'active', false)
    })
    graph.getEdges().forEach(e => {
      graph.setItemState(e, 'active', false)
      graph.setItemState(e, 'inactive', false)
    })
    graph.getCombos().forEach(c => {
      graph.setItemState(c, 'active', false)
      graph.setItemState(c, 'inactive', false)
    })
  }
}

function getCategoryLabel(key) {
  return categories.value[key]?.label || key
}

function getCategoryColor(key) {
  return categories.value[key]?.color || '#999'
}

function getCategoryBgColor(key) {
  return categories.value[key]?.bgColor || '#f1f5f9'
}

// ===== 编辑功能 =====
function startEdit() {
  if (!selectedNode.value) return
  isCreating.value = false
  editForm.value = JSON.parse(JSON.stringify(selectedNode.value))
  if (!editForm.value.codeExamples) {
    editForm.value.codeExamples = []
  }
  isEditing.value = true
}

function cancelEdit() {
  isEditing.value = false
  isCreating.value = false
  editForm.value = null
  showLinkPicker.value = false
  linkSearchQuery.value = ''
}

// 新增节点
function startCreateNode() {
  isCreating.value = true
  isEditing.value = true
  const newId = 'node-' + Date.now()
  editForm.value = {
    id: newId,
    label: '',
    category: Object.keys(categories.value)[0],
    description: '',
    example: '',
    linksTo: [],
    codeExamples: [],
  }
  selectedNode.value = null
  showLinkPicker.value = false
  linkSearchQuery.value = ''
}

// 添加关联
function addLink(targetId) {
  if (!editForm.value) return
  const sourceId = editForm.value.id
  // 检查是否已存在
  const exists = localEdges.value.some(e =>
    (e.source === sourceId && e.target === targetId) ||
    (e.source === targetId && e.target === sourceId)
  )
  if (!exists) {
    localEdges.value.push({ source: sourceId, target: targetId })
    // 同步到图谱
    const graph = graphRef.value
    if (graph) {
      try {
        graph.addItem('edge', { source: sourceId, target: targetId })
      } catch (err) {
        // ignore
      }
    }
  }
}

// 移除关联
function removeLink(targetId) {
  if (!editForm.value) return
  const sourceId = editForm.value.id
  const idx = localEdges.value.findIndex(e =>
    (e.source === sourceId && e.target === targetId) ||
    (e.source === targetId && e.target === sourceId)
  )
  if (idx !== -1) {
    const removed = localEdges.value.splice(idx, 1)[0]
    // 同步到图谱
    const graph = graphRef.value
    if (graph) {
      graph.getEdges().forEach(e => {
        const model = e.getModel()
        if (
          (model.source === removed.source && model.target === removed.target) ||
          (model.source === removed.target && model.target === removed.source)
        ) {
          graph.removeItem(e, false)
        }
      })
    }
  }
}

function toggleLinkPicker() {
  showLinkPicker.value = !showLinkPicker.value
  linkSearchQuery.value = ''
}

function saveEdit() {
  if (!editForm.value) return

  // 校验名称
  if (!editForm.value.label.trim()) {
    return
  }

  const graph = graphRef.value

  if (isCreating.value) {
    // 新增节点
    const newNode = JSON.parse(JSON.stringify(editForm.value))
    localNodes.value.push(newNode)

    // 同步 linksTo 到 edges
    syncLinksToEdges(newNode)

    // 添加到图谱（位置放在对应分类大圆内部）
    if (graph) {
      const cat = categories.value[newNode.category] || { color: '#999', bgColor: '#f1f5f9' }
      // 找到对应 combo 的圆心，在大圆内随机放置
      const combo = graph.findById(`combo-${newNode.category}`)
      let nx = (containerRef.value?.offsetWidth || 800) / 2
      let ny = (containerRef.value?.offsetHeight || 600) / 2
      if (combo) {
        const comboModel = combo.getModel()
        const cx = comboModel.x || nx
        const cy = comboModel.y || ny
        const cr = comboModel.r || 100
        // 在大圆内部随机一个位置（距圆心不超过 innerR）
        const innerR = Math.max(20, cr - 50)
        const angle = Math.random() * Math.PI * 2
        const dist = Math.random() * innerR
        nx = cx + Math.cos(angle) * dist
        ny = cy + Math.sin(angle) * dist
      }
      graph.addItem('node', {
        id: newNode.id,
        label: newNode.label,
        comboId: `combo-${newNode.category}`,
        x: nx,
        y: ny,
        style: {
          fill: cat.bgColor,
          stroke: cat.color,
          lineWidth: 2,
        },
        labelCfg: {
          style: {
            fill: cat.color,
            fontSize: 10,
            fontWeight: 600,
          },
        },
      })
    }

    // 将新建节点在编辑期间添加的关联边也添加到图谱
    if (graph) {
      localEdges.value.forEach(e => {
        if (e.source === newNode.id || e.target === newNode.id) {
          try {
            graph.addItem('edge', { source: e.source, target: e.target })
          } catch (err) {
            // 边可能已存在
          }
        }
      })
    }

    isCreating.value = false
    isEditing.value = false
    selectedNode.value = newNode
    editForm.value = null
    showLinkPicker.value = false
    linkSearchQuery.value = ''

    // 保存到后端文件
    saveKnowledgeNode(newNode).then(result => {
      if (result.success) {
        console.log('节点已保存到文件:', result.message)
      } else {
        console.error('节点保存失败:', result.error)
      }
    })
  } else {
    // 编辑已有节点
    const idx = localNodes.value.findIndex(n => n.id === editForm.value.id)
    if (idx === -1) return

    // 更新本地数据
    localNodes.value[idx] = JSON.parse(JSON.stringify(editForm.value))

    // 同步 linksTo 到 edges（如果有）
    syncLinksToEdges(editForm.value)

    // 更新选中节点
    const updatedNode = JSON.parse(JSON.stringify(editForm.value))
    selectedNode.value = updatedNode

    // 更新图谱中的节点
    if (graph) {
      const node = graph.findById(updatedNode.id)
      if (node) {
        const cat = categories.value[updatedNode.category] || { color: '#999', bgColor: '#f1f5f9' }
        graph.updateItem(node, {
          label: updatedNode.label,
          comboId: `combo-${updatedNode.category}`,
          style: {
            fill: cat.bgColor,
            stroke: cat.color,
          },
          labelCfg: {
            style: {
              fill: cat.color,
              fontSize: 10,
            },
          },
        })
      }
    }

    isEditing.value = false
    editForm.value = null
    showLinkPicker.value = false
    linkSearchQuery.value = ''

    // 保存到后端文件
    saveKnowledgeNode(updatedNode).then(result => {
      if (result.success) {
        console.log('节点已更新到文件:', result.message)
      } else {
        console.error('节点更新失败:', result.error)
      }
    })
  }
}

/**
 * 判断分类是否为内置分类（不可删除）
 */
const BUILTIN_CAT_KEYS = new Set([
  '01_data_modeling', '02_concurrency', '03_api_design', '04_auth',
  '05_sql_migration', '06_deploy', '07_observability', '08_security',
])
function isBuiltinCategory(key) {
  return BUILTIN_CAT_KEYS.has(key)
}

/**
 * 删除当前选中的节点
 * 同时从 localNodes / localEdges 中移除，并清理其他节点的 linksTo
 */
function deleteSelectedNode() {
  if (!selectedNode.value) return
  const node = selectedNode.value
  const nodeId = node.id

  // 确认删除
  if (!confirm(`确定删除节点「${node.label}」吗？\n关联此节点的其他节点将自动解除关联。`)) return

  // 从 localNodes 中删除
  localNodes.value = localNodes.value.filter(n => n.id !== nodeId)

  // 从 localEdges 中删除相关边
  localEdges.value = localEdges.value.filter(e => e.source !== nodeId && e.target !== nodeId)

  // 清理其他节点的 linksTo
  for (const n of localNodes.value) {
    if (n.linksTo && n.linksTo.includes(nodeId)) {
      n.linksTo = n.linksTo.filter(id => id !== nodeId)
    }
  }

  // 从图谱中移除节点和边
  if (graph) {
    try {
      const gNode = graph.findById(nodeId)
      if (gNode) graph.removeItem(gNode)
    } catch (err) {
      // 节点可能不在图谱中
    }
  }

  // 清空选中状态
  selectedNode.value = null
  editForm.value = null
  isEditing.value = false
  isCreating.value = false

  // 调用后端删除（后端会同步清理文件中的 linksTo）
  deleteKnowledgeNode(nodeId).then(result => {
    if (result.success) {
      console.log('节点已删除:', result.message)
    } else {
      console.error('节点删除失败:', result.error)
    }
  })
}

/**
 * 删除分类（仅自定义分类可删除）
 * 同时删除该分类下所有节点，并清理其他节点的 linksTo
 */
function deleteCategory(key) {
  const cat = categories.value[key]
  if (!cat) return

  if (isBuiltinCategory(key)) {
    alert('内置分类不可删除')
    return
  }

  const nodeCount = localNodes.value.filter(n => n.category === key).length
  const msg = nodeCount > 0
    ? `确定删除分类「${cat.label}」吗？\n该分类下 ${nodeCount} 个节点将一并删除，\n其他节点中指向它们的关联也将自动解除。`
    : `确定删除分类「${cat.label}」吗？`
  if (!confirm(msg)) return

  // 收集要删除的节点 ID
  const idsToDelete = localNodes.value.filter(n => n.category === key).map(n => n.id)
  const idSet = new Set(idsToDelete)

  // 从 localNodes 中删除该分类的节点
  localNodes.value = localNodes.value.filter(n => n.category !== key)

  // 从 localEdges 中删除相关边
  localEdges.value = localEdges.value.filter(e =>
    !idSet.has(e.source) && !idSet.has(e.target)
  )

  // 清理其他节点的 linksTo
  for (const n of localNodes.value) {
    if (n.linksTo && n.linksTo.some(id => idSet.has(id))) {
      n.linksTo = n.linksTo.filter(id => !idSet.has(id))
    }
  }

  // 从响应式 categories 中删除
  delete categories.value[key]

  // 从图谱中移除相关节点和边
  if (graph) {
    for (const id of idsToDelete) {
      try {
        const gNode = graph.findById(id)
        if (gNode) graph.removeItem(gNode)
      } catch (err) {
        // 节点可能不在图谱中
      }
    }
    // 移除 combo
    try {
      const combo = graph.findById(`combo-${key}`)
      if (combo) graph.removeItem(combo)
    } catch (err) {
      // combo 可能不存在
    }
  }

  // 重置筛选
  if (activeCategory.value === key) {
    activeCategory.value = null
  }

  // 清空选中状态（如果选中的节点被删除了）
  if (selectedNode.value && idSet.has(selectedNode.value.id)) {
    selectedNode.value = null
    editForm.value = null
    isEditing.value = false
  }

  // 调用后端删除（后端会同步删除文件中的节点和分类，并清理 linksTo）
  deleteKnowledgeCategory(key).then(result => {
    if (result.success) {
      console.log('分类已删除:', result.message)
    } else {
      console.error('分类删除失败:', result.error)
    }
  })
}

// 同步节点的 linksTo 字段到 edges（用于数据导入的节点）
function syncLinksToEdges(node) {
  if (!node.linksTo) return
  for (const targetId of node.linksTo) {
    const exists = localEdges.value.some(e =>
      (e.source === node.id && e.target === targetId) ||
      (e.source === targetId && e.target === node.id)
    )
    if (!exists) {
      localEdges.value.push({ source: node.id, target: targetId })
    }
  }
}

function addCodeExample() {
  if (!editForm.value) return
  if (!editForm.value.codeExamples) {
    editForm.value.codeExamples = []
  }
  editForm.value.codeExamples.push({
    title: '新示例',
    language: 'javascript',
    code: '',
  })
}

function removeCodeExample(idx) {
  if (!editForm.value || !editForm.value.codeExamples) return
  editForm.value.codeExamples.splice(idx, 1)
}

onMounted(async () => {
  if (props.visible) {
    await fetchData()
    nextTick(() => {
      setTimeout(initGraph, 100)
    })
  }
})

onUnmounted(() => {
  destroyGraph()
})

watch(() => props.visible, async (val) => {
  if (val) {
    // 如果数据未加载或面板重新打开，重新拉取数据
    if (!dataLoaded.value || localNodes.value.length === 0) {
      await fetchData()
    }
    // 打开时初始化图谱
    nextTick(() => {
      setTimeout(initGraph, 150)
    })
  } else {
    // 关闭时销毁图谱，确保下次打开能重建
    destroyGraph()
    selectedNode.value = null
    isEditing.value = false
    isCreating.value = false
    showLinkPicker.value = false
    linkSearchQuery.value = ''
    searchQuery.value = ''
    activeCategory.value = null
  }
})
</script>

<template>
  <div v-if="visible" class="knowledge-network-overlay">
    <!-- 顶部工具栏 -->
    <div class="kn-toolbar">
      <div class="kn-toolbar-left">
        <Network :size="20" class="kn-logo" />
        <span class="kn-title">知识网络</span>
        <span class="kn-subtitle">后端思维 × 课程知识图谱</span>
      </div>
      <div class="kn-toolbar-right">
        <div class="kn-stats">
          <span class="stat-item">{{ stats.total }} 个知识点</span>
          <span class="stat-divider">|</span>
          <span class="stat-item">{{ localEdges.length }} 条关联</span>
        </div>
        <button class="kn-add-btn" @click="startCreateNode">
          <FilePlus :size="16" />
          <span>新增节点</span>
        </button>
        <button class="kn-close-btn" @click="emit('close')">
          <X :size="20" />
        </button>
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="kn-body">
      <!-- 左侧搜索和分类面板 -->
      <div class="kn-sidebar">
        <!-- 搜索框 -->
        <div class="search-box">
          <Search :size="14" class="search-icon" />
          <input
            v-model="searchQuery"
            class="search-input"
            placeholder="搜索知识点..."
            @input="() => {}"
          />
        </div>

        <!-- 分类筛选 -->
        <div class="category-section">
          <div class="section-title-row">
            <div class="section-title">课程分类</div>
            <button class="add-cat-btn" @click="openAddCategory" title="添加大类">
              <Plus :size="14" />
            </button>
          </div>
          <div class="category-list">
            <div
              v-for="(cat, key) in categories"
              :key="key"
              :class="['category-item', { active: activeCategory === key }]"
              :style="{
                '--cat-color': cat.color,
                '--cat-bg': cat.bgColor,
              }"
              @click="filterByCategory(key)"
            >
              <span class="cat-dot" :style="{ background: cat.color }"></span>
              <span class="cat-label">{{ cat.label }}</span>
              <span class="cat-count">{{ stats.byCategory[key] }}</span>
              <button
                v-if="!isBuiltinCategory(key)"
                class="cat-delete-btn"
                @click.stop="deleteCategory(key)"
                title="删除分类"
              >
                <Trash2 :size="12" />
              </button>
            </div>
          </div>

          <!-- 添加大类弹窗 -->
          <div v-if="showAddCategory" class="add-cat-form">
            <div class="add-cat-form-header">
              <span>新增大类</span>
              <button class="add-cat-close" @click="cancelAddCategory">
                <X :size="14" />
              </button>
            </div>
            <input
              v-model="newCategoryName"
              class="add-cat-input"
              placeholder="分类名称（如：微服务）"
              @keyup.enter="confirmAddCategory"
            />
            <div class="add-cat-colors">
              <div
                v-for="opt in colorOptions"
                :key="opt.idx"
                :class="['color-swatch', { selected: newCategoryColorIdx === opt.idx, used: opt.used }]"
                :style="{ background: opt.color }"
                @click="!opt.used && (newCategoryColorIdx = opt.idx)"
                :title="opt.used ? '已被使用' : '选择此颜色'"
              ></div>
            </div>
            <button class="add-cat-confirm" @click="confirmAddCategory">确认添加</button>
          </div>
        </div>

        <!-- 搜索结果 -->
        <div v-if="searchQuery" class="search-results">
          <div class="section-title">搜索结果 ({{ filteredNodes.length }})</div>
          <div class="result-list">
            <div
              v-for="n in filteredNodes"
              :key="n.id"
              class="result-item"
              @click="navigateToNode(n.id)"
            >
              <span class="result-dot" :style="{ background: getCategoryColor(n.category) }"></span>
              <span class="result-label">{{ n.label }}</span>
            </div>
            <div v-if="filteredNodes.length === 0" class="no-result">
              未找到匹配的知识点
            </div>
          </div>
        </div>
      </div>

      <!-- 中间图谱区域 -->
      <div class="kn-graph-container">
        <div ref="containerRef" class="kn-graph-canvas"></div>

        <!-- 缩放控制 -->
        <div class="zoom-controls">
          <button class="zoom-btn" @click="zoomIn" title="放大">+</button>
          <span class="zoom-level">{{ zoomLevel }}%</span>
          <button class="zoom-btn" @click="zoomOut" title="缩小">−</button>
          <button class="zoom-btn fit-btn" @click="fitView" title="适应画布">⤢</button>
        </div>

        <!-- 重置按钮 -->
        <div v-if="selectedNode || activeCategory || searchQuery" class="reset-btn" @click="clearSearch">
          重置视图
        </div>
      </div>

      <!-- 右侧详情/编辑面板 -->
      <div class="kn-detail-panel" v-if="selectedNode || isEditing">
        <!-- 查看模式（选中节点且非编辑模式） -->
        <template v-if="selectedNode && !isEditing">
          <div class="detail-header">
            <div class="detail-header-top">
              <span
                class="detail-cat-badge"
                :style="{
                  background: getCategoryColor(selectedNode.category) + '20',
                  color: getCategoryColor(selectedNode.category),
                  borderColor: getCategoryColor(selectedNode.category) + '40',
                }"
              >
                {{ getCategoryLabel(selectedNode.category) }}
              </span>
              <div class="detail-header-actions">
                <button class="edit-btn" @click="startEdit" title="编辑节点">
                  <Edit3 :size="14" />
                  <span>编辑</span>
                </button>
                <button class="delete-btn" @click="deleteSelectedNode" title="删除节点">
                  <Trash2 :size="14" />
                  <span>删除</span>
                </button>
              </div>
            </div>
            <h2 class="detail-title">{{ selectedNode.label }}</h2>
          </div>

          <div class="detail-body">
            <!-- 解释 -->
            <div class="detail-section">
              <div class="detail-section-title">
                <span class="section-icon">📖</span>
                解释
              </div>
              <div class="detail-text">{{ selectedNode.description }}</div>
            </div>

            <!-- 示例 -->
            <div class="detail-section">
              <div class="detail-section-title">
                <span class="section-icon">💡</span>
                示例
              </div>
              <div class="detail-example">{{ selectedNode.example }}</div>
            </div>

            <!-- 可编辑的示例代码 -->
            <div class="detail-section" v-if="selectedNode.codeExamples && selectedNode.codeExamples.length > 0">
              <div class="detail-section-title">
                <span class="section-icon">📝</span>
                示例代码 ({{ selectedNode.codeExamples.length }})
              </div>
              <div class="code-examples">
                <div v-for="(ce, idx) in selectedNode.codeExamples" :key="idx" class="code-example-block">
                  <div class="code-example-header">
                    <span class="code-example-title">{{ ce.title }}</span>
                    <span class="code-example-lang">{{ ce.language }}</span>
                  </div>
                  <pre class="code-example-code">{{ ce.code }}</pre>
                </div>
              </div>
            </div>

            <!-- 关联节点 -->
            <div class="detail-section" v-if="linkedNodes.length > 0">
              <div class="detail-section-title">
                <span class="section-icon">🔗</span>
                关联知识 ({{ linkedNodes.length }})
              </div>
              <div class="linked-nodes">
                <div
                  v-for="ln in linkedNodes"
                  :key="ln.id"
                  class="linked-node-item"
                  @click="navigateToNode(ln.id)"
                >
                  <span class="linked-dot" :style="{ background: getCategoryColor(ln.category) }"></span>
                  <span class="linked-label">{{ ln.label }}</span>
                  <ExternalLink :size="12" class="linked-icon" />
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- 编辑模式 -->
        <template v-else>
          <div class="detail-header edit-header">
            <div class="edit-header-top">
              <h2 class="detail-title">{{ isCreating ? '新增节点' : '编辑节点' }}</h2>
              <div class="edit-actions">
                <button class="save-btn" @click="saveEdit">
                  <Save :size="14" />
                  <span>保存</span>
                </button>
                <button class="cancel-btn" @click="cancelEdit">取消</button>
              </div>
            </div>
          </div>

          <div class="detail-body edit-body" v-if="editForm">
            <!-- 分类选择 -->
            <div class="edit-section">
              <label class="edit-label">分类</label>
              <select v-model="editForm.category" class="edit-select">
                <option v-for="(cat, key) in categories" :key="key" :value="key">
                  {{ cat.label }}
                </option>
              </select>
            </div>

            <!-- 名称 -->
            <div class="edit-section">
              <label class="edit-label">节点名称</label>
              <input v-model="editForm.label" class="edit-input" placeholder="输入节点名称" />
            </div>

            <!-- 解释 -->
            <div class="edit-section">
              <label class="edit-label">解释</label>
              <textarea v-model="editForm.description" class="edit-textarea" rows="4" placeholder="输入节点解释"></textarea>
            </div>

            <!-- 示例 -->
            <div class="edit-section">
              <label class="edit-label">示例</label>
              <textarea v-model="editForm.example" class="edit-textarea" rows="3" placeholder="输入示例内容"></textarea>
            </div>

            <!-- 示例代码编辑 -->
            <div class="edit-section">
              <div class="edit-code-header">
                <label class="edit-label">示例代码</label>
                <button class="add-code-btn" @click="addCodeExample">
                  <Plus :size="12" />
                  <span>添加</span>
                </button>
              </div>
              <div v-if="editForm.codeExamples && editForm.codeExamples.length > 0" class="edit-code-list">
                <div v-for="(ce, idx) in editForm.codeExamples" :key="idx" class="edit-code-item">
                  <div class="edit-code-item-header">
                    <input v-model="ce.title" class="edit-input edit-code-title" placeholder="示例标题" />
                    <select v-model="ce.language" class="edit-select edit-code-lang">
                      <option value="javascript">JavaScript</option>
                      <option value="python">Python</option>
                      <option value="sql">SQL</option>
                      <option value="java">Java</option>
                      <option value="go">Go</option>
                      <option value="bash">Bash</option>
                      <option value="lua">Lua</option>
                      <option value="text">Text</option>
                    </select>
                    <button class="remove-code-btn" @click="removeCodeExample(idx)" title="删除">
                      <Trash2 :size="12" />
                    </button>
                  </div>
                  <textarea v-model="ce.code" class="edit-textarea edit-code-area" rows="6" placeholder="输入代码..."></textarea>
                </div>
              </div>
              <div v-else class="no-code-hint">
                点击"添加"按钮创建示例代码
              </div>
            </div>

            <!-- 关联知识编辑 -->
            <div class="edit-section">
              <div class="edit-code-header">
                <label class="edit-label">关联知识</label>
                <button class="add-code-btn" @click="toggleLinkPicker">
                  <Link2 :size="12" />
                  <span>{{ showLinkPicker ? '收起' : '添加关联' }}</span>
                </button>
              </div>

              <!-- 已有关联列表 -->
              <div v-if="editLinkedNodes.length > 0" class="edit-link-list">
                <div v-for="ln in editLinkedNodes" :key="ln.id" class="edit-link-item">
                  <span class="edit-link-dot" :style="{ background: getCategoryColor(ln.category) }"></span>
                  <span class="edit-link-label">{{ ln.label }}</span>
                  <span class="edit-link-cat">{{ getCategoryLabel(ln.category) }}</span>
                  <button class="remove-link-btn" @click="removeLink(ln.id)" title="移除关联">
                    <Trash2 :size="12" />
                  </button>
                </div>
              </div>
              <div v-else class="no-code-hint">
                暂无关联节点
              </div>

              <!-- 关联选择器 -->
              <div v-if="showLinkPicker" class="link-picker">
                <div class="link-picker-search">
                  <Search :size="12" class="link-picker-search-icon" />
                  <input
                    v-model="linkSearchQuery"
                    class="link-picker-input"
                    placeholder="搜索节点名称..."
                  />
                </div>
                <div class="link-picker-list">
                  <div
                    v-for="cn in linkableNodes"
                    :key="cn.id"
                    class="link-picker-item"
                    @click="addLink(cn.id)"
                  >
                    <span class="edit-link-dot" :style="{ background: getCategoryColor(cn.category) }"></span>
                    <span class="link-picker-label">{{ cn.label }}</span>
                    <span class="link-picker-cat">{{ getCategoryLabel(cn.category) }}</span>
                    <Plus :size="12" class="link-picker-add-icon" />
                  </div>
                  <div v-if="linkableNodes.length === 0" class="link-picker-empty">
                    {{ linkSearchQuery ? '未找到匹配节点' : '所有节点都已关联' }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </div>

      <!-- 未选择节点时的提示 -->
      <div class="kn-detail-panel empty-panel" v-else>
        <div class="empty-detail-content">
          <Network :size="48" class="empty-icon" />
          <h3>点击节点查看详情</h3>
          <p>每个知识点包含解释、示例和关联链接</p>
          <div class="legend">
            <div class="legend-title">分类图例</div>
            <div class="legend-list">
              <div v-for="(cat, key) in categories" :key="key" class="legend-item">
                <span class="legend-dot" :style="{ background: cat.color }"></span>
                <span class="legend-label">{{ cat.label }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.knowledge-network-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: #f8fafc;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  animation: fadeIn 0.2s ease;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

/* 顶部工具栏 */
.kn-toolbar {
  height: 56px;
  background: white;
  border-bottom: 1px solid #e2e8f0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  flex-shrink: 0;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.kn-toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.kn-logo {
  color: #6366f1;
}

.kn-title {
  font-size: 18px;
  font-weight: 700;
  color: #1e293b;
}

.kn-subtitle {
  font-size: 13px;
  color: #94a3b8;
  margin-left: 4px;
}

.kn-toolbar-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.kn-stats {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: #64748b;
}

.stat-divider {
  color: #e2e8f0;
}

.kn-close-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.kn-close-btn:hover {
  background: #f1f5f9;
  color: #ef4444;
}

/* 新增节点按钮 */
.kn-add-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border: 1px solid #6366f1;
  border-radius: 8px;
  background: white;
  color: #6366f1;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.kn-add-btn:hover {
  background: #6366f1;
  color: white;
}

/* 主内容区 */
.kn-body {
  flex: 1;
  display: flex;
  overflow: hidden;
}

/* 左侧侧边栏 */
.kn-sidebar {
  width: 240px;
  min-width: 240px;
  background: white;
  border-right: 1px solid #e2e8f0;
  padding: 16px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 10px;
  color: #94a3b8;
  pointer-events: none;
}

.search-input {
  width: 100%;
  padding: 8px 10px 8px 32px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 13px;
  outline: none;
  transition: all 0.2s;
  background: #f8fafc;
}

.search-input:focus {
  border-color: #6366f1;
  background: white;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.section-title {
  font-size: 12px;
  font-weight: 600;
  color: #94a3b8;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 10px;
}

.section-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.section-title-row .section-title {
  margin-bottom: 0;
}

.add-cat-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: white;
  color: #64748b;
  cursor: pointer;
  transition: all 0.15s;
}

.add-cat-btn:hover {
  border-color: #6366f1;
  color: #6366f1;
  background: #eef2ff;
}

.add-cat-form {
  margin-top: 10px;
  padding: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.add-cat-form-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  font-weight: 600;
  color: #1e293b;
}

.add-cat-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: none;
  background: transparent;
  color: #94a3b8;
  cursor: pointer;
  border-radius: 4px;
}

.add-cat-close:hover {
  background: #e2e8f0;
  color: #64748b;
}

.add-cat-input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 13px;
  color: #1e293b;
  outline: none;
  box-sizing: border-box;
}

.add-cat-input:focus {
  border-color: #6366f1;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.add-cat-colors {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.color-swatch {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.15s;
}

.color-swatch.selected {
  border-color: #1e293b;
  transform: scale(1.15);
}

.color-swatch.used {
  opacity: 0.3;
  cursor: not-allowed;
}

.add-cat-confirm {
  padding: 8px;
  background: #6366f1;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s;
}

.add-cat-confirm:hover {
  background: #4f46e5;
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.category-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s;
  font-size: 13px;
}

.category-item:hover {
  background: var(--cat-bg, #f1f5f9);
}

.category-item.active {
  background: var(--cat-bg, #eef2ff);
  border-left: 3px solid var(--cat-color);
  padding-left: 7px;
}

.cat-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

.cat-label {
  flex: 1;
  color: #334155;
  font-weight: 500;
}

.cat-count {
  font-size: 11px;
  color: #94a3b8;
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 10px;
}

.cat-delete-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: none;
  background: transparent;
  color: #cbd5e1;
  border-radius: 4px;
  cursor: pointer;
  padding: 0;
  transition: all 0.15s;
}

.cat-delete-btn:hover {
  background: #fee2e2;
  color: #ef4444;
}

.search-results {
  flex: 1;
  overflow-y: auto;
}

.result-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  font-size: 13px;
}

.result-item:hover {
  background: #f1f5f9;
}

.result-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.result-label {
  color: #475569;
}

.no-result {
  text-align: center;
  color: #94a3b8;
  font-size: 13px;
  padding: 16px;
}

/* 图谱区域 */
.kn-graph-container {
  flex: 1;
  position: relative;
  overflow: hidden;
  background: #f8fafc;
}

.kn-graph-canvas {
  width: 100%;
  height: 100%;
}

/* 缩放控制 */
.zoom-controls {
  position: absolute;
  bottom: 20px;
  right: 20px;
  display: flex;
  align-items: center;
  gap: 4px;
  background: white;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  padding: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.zoom-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #475569;
  cursor: pointer;
  font-size: 16px;
  font-weight: 600;
  transition: all 0.15s;
}

.zoom-btn:hover {
  background: #f1f5f9;
  color: #6366f1;
}

.fit-btn {
  font-size: 14px;
  margin-left: 4px;
  border-left: 1px solid #e2e8f0;
  padding-left: 4px;
}

.zoom-level {
  font-size: 12px;
  color: #64748b;
  min-width: 42px;
  text-align: center;
}

/* 重置按钮 */
.reset-btn {
  position: absolute;
  top: 16px;
  right: 16px;
  padding: 6px 14px;
  background: white;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 13px;
  color: #6366f1;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.reset-btn:hover {
  background: #6366f1;
  color: white;
  border-color: #6366f1;
}

/* 右侧详情面板 */
.kn-detail-panel {
  width: 380px;
  min-width: 380px;
  background: white;
  border-left: 1px solid #e2e8f0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.empty-panel {
  display: flex;
  align-items: center;
  justify-content: center;
}

.empty-detail-content {
  text-align: center;
  padding: 32px;
  color: #94a3b8;
}

.empty-detail-content .empty-icon {
  color: #e2e8f0;
  margin-bottom: 12px;
}

.empty-detail-content h3 {
  font-size: 16px;
  font-weight: 600;
  color: #64748b;
  margin-bottom: 4px;
}

.empty-detail-content p {
  font-size: 13px;
  margin-bottom: 24px;
}

.legend {
  text-align: left;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  padding: 16px;
}

.legend-title {
  font-size: 12px;
  font-weight: 600;
  color: #64748b;
  margin-bottom: 10px;
}

.legend-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
}

.legend-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.legend-label {
  color: #475569;
}

/* 详情内容 */
.detail-header {
  padding: 20px;
  border-bottom: 1px solid #f1f5f9;
}

.detail-header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.detail-cat-badge {
  display: inline-block;
  padding: 3px 10px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 600;
  border: 1px solid;
}

.edit-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: white;
  color: #6366f1;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.edit-btn:hover {
  background: #6366f1;
  color: white;
  border-color: #6366f1;
}

.detail-header-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.delete-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border: 1px solid #fecaca;
  border-radius: 6px;
  background: white;
  color: #ef4444;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.delete-btn:hover {
  background: #ef4444;
  color: white;
  border-color: #ef4444;
}

.detail-title {
  font-size: 20px;
  font-weight: 700;
  color: #1e293b;
  line-height: 1.3;
}

.detail-body {
  padding: 20px;
  flex: 1;
}

.detail-section {
  margin-bottom: 24px;
}

.detail-section-title {
  font-size: 13px;
  font-weight: 600;
  color: #64748b;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.section-icon {
  font-size: 14px;
}

.detail-text {
  font-size: 14px;
  line-height: 1.7;
  color: #334155;
}

.detail-example {
  font-size: 13px;
  line-height: 1.6;
  color: #475569;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  padding: 12px 14px;
  font-family: "Fira Code", "Consolas", monospace;
  white-space: pre-wrap;
  word-break: break-all;
}

/* 示例代码块 */
.code-examples {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.code-example-block {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  overflow: hidden;
}

.code-example-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.code-example-title {
  font-size: 12px;
  font-weight: 600;
  color: #334155;
}

.code-example-lang {
  font-size: 11px;
  color: #6366f1;
  background: #eef2ff;
  padding: 2px 8px;
  border-radius: 10px;
  text-transform: uppercase;
}

.code-example-code {
  margin: 0;
  padding: 12px 14px;
  font-size: 12px;
  line-height: 1.5;
  color: #334155;
  font-family: "Fira Code", "Consolas", "Monaco", monospace;
  white-space: pre-wrap;
  word-break: break-all;
  background: #fafbfc;
  overflow-x: auto;
}

/* 关联节点 */
.linked-nodes {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.linked-node-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s;
  font-size: 13px;
}

.linked-node-item:hover {
  border-color: #6366f1;
  background: #eef2ff;
}

.linked-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.linked-label {
  flex: 1;
  color: #334155;
  font-weight: 500;
}

.linked-icon {
  color: #94a3b8;
}

/* ===== 编辑模式样式 ===== */
.edit-header {
  background: #f8fafc;
}

.edit-header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.edit-actions {
  display: flex;
  gap: 8px;
}

.save-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 14px;
  border: none;
  border-radius: 6px;
  background: #6366f1;
  color: white;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.save-btn:hover {
  background: #4f46e5;
}

.cancel-btn {
  padding: 6px 14px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  background: white;
  color: #64748b;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.cancel-btn:hover {
  background: #f1f5f9;
  color: #334155;
}

.edit-body {
  padding: 20px;
}

.edit-section {
  margin-bottom: 18px;
}

.edit-label {
  display: block;
  font-size: 12px;
  font-weight: 600;
  color: #64748b;
  margin-bottom: 6px;
}

.edit-input {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
  transition: all 0.2s;
  background: white;
  color: #1e293b;
}

.edit-input:focus {
  border-color: #6366f1;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.edit-select {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
  background: white;
  color: #1e293b;
  cursor: pointer;
}

.edit-select:focus {
  border-color: #6366f1;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.edit-textarea {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
  transition: all 0.2s;
  background: white;
  color: #1e293b;
  resize: vertical;
  font-family: inherit;
  line-height: 1.6;
}

.edit-textarea:focus {
  border-color: #6366f1;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.edit-code-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.edit-code-header .edit-label {
  margin-bottom: 0;
}

.add-code-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border: 1px dashed #6366f1;
  border-radius: 6px;
  background: white;
  color: #6366f1;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.add-code-btn:hover {
  background: #eef2ff;
}

.edit-code-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.edit-code-item {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  padding: 10px;
  background: #f8fafc;
}

.edit-code-item-header {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

.edit-code-title {
  flex: 1;
}

.edit-code-lang {
  width: auto;
  min-width: 100px;
}

.remove-code-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #ef4444;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
}

.remove-code-btn:hover {
  background: #fef2f2;
}

.edit-code-area {
  font-family: "Fira Code", "Consolas", "Monaco", monospace;
  font-size: 12px;
}

.no-code-hint {
  text-align: center;
  padding: 16px;
  font-size: 13px;
  color: #94a3b8;
  border: 1px dashed #e2e8f0;
  border-radius: 8px;
}

/* ===== 关联知识编辑样式 ===== */
.edit-link-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 8px;
}

.edit-link-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 13px;
  background: #f8fafc;
}

.edit-link-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.edit-link-label {
  flex: 1;
  color: #334155;
  font-weight: 500;
}

.edit-link-cat {
  font-size: 11px;
  color: #64748b;
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 8px;
}

.remove-link-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #ef4444;
  cursor: pointer;
  transition: all 0.15s;
  flex-shrink: 0;
}

.remove-link-btn:hover {
  background: #fef2f2;
}

/* 关联选择器 */
.link-picker {
  margin-top: 10px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  overflow: hidden;
}

.link-picker-search {
  position: relative;
  display: flex;
  align-items: center;
  padding: 8px;
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.link-picker-search-icon {
  position: absolute;
  left: 16px;
  color: #94a3b8;
  pointer-events: none;
}

.link-picker-input {
  width: 100%;
  padding: 6px 10px 6px 28px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-size: 12px;
  outline: none;
  background: white;
  color: #1e293b;
}

.link-picker-input:focus {
  border-color: #6366f1;
  box-shadow: 0 0 0 2px rgba(99, 102, 241, 0.1);
}

.link-picker-list {
  max-height: 200px;
  overflow-y: auto;
  padding: 4px;
}

.link-picker-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  font-size: 12px;
}

.link-picker-item:hover {
  background: #eef2ff;
}

.link-picker-label {
  flex: 1;
  color: #334155;
  font-weight: 500;
}

.link-picker-cat {
  font-size: 10px;
  color: #64748b;
}

.link-picker-add-icon {
  color: #6366f1;
  flex-shrink: 0;
}

.link-picker-empty {
  text-align: center;
  padding: 16px;
  font-size: 12px;
  color: #94a3b8;
}

/* 滚动条样式 */
::-webkit-scrollbar {
  width: 6px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: #cbd5e1;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: #94a3b8;
}
</style>
