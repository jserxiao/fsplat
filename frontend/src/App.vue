<script setup>
import { ref } from 'vue'
import { BookOpen, Target, Zap, Database, GraduationCap, Upload, Server, Share2 } from 'lucide-vue-next'
import LessonView from './views/LessonView.vue'
import ExerciseView from './views/ExerciseView.vue'
import PlaygroundView from './views/PlaygroundView.vue'
import ApiServiceView from './views/ApiServiceView.vue'
import ImportDialog from './components/ImportDialog.vue'
import KnowledgeNetwork from './components/knowledge-network/KnowledgeNetwork.vue'

const activeView = ref('lessons') // 'lessons' | 'exercises' | 'playground' | 'api-service'
const showImport = ref(false)
const showKnowledgeNetwork = ref(false)
const refreshKey = ref(0)

const navItems = [
  { key: 'lessons', label: '课程学习', icon: BookOpen },
  { key: 'exercises', label: '练习挑战', icon: Target },
  { key: 'playground', label: '自由查询', icon: Zap },
  { key: 'api-service', label: '自定义服务', icon: Server },
]

function openImport() {
  showImport.value = true
}

function onImported() {
  // 导入成功后刷新当前视图
  refreshKey.value++
}
</script>

<template>
  <div class="app-layout">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="sidebar-header">
        <GraduationCap :size="26" class="logo-icon" />
        <span class="app-name">全栈知识聚合</span>
      </div>
      <nav class="sidebar-nav">
        <a
          v-for="item in navItems"
          :key="item.key"
          :class="['nav-item', { active: activeView === item.key }]"
          @click="activeView = item.key"
        >
          <component :is="item.icon" :size="18" class="nav-icon" />
          <span class="nav-label">{{ item.label }}</span>
        </a>
      </nav>

      <!-- 导入课程入口 + 知识网络 -->
      <div class="sidebar-mid">
        <a class="nav-item import-btn" @click="openImport">
          <Upload :size="18" class="nav-icon" />
          <span class="nav-label">导入课程</span>
        </a>
        <a class="nav-item knowledge-btn" @click="showKnowledgeNetwork = true">
          <Share2 :size="18" class="nav-icon" />
          <span class="nav-label">知识网络</span>
        </a>
      </div>

      <div class="sidebar-footer">
        <div class="db-info">
          <Database :size="14" class="db-icon" />
          <span>SQLite 内存数据库</span>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-content">
      <LessonView v-if="activeView === 'lessons'" :key="refreshKey" />
      <ExerciseView v-else-if="activeView === 'exercises'" :key="refreshKey" />
      <PlaygroundView v-else-if="activeView === 'playground'" :key="refreshKey" />
      <ApiServiceView v-else-if="activeView === 'api-service'" />
    </main>

    <!-- 导入对话框 -->
    <ImportDialog v-if="showImport" @imported="onImported" @close="showImport = false" />

    <!-- 知识网络 -->
    <KnowledgeNetwork :visible="showKnowledgeNetwork" @close="showKnowledgeNetwork = false" />
  </div>
</template>

<style scoped>
.app-layout {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 220px;
  min-width: 220px;
  background: var(--bg-sidebar);
  display: flex;
  flex-direction: column;
  color: var(--text-sidebar);
}

.sidebar-header {
  padding: 20px 16px;
  display: flex;
  align-items: center;
  gap: 10px;
  border-bottom: 1px solid var(--border-sidebar);
}

.logo-icon {
  color: var(--primary-light);
  flex-shrink: 0;
}

.app-name {
  font-size: 15px;
  font-weight: 600;
  color: white;
}

.sidebar-nav {
  flex: 1;
  padding: 12px 8px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.2s, color 0.2s;
  color: var(--text-sidebar);
  user-select: none;
}

.nav-item:hover {
  background: var(--bg-sidebar-hover);
}

.nav-item.active {
  background: var(--primary);
  color: var(--text-sidebar-active);
}

.nav-item.active .nav-icon {
  color: white;
}

.nav-icon {
  flex-shrink: 0;
  color: var(--text-light);
  transition: color 0.2s;
}

.nav-item:hover .nav-icon {
  color: var(--text-sidebar);
}

.nav-label {
  font-size: 14px;
  font-weight: 500;
}

.sidebar-mid {
  padding: 4px 8px;
  border-top: 1px solid var(--border-sidebar);
}

.import-btn {
  margin-top: 4px;
}

.import-btn .nav-icon {
  color: var(--success-light);
}

.knowledge-btn .nav-icon {
  color: #a78bfa;
}

.knowledge-btn:hover .nav-icon {
  color: #c4b5fd;
}

.sidebar-footer {
  padding: 12px 16px;
  border-top: 1px solid var(--border-sidebar);
}

.db-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-light);
}

.db-icon {
  flex-shrink: 0;
}

.main-content {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
</style>
