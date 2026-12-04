# AGENTS.md

> 本文件供 AI Agent 阅读，描述项目架构、数据流和开发约定。

## 项目概述

**fsplat** 是一个基于 Wails v2 + Vue 3 的 SQL 学习与知识管理桌面应用。包含 SQL 练习场、课程学习、知识网络图谱、API 服务管理等功能模块。

## 技术栈

- **后端**: Go 1.21+，Wails v2，内置 SQLite（modernc.org/sqlite，纯 Go 驱动，无需 CGO）
- **前端**: Vue 3（Options API），Vite，AntV G6 4.x（知识网络图谱）
- **数据**: 所有课程/练习/分类数据均以 JSON 文件形式存储，Go 通过 `embed` 嵌入内置 JSON

## 项目结构

```
fsplat/
├── main.go                 # Wails 应用入口
├── app.go                  # App 结构体，SQLite 执行引擎
├── lessons.go              # 课程 CRUD API + 数据结构定义
├── exercises.go            # 练习验证逻辑 + 数据结构定义
├── data_loader.go          # 数据加载/持久化引擎（嵌入 JSON + 用户目录）
├── seed.go                 # SQLite 内存数据库种子数据
├── api_service.go          # API 服务管理
├── api_service_codegen.go  # API 服务代码生成
├── data/                   # 内置数据（编译时嵌入到二进制）
│   ├── categories.json     # 内置分类定义
│   ├── lessons/*.json      # 内置课程
│   └── exercises/*.json    # 内置练习
├── frontend/
│   └── src/
│       ├── App.vue         # 主应用（标签页导航）
│       ├── views/          # 页面视图
│       │   ├── PlaygroundView.vue
│       │   ├── LessonView.vue
│       │   ├── ExerciseView.vue
│       │   └── ApiServiceView.vue
│       ├── components/
│       │   ├── knowledge-network/
│       │   │   └── KnowledgeNetwork.vue  # 知识网络图谱（G6）
│       │   ├── api-service/
│       │   └── SqlEditor.vue / ResultTable.vue
│       └── data/
│           └── knowledge-network.js     # 知网络数据层
├── wails.json
└── go.mod
```

## 数据架构

### 核心原则：Go 文件不放常量数据

所有课程、练习、分类数据都以 JSON 文件存放在 `data/` 目录下，通过 Go `//go:embed all:data` 编译时嵌入。**禁止在 Go 代码中硬编码课程、练习或分类数据。**

### 数据来源

| 数据类型 | 内置路径（编译嵌入） | 用户路径（运行时持久化） |
|---------|-------------------|----------------------|
| 分类     | `data/categories.json` | `{exe目录}/data_imported/categories.json` |
| 课程     | `data/lessons/*.json`  | `{exe目录}/data_imported/lessons/*.json` |
| 练习     | `data/exercises/*.json`| `{exe目录}/data_imported/exercises/*.json` |

### 数据加载流程

1. App 启动 → `initDataStore()` 
2. 加载用户自定义分类 → `loadCustomCategories()`
3. 加载内置课程/练习 → `loadEmbeddedLessons()` / `loadEmbeddedExercises()`（从 embed.FS）
4. 加载用户课程/练习 → `loadUserLessons()` / `loadUserExercises()`（从 `data_imported/`）
5. 按分类名 → Order 排序

### 数据结构

**CategoryInfo** (`data/categories.json`):
```json
{ "key": "01_data_modeling", "label": "01 数据建模", "color": "#e74c3c", "bgColor": "#fdf2f2" }
```

**Lesson** (`data/lessons/*.json`):
```json
{
  "id": "join",
  "title": "JOIN 表连接",
  "category": "05 SQL与迁移",
  "difficulty": "进阶",
  "order": 1,
  "description": "...",
  "content": "## Markdown 内容",
  "example": "SELECT ...",
  "label": "JOIN",
  "linksTo": ["subquery"],
  "codeExamples": [{ "title": "...", "language": "sql", "code": "..." }]
}
```

**Exercise** (`data/exercises/*.json`):
```json
{
  "id": "ex-select-all",
  "title": "查询所有员工",
  "category": "05 SQL与迁移",
  "difficulty": "入门",
  "order": 1,
  "description": "...",
  "hint": "...",
  "solution": "SELECT * FROM employees;",
  "validateType": "result_match",
  "expectedSQL": "SELECT * FROM employees;",
  "minRows": 0
}
```

### 知识网络与课程学习共享数据

知识网络视图不维护独立数据源，直接通过 `GetLessons` API 获取课程数据并映射为知识网络节点。前端的分类列表（`categories` / `categoryMap`）在 `knowledge-network.js` 中硬编码为常量，与 `data/categories.json` 保持一致；用户新增的自定义分类通过 `saveKnowledgeCategory` 持久化到后端，前端通过响应式对象动态追加。

**禁止在前端使用动态 `import()` 加载 Wails 绑定**，所有 Wails API 引用必须在文件顶部使用静态 `import { ... } from '../../wailsjs/go/main/App'`。

## 构建

```bash
# 前端依赖（首次或 package.json 变更时）
cd frontend && npm install

# 完整构建（Go + 前端）
C:\Users\x\go\bin\wails.exe build
```

每次修改 Go 代码或前端代码后，必须重新 `wails build`。

## 开发约定

1. **数据放 JSON，不放 Go 常量** — 课程、练习、分类数据都放在 `data/` 下的 JSON 文件中
2. **前端分类可硬编码** — `knowledge-network.js` 中的 `categories` / `categoryMap` 为硬编码常量，与 `data/categories.json` 保持一致；用户新增分类运行时动态追加到响应式对象
3. **禁止动态 import()** — 前端所有 Wails API 调用使用顶部静态 `import`，不使用 `await import()`
4. **修改后必须 build** — `wails build` 重新编译
5. **JSON 文件使用 UTF-8 无 BOM** — 加载时会自动 stripBOM 兜底
6. **分类 key 用下划线命名** — 如 `01_data_modeling`；label 用中文带编号 — 如 `01 数据建模`
7. **课程 category 字段用中文 label** — 与 `categories.json` 中的 label 对应
