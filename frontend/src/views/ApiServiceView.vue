<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Plus, Server,
} from 'lucide-vue-next'
import {
  GetApiServices, GetApiService, CreateApiService, UpdateApiService,
  DeleteApiService, StartApiService, StopApiService, TestApiRoute,
  GetApiServiceLogs, GetServiceFiles, ReadServiceFile, SaveServiceFile,
  CreateServiceFile, DeleteServiceFile, RenameServiceFile
} from '../../wailsjs/go/main/App'

import ApiServiceList from '../components/api-service/ApiServiceList.vue'
import ServiceDetail from '../components/api-service/ServiceDetail.vue'
import ContextMenu from '../components/api-service/ContextMenu.vue'
import ModalDialog from '../components/api-service/ModalDialog.vue'
import ImportPickerDialog from '../components/api-service/ImportPickerDialog.vue'

// ===== 核心状态 =====
const services = ref([])
const selectedService = ref(null)
const loading = ref(false)

// ===== 路由相关 =====
const expandedRoutes = ref({})
const logs = ref([])
const testResult = ref(null)
const testingRoute = ref(null)
const logTimer = ref(null)

// ===== 文件管理状态 =====
const expandedServices = ref({})
const serviceFileTrees = ref({})
const currentFile = ref(null)
const currentFileContent = ref('')
const fileDirty = ref(false)
const savingFile = ref(false)
const expandedDirs = ref({})
const sourceCodeMode = ref(false)
const selectedFolder = ref('')

// ===== UI 状态 =====
const showCreateForm = ref(false)
const showCreateFileDialog = ref(false)
const createFileType = ref('file')
const createFileName = ref('')
const showImportPicker = ref(false)
const showRenameDialog = ref(false)
const renameTargetPath = ref('')
const renameTargetName = ref('')
const logPanelVisible = ref(true)
const contextMenuState = ref({ visible: false, x: 0, y: 0, dirPath: '', svcId: '' })

// ===== 新建服务表单 =====
const newService = ref({ name: '', description: '', port: 8080 })

// ===== 计算属性 =====
const currentFileTree = computed(() => {
  if (!selectedService.value) return []
  return serviceFileTrees.value[selectedService.value.id] || []
})

// ===== 生命周期 =====
onMounted(async () => {
  window.addEventListener('click', closeContextMenu)
  await loadServices()
})

onUnmounted(() => {
  if (logTimer.value) clearInterval(logTimer.value)
  window.removeEventListener('click', closeContextMenu)
})

// ===== 服务管理 =====
async function loadServices() {
  loading.value = true
  try {
    services.value = await GetApiServices() || []
    if (services.value.length > 0 && !selectedService.value) {
      await selectService(services.value[0].id)
    }
  } catch (e) {
    console.error('加载服务失败:', e)
  } finally {
    loading.value = false
  }
}

async function selectService(id) {
  selectedService.value = await GetApiService(id)
  logs.value = await GetApiServiceLogs(id) || []
  testResult.value = null
  sourceCodeMode.value = false
  expandedServices.value[id] = true
  await loadServiceFiles(id)
  await selectFile(id, 'main.go')
  startLogPolling()
}

function startLogPolling() {
  if (logTimer.value) clearInterval(logTimer.value)
  if (selectedService.value && selectedService.value.status === 'running') {
    logTimer.value = setInterval(async () => {
      if (selectedService.value) {
        logs.value = await GetApiServiceLogs(selectedService.value.id) || []
        const svc = await GetApiService(selectedService.value.id)
        selectedService.value = svc
        if (svc.status !== 'running') {
          clearInterval(logTimer.value)
          logTimer.value = null
        }
      }
    }, 2000)
  }
}

async function createService() {
  if (!newService.value.name.trim()) return
  const port = parseInt(newService.value.port)
  if (!port || port < 1 || port > 65535) {
    alert('端口号必须在 1-65535 之间')
    return
  }
  try {
    const svc = await CreateApiService(
      newService.value.name,
      newService.value.description,
      port
    )
    showCreateForm.value = false
    newService.value = { name: '', description: '', port: 8080 }
    await loadServices()
    await selectService(svc.id)
  } catch (e) {
    console.error('创建服务失败:', e)
  }
}

async function saveService() {
  if (!selectedService.value) return
  const result = await UpdateApiService(selectedService.value)
  if (result.error) {
    alert(result.error)
  }
  await loadServices()
  const svcId = selectedService.value.id
  selectedService.value = await GetApiService(svcId)
  await loadServiceFiles(svcId)
  if (currentFile.value) {
    fileDirty.value = false
    await refreshCurrentFileContent()
  }
}

async function refreshCurrentFileContent() {
  if (!currentFile.value) return
  try {
    const result = await ReadServiceFile(selectedService.value.id, currentFile.value)
    if (!result.error) {
      currentFileContent.value = result.message
    }
  } catch (e) {
    console.error('刷新文件内容失败:', e)
  }
}

async function deleteService() {
  if (!selectedService.value) return
  if (!confirm('确定删除此服务？所有代码将被清除。')) return
  await DeleteApiService(selectedService.value.id)
  selectedService.value = null
  await loadServices()
}

async function startService() {
  if (!selectedService.value) return
  const port = parseInt(selectedService.value.port)
  if (!port || port < 1 || port > 65535) {
    alert('端口号必须在 1-65535 之间，请修改后重试')
    return
  }
  await saveService()
  const result = await StartApiService(selectedService.value.id)
  if (result.error) {
    alert(result.error)
  }
  const svcId = selectedService.value.id
  selectedService.value = await GetApiService(svcId)
  logs.value = await GetApiServiceLogs(svcId) || []
  await loadServiceFiles(svcId)
  startLogPolling()
}

async function stopService() {
  if (!selectedService.value) return
  const svcId = selectedService.value.id
  await StopApiService(svcId)
  selectedService.value = await GetApiService(svcId)
  logs.value = await GetApiServiceLogs(svcId) || []
}

// ===== 路由管理 =====
function toggleRoute(id) {
  expandedRoutes.value[id] = !expandedRoutes.value[id]
}

function removeRoute(idx) {
  if (!selectedService.value) return
  selectedService.value.routes.splice(idx, 1)
}

async function testRoute(route) {
  if (!selectedService.value || selectedService.value.status !== 'running') {
    testResult.value = { error: '请先启动服务' }
    return
  }
  testingRoute.value = route.id
  try {
    const result = await TestApiRoute(selectedService.value.id, route.method, route.path)
    testResult.value = result
  } catch (e) {
    testResult.value = { error: String(e) }
  } finally {
    testingRoute.value = null
  }
}

// ===== 导入包管理 =====
function addImport() {
  if (!selectedService.value) return
  selectedService.value.imports = selectedService.value.imports || []
  selectedService.value.imports.push('')
}

function removeImport(idx) {
  selectedService.value.imports.splice(idx, 1)
}

function openImportPicker() {
  if (!selectedService.value) return
  if (!serviceFileTrees.value[selectedService.value.id]) {
    loadServiceFiles(selectedService.value.id)
  }
  showImportPicker.value = true
}

function pickPackage(pkgPath) {
  if (!selectedService.value) return
  selectedService.value.imports = selectedService.value.imports || []
  if (selectedService.value.imports.includes(pkgPath)) {
    showImportPicker.value = false
    return
  }
  selectedService.value.imports.push(pkgPath)
  showImportPicker.value = false
}

// ===== 环境变量管理 =====
function addEnvVar() {
  if (!selectedService.value) return
  selectedService.value.envVars = selectedService.value.envVars || []
  selectedService.value.envVars.push({ key: '', value: '' })
}

function removeEnvVar(idx) {
  selectedService.value.envVars.splice(idx, 1)
}

// ===== 中间件管理 =====
function addMiddleware() {
  if (!selectedService.value) return
  selectedService.value.middleware = selectedService.value.middleware || []
  selectedService.value.middleware.push('')
}

function removeMiddleware(idx) {
  selectedService.value.middleware.splice(idx, 1)
}

// ===== 测试结果复制 =====
function copyTestResult() {
  if (!testResult.value) return
  navigator.clipboard.writeText(testResult.value.message || testResult.value.error || '')
}

// ===== 文件管理 =====
async function toggleServiceFiles(svcId) {
  expandedServices.value[svcId] = !expandedServices.value[svcId]
  if (expandedServices.value[svcId]) {
    await loadServiceFiles(svcId)
  }
}

async function loadServiceFiles(svcId) {
  try {
    const tree = await GetServiceFiles(svcId) || []
    serviceFileTrees.value[svcId] = tree
  } catch (e) {
    console.error('加载文件列表失败:', e)
    serviceFileTrees.value[svcId] = []
  }
}

function toggleDir(path) {
  expandedDirs.value[path] = !expandedDirs.value[path]
  if (expandedDirs.value[path]) {
    selectedFolder.value = path
    currentFile.value = null
    fileDirty.value = false
  }
}

async function selectFile(svcId, filePath) {
  if (fileDirty.value && !confirm('当前文件有未保存的修改，是否切换？')) return
  currentFile.value = filePath
  selectedFolder.value = ''
  fileDirty.value = false
  try {
    const result = await ReadServiceFile(svcId, filePath)
    if (result.error) {
      currentFileContent.value = ''
      alert(result.error)
      return
    }
    currentFileContent.value = result.message
  } catch (e) {
    console.error('读取文件失败:', e)
    currentFileContent.value = ''
  }
}

function onFileContentChange() {
  fileDirty.value = true
}

async function saveCurrentFile() {
  if (!selectedService.value || !currentFile.value) return
  savingFile.value = true
  try {
    const wasRunning = selectedService.value.status === 'running'
    const result = await SaveServiceFile(
      selectedService.value.id,
      currentFile.value,
      currentFileContent.value
    )
    if (result.error) {
      alert(result.error)
    } else {
      fileDirty.value = false
      await loadServiceFiles(selectedService.value.id)
      const svc = await GetApiService(selectedService.value.id)
      selectedService.value = svc
      if (wasRunning) {
        startLogPolling()
      }
    }
  } catch (e) {
    console.error('保存文件失败:', e)
    alert('保存文件失败: ' + String(e))
  } finally {
    savingFile.value = false
  }
}

async function toggleSourceCodeMode() {
  if (sourceCodeMode.value) {
    sourceCodeMode.value = false
  } else {
    if (!currentFile.value) {
      await selectFile(selectedService.value.id, 'main.go')
    }
    sourceCodeMode.value = true
  }
}

function toggleLogPanel() {
  logPanelVisible.value = !logPanelVisible.value
}

// ===== 右键菜单 =====
function onDirContextMenu(e, svcId, dirPath) {
  e.preventDefault()
  e.stopPropagation()
  contextMenuState.value = {
    visible: true,
    x: e.clientX,
    y: e.clientY,
    dirPath,
    svcId,
  }
}

function closeContextMenu() {
  contextMenuState.value.visible = false
}

function createInDir(type) {
  const dirPath = contextMenuState.value.dirPath
  contextMenuState.value.visible = false
  createFileType.value = type
  createFileName.value = dirPath ? dirPath + '/' : ''
  showCreateFileDialog.value = true
}

function openCreateFileDialog(type) {
  createFileType.value = type
  createFileName.value = ''
  showCreateFileDialog.value = true
}

async function confirmCreateFile() {
  if (!createFileName.value.trim() || !selectedService.value) return
  const svcId = selectedService.value.id
  const fileName = createFileName.value.trim()
  const isDir = createFileType.value === 'folder'
  const result = await CreateServiceFile(svcId, fileName, isDir)
  if (result.error) {
    alert(result.error)
    return
  }
  showCreateFileDialog.value = false
  await loadServiceFiles(svcId)
  if (!isDir) {
    await selectFile(svcId, fileName)
  }
}

async function deleteServiceFile(filePath) {
  if (!selectedService.value) return
  if (!confirm(`确定删除 "${filePath}" ？`)) return
  const svcId = selectedService.value.id
  const result = await DeleteServiceFile(svcId, filePath)
  if (result.error) {
    alert(result.error)
    return
  }
  if (currentFile.value === filePath) {
    currentFile.value = null
    currentFileContent.value = ''
    fileDirty.value = false
  }
  await loadServiceFiles(svcId)
}

function openRenameDialog(filePath) {
  const parts = filePath.split('/')
  renameTargetPath.value = filePath
  renameTargetName.value = parts[parts.length - 1] || ''
  showRenameDialog.value = true
}

async function confirmRename() {
  if (!renameTargetName.value.trim() || !selectedService.value) return
  const newName = renameTargetName.value.trim()
  const svcId = selectedService.value.id
  const result = await RenameServiceFile(svcId, renameTargetPath.value, newName)
  if (result.error) {
    alert(result.error)
    return
  }
  showRenameDialog.value = false
  const oldPath = renameTargetPath.value
  const dir = oldPath.includes('/') ? oldPath.substring(0, oldPath.lastIndexOf('/') + 1) : ''
  const newPath = dir + newName
  if (currentFile.value === oldPath) {
    currentFile.value = newPath
  }
  await loadServiceFiles(svcId)
}
</script>

<template>
  <div class="api-service-view">
    <!-- 新建服务弹窗 -->
    <ModalDialog
      :visible="showCreateForm"
      title="创建新服务"
      @close="showCreateForm = false"
    >
      <input v-model="newService.name" placeholder="服务名称" class="form-input" />
      <input v-model="newService.description" placeholder="描述（可选）" class="form-input" style="margin-top: 8px;" />
      <div class="form-row" style="margin-top: 8px;">
        <input v-model.number="newService.port" type="number" placeholder="端口" class="form-input port-input" />
      </div>
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="showCreateForm = false">取消</button>
        <button class="btn btn-primary btn-sm" @click="createService">创建</button>
      </template>
    </ModalDialog>

    <!-- 左侧：服务列表 -->
    <ApiServiceList
      :services="services"
      :selected-service-id="selectedService?.id || ''"
      :loading="loading"
      :expanded-services="expandedServices"
      :service-file-trees="serviceFileTrees"
      :expanded-dirs="expandedDirs"
      :current-file="currentFile"
      @select-service="selectService"
      @toggle-service-files="toggleServiceFiles"
      @toggle-dir="toggleDir"
      @select-file="(svcId, path) => selectFile(svcId || selectedService.id, path)"
      @delete-file="deleteServiceFile"
      @context-menu="onDirContextMenu"
      @create-file="openCreateFileDialog"
      @show-create-form="showCreateForm = true"
    />

    <!-- 右侧：服务详情 -->
    <ServiceDetail
      v-if="selectedService"
      :service="selectedService"
      :current-file="currentFile"
      :current-file-content="currentFileContent"
      :file-dirty="fileDirty"
      :saving-file="savingFile"
      :source-code-mode="sourceCodeMode"
      :selected-folder="selectedFolder"
      :expanded-routes="expandedRoutes"
      :test-result="testResult"
      :testing-route="testingRoute"
      :logs="logs"
      :log-panel-visible="logPanelVisible"
      @start-service="startService"
      @stop-service="stopService"
      @delete-service="deleteService"
      @save-service="saveService"
      @save-file="saveCurrentFile"
      @toggle-source-mode="toggleSourceCodeMode"
      @toggle-log-panel="toggleLogPanel"
      @close-log-panel="logPanelVisible = false"
      @clear-logs="logs = []"
      @file-content-change="onFileContentChange"
      @update:currentFileContent="currentFileContent = $event"
      @add-route="() => {}"
      @remove-route="removeRoute"
      @toggle-route="toggleRoute"
      @test-route="testRoute"
      @add-import="addImport"
      @remove-import="removeImport"
      @open-import-picker="openImportPicker"
      @copy-test="copyTestResult"
      @add-env-var="addEnvVar"
      @remove-env-var="removeEnvVar"
      @add-middleware="addMiddleware"
      @remove-middleware="removeMiddleware"
    />

    <!-- 空状态 -->
    <div v-if="!selectedService" class="empty-detail">
      <Server :size="48" class="empty-icon" />
      <h3>自定义服务</h3>
      <p>可视化创建 Go HTTP 服务，支持自定义路由、导入包、编写处理函数</p>
      <button class="btn btn-primary" @click="showCreateForm = true">
        <Plus :size="16" /> 创建第一个服务
      </button>
    </div>

    <!-- 右键菜单 -->
    <ContextMenu
      :visible="contextMenuState.visible"
      :x="contextMenuState.x"
      :y="contextMenuState.y"
      :show-item-actions="!!contextMenuState.dirPath"
      @create-file="createInDir('file')"
      @create-folder="createInDir('folder')"
      @rename="openRenameDialog(contextMenuState.dirPath); closeContextMenu()"
      @delete="deleteServiceFile(contextMenuState.dirPath); closeContextMenu()"
    />

    <!-- 新建文件对话框 -->
    <ModalDialog
      :visible="showCreateFileDialog"
      :title="createFileType === 'folder' ? '新建文件夹' : '新建文件'"
      @close="showCreateFileDialog = false"
    >
      <input
        v-model="createFileName"
        class="form-input code-input"
        :placeholder="createFileType === 'folder' ? '文件夹名，如 utils' : '文件名，如 utils/helper.go'"
        @keyup.enter="confirmCreateFile"
        autofocus
      />
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="showCreateFileDialog = false">取消</button>
        <button class="btn btn-primary btn-sm" @click="confirmCreateFile">创建</button>
      </template>
    </ModalDialog>

    <!-- 重命名对话框 -->
    <ModalDialog
      :visible="showRenameDialog"
      title="重命名"
      @close="showRenameDialog = false"
    >
      <input
        v-model="renameTargetName"
        class="form-input code-input"
        placeholder="输入新名称"
        @keyup.enter="confirmRename"
        autofocus
      />
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="showRenameDialog = false">取消</button>
        <button class="btn btn-primary btn-sm" @click="confirmRename">确认</button>
      </template>
    </ModalDialog>

    <!-- 导入包选择器 -->
    <ImportPickerDialog
      :visible="showImportPicker"
      :file-tree="currentFileTree"
      :expanded-dirs="expandedDirs"
      @close="showImportPicker = false"
      @pick="pickPackage"
      @toggle-dir="toggleDir"
    />
  </div>
</template>

<style scoped>
.api-service-view {
  display: flex;
  height: 100%;
  overflow: hidden;
}

/* 空状态 */
.empty-detail {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--text-light);
}

.empty-icon {
  color: var(--border-color);
  margin-bottom: 8px;
}

.empty-detail h3 {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-secondary);
}

.empty-detail p {
  font-size: 14px;
  text-align: center;
  max-width: 400px;
}

/* 弹窗内表单 */
.form-input {
  padding: 8px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  font-size: 14px;
  outline: none;
  transition: border 0.2s;
  background: white;
  width: 100%;
}

.form-input:focus {
  border-color: var(--primary);
}

.code-input {
  font-family: "Fira Code", monospace;
  font-size: 13px;
}

.port-input {
  width: 120px;
}

.form-row {
  display: flex;
  gap: 8px;
}
</style>
