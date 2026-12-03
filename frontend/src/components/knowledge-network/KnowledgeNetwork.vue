<script setup>
import { ref, onMounted, onUnmounted, watch, computed, nextTick } from 'vue'
import G6 from '@antv/g6'
import { X, ExternalLink, Search, Network, Edit3, Save, Plus, Trash2, ChevronDown, Link2, FilePlus } from 'lucide-vue-next'
import { loadKnowledgeNetwork, categories } from '../../data/knowledge-network'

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

// 数据加载状态
const dataLoaded = ref(false)

// 深拷贝节点数据，使其可编辑（初始为空，异步加载后填充）
const localNodes = ref([])
const localEdges = ref([])

/**
 * 异步加载知识网络数据
 */
async function fetchData() {
  const { nodes: knNodes, edges: knEdges } = await loadKnowledgeNetwork()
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
  for (const key of Object.keys(categories)) {
    byCategory[key] = localNodes.value.filter(n => n.category === key).length
  }
  return { total, byCategory }
})

// G6 自定义节点：圆圈内显示文字
function registerCircleTextNode() {
  G6.registerNode('circle-text', {
    draw(cfg, group) {
      const hasLabel = cfg.label && cfg.label.length > 0
      // 根据标签长度动态调整大小
      const labelLen = hasLabel ? cfg.label.length : 0
      const baseSize = Math.max(50, Math.min(90, 40 + labelLen * 7))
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
        // 如果文字过长，截断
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
            fontSize: cfg.labelCfg?.style?.fontSize || 11,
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

let resizeObserver = null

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

  // 注册自定义节点
  registerCircleTextNode()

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
    layout: {
      type: 'force',
      preventOverlap: true,
      nodeStrength: -200,
      edgeStrength: 0.08,
      collideStrength: 0.8,
      nodeSize: 70,
      linkDistance: 180,
      alpha: 0.3,
      alphaDecay: 0.028,
      alphaMin: 0.01,
    },
    defaultNode: {
      type: 'circle-text',
      size: 64,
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
  })

  // 准备数据
  const data = {
    nodes: localNodes.value.map(n => {
      const cat = categories[n.category] || { color: '#999', bgColor: '#f1f5f9' }
      return {
        id: n.id,
        label: n.label,
        x: Math.random() * width,
        y: Math.random() * height,
        style: {
          fill: cat.bgColor,
          stroke: cat.color,
          lineWidth: 2,
        },
        labelCfg: {
          style: {
            fill: cat.color,
            fontSize: 11,
            fontWeight: 600,
          },
        },
      }
    }),
    edges: localEdges.value.map(e => ({
      source: e.source,
      target: e.target,
    })),
  }

  graph.data(data)
  graph.render()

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

  // 清除所有状态
  graph.getNodes().forEach(n => {
    graph.setItemState(n, 'selected', false)
    graph.setItemState(n, 'inactive', false)
  })
  graph.getEdges().forEach(e => {
    graph.setItemState(e, 'active', false)
    graph.setItemState(e, 'inactive', false)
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
  } else {
    graph.getNodes().forEach(n => {
      graph.setItemState(n, 'inactive', false)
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
  }
}

function getCategoryLabel(key) {
  return categories[key]?.label || key
}

function getCategoryColor(key) {
  return categories[key]?.color || '#999'
}

function getCategoryBgColor(key) {
  return categories[key]?.bgColor || '#f1f5f9'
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
    category: Object.keys(categories)[0],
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

    // 添加到图谱
    if (graph) {
      const cat = categories[newNode.category] || { color: '#999', bgColor: '#f1f5f9' }
      const width = containerRef.value?.offsetWidth || 800
      const height = containerRef.value?.offsetHeight || 600
      graph.addItem('node', {
        id: newNode.id,
        label: newNode.label,
        x: width / 2 + (Math.random() - 0.5) * 100,
        y: height / 2 + (Math.random() - 0.5) * 100,
        style: {
          fill: cat.bgColor,
          stroke: cat.color,
          lineWidth: 2,
        },
        labelCfg: {
          style: {
            fill: cat.color,
            fontSize: 11,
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
        const cat = categories[updatedNode.category] || { color: '#999', bgColor: '#f1f5f9' }
        graph.updateItem(node, {
          label: updatedNode.label,
          style: {
            fill: cat.bgColor,
            stroke: cat.color,
          },
          labelCfg: {
            style: {
              fill: cat.color,
            },
          },
        })
      }
    }

    isEditing.value = false
    editForm.value = null
    showLinkPicker.value = false
    linkSearchQuery.value = ''
  }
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
          <div class="section-title">课程分类</div>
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
            </div>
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
              <button class="edit-btn" @click="startEdit" title="编辑节点">
                <Edit3 :size="14" />
                <span>编辑</span>
              </button>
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
