# 家庭资源中心 · MediaHub

面向家庭本地资源（视频、音乐、书籍 / 漫画、图片、文档、其他文件）的统一索引与管理系统。
**只做资源管理，不做播放与转码**；播放、打开文件等能力通过 Jellyfin、Emby、VLC / PotPlayer 协议或自定义 URL 模板等**第三方接口接入**。

- 后端：**Go 1.27**（纯 Go SQLite 驱动，无 CGO，单二进制，常驻内存约十几 MB）+ SQLite
- 前端：**Vue 3 + TypeScript + Pinia + Vite**
- 部署：**Home Assistant 加载项**（ingress 面板、端口 8105、挂载 `/media` `/share`），也可独立 Docker / 直接运行
- 界面：**PC 工作台**（侧栏 + 多列网格，`/pc`）与**移动端**（底部导航 + 单列卡片，`/m`）两套独立设计，按设备自动选择

## 功能（框架阶段）

- **资源索引**：添加本机目录后异步扫描，只记录路径、大小、修改时间、类型，不改动原文件；支持增量重扫与过期条目清理
- **多维管理**：按类型 / 来源目录 / 标签 / 收藏筛选，关键词搜索、多种排序、分页加载
- **元数据编辑**：标题、作者、系列、年份、评分、标签、收藏，全部只写入索引库并跨重扫保留
- **分布式节点**：中心（hub）+ 轻量扫描代理（agent）同一二进制文件；代理负责扫描所在机器的本地 / NAS 目录并分批上报索引
- **第三方接入**：链接模板式管理 Jellyfin / Emby / Plex / 本地播放器协议 / 自定义 URL，卡片与详情页自动生成打开按钮
- **PC / 移动端分离**：两套布局、组件与交互密度分别设计，共用同一套 API 与状态层
- **适配 Home Assistant**：ingress 前缀自动适配、iframe 嵌入、深浅主题、`/data` 持久化

## 架构

```
┌────────────┐   HTTPS / ingress   ┌──────────────────────────┐   REST /api/v1   ┌─────────────────────┐
│  PC 工作台  │ ──────────────────▶ │   Hub（Go + SQLite）      │ ◀─────────────── │  扫描代理 Agent      │
│  移动端     │                     │  · 资源/节点/目录/统计      │   注册/心跳/同步   │  NAS / 电脑 / 硬盘    │
└────────────┘                     │  · 本地目录扫描            │                  └─────────────────────┘
                                   │  · 元数据 Provider 注册表   │
                                   │  · 第三方链接模板展开       │
                                   └────────────┬─────────────┘
                                                │ URL 模板 / 后续扩展接口
                                  ┌─────────────▼─────────────┐
                                  │ Jellyfin / Emby / VLC /    │
                                  │ 自定义链接 / 元数据源        │
                                  └───────────────────────────┘
```

### 分布式设计

1. **同一二进制、两种角色**：
   - `mediahub`（默认 hub）：HTTP API + 静态前端 + SQLite + 本机目录扫描
   - `mediahub -mode agent`：只读扫描指定目录，把索引分批 `POST /api/v1/agent/sync` 到中心，并定时心跳 / 重扫
2. **代理协议**（`/api/v1/agent/*`，`X-Agent-Token` 鉴权）：
   - `POST /register`：注册并返回 `node_id`，代理把 `node_id` 存在自己的数据目录，后续复用
   - `POST /heartbeat`：刷新在线状态（90 秒内有心跳即在线）
   - `POST /sync`：按 `scan_token` 分批上报资源；`complete=true` 时清理本次未出现的旧索引
3. **存储与接口解耦**：`internal/domain.Store` 是持久化端口，目前由 `internal/store.SQLite` 实现，后续可替换为 PostgreSQL 等；`internal/domain.MetadataProvider`、`PlaybackProvider` 与 `internal/events.Bus` 为后期扩展预留
4. **API 版本化**：所有接口挂在 `/api/v1` 下，JSON 响应；后续可平滑加 `/api/v2` 或独立网关

## 目录结构

```
mediahub/
├── config.yaml / repository.yaml / Dockerfile   # HA 加载项与镜像
├── backend/
│   ├── cmd/mediahub/main.go                     # hub / agent 入口
│   └── internal/
│       ├── domain/      # 领域模型 + Store / Provider 接口
│       ├── store/       # SQLite 实现（modernc.org/sqlite）
│       ├── scanner/     # 流式目录扫描与类型识别
│       ├── hub/         # 核心业务编排：扫描、代理同步、统计、第三方链接
│       ├── agent/       # 轻量扫描代理
│       ├── api/         # REST API、agent 协议、中间件、静态托管
│       ├── events/      # 进程内事件总线（可替换 MQ）
│       ├── metadata/    # 元数据 Provider 注册表
│       └── integration/ # 第三方链接模板展开
├── frontend/
│   └── src/
│       ├── layouts/     # PcLayout / MobileLayout
│       ├── views/pc/    # PcHome / PcLibrary / PcAsset / PcNodes / PcIntegrations
│       ├── views/mobile/# MobileHome / MobileLibrary / MobileAsset / MobileNodes / MobileSettings
│       ├── stores/      # Pinia 状态与筛选
│       └── api/         # fetch 封装
└── scripts/
    ├── dev.mjs / pack-addon.sh
```

## API 一览（v1）

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/health` | 存活检查 |
| GET | `/api/v1/system/info` | 名称、版本、能力、集成类型 |
| GET / PATCH | `/api/v1/assets` / `/api/v1/assets/{id}` | 资源列表（`q/kind/source_id/tag/favorite/sort/page/page_size`）/ 详情 / 修改元数据 |
| GET | `/api/v1/stats` | 总览统计（含类型分布与最近入库） |
| GET | `/api/v1/tags` | 已使用标签 |
| GET / POST | `/api/v1/sources` | 资源目录列表 / 添加本机目录（自动开始扫描） |
| DELETE / POST | `/api/v1/sources/{id}` / `/api/v1/sources/{id}/scan` | 移除目录 / 触发重扫 |
| GET | `/api/v1/sources/{id}/status` | 扫描进度 |
| GET / DELETE | `/api/v1/nodes` / `/api/v1/nodes/{id}` | 节点列表 / 移除代理节点 |
| GET / POST / DELETE | `/api/v1/integrations` | 第三方打开方式管理 |
| POST | `/api/v1/agent/register` | 代理注册 |
| POST | `/api/v1/agent/heartbeat` | 代理心跳 |
| POST | `/api/v1/agent/sync` | 代理批量同步索引 |

管理接口可选 Bearer Token（`API_TOKEN`），代理接口使用独立 `AGENT_TOKEN`。两者均未配置时仅建议在受信任的家庭内网 / HA ingress 下使用。

## Home Assistant 加载项

1. 把项目推到 GitHub 后，在 HA `设置 → 加载项 → 加载项商店 → ⋮ → 仓库` 添加本仓库地址（或将 `bash scripts/pack-addon.sh` 产物拷到 HA 的 `/addons/mediahub/` 本地安装）。
2. 安装「家庭资源中心」，在配置里可填 `node_name`、`api_token`、`agent_token`。
3. 加载项已声明 `map: media:rw, share:rw`，在容器内用 `/media/...` 或 `/share/...` 路径添加本机目录即可。
4. 若侧栏未出现入口，到加载项详情页手动开启「在侧边栏显示」；直连地址为 `http://<HA-IP>:8105`。
5. 数据保存在 `/data/mediahub.db`；升级加载项不会删除 `/data`。

## 本地开发与测试

需要 Go 1.24+（当前使用 1.27）与 Node 20+。

```bash
# 前端依赖
cd frontend && npm install

# 一键起后端 8105 + 前端 5173
node scripts/dev.mjs
```

或分开运行：

```bash
# 后端（开发时默认端口 8105，数据在 backend/data/mediahub.db）
cd backend && go run ./cmd/mediahub

# 前端（5173 会把 /api 代理到 8105）
cd frontend && npm run dev
```

浏览器打开 `http://127.0.0.1:5173/pc`（电脑版）或 `http://127.0.0.1:5173/m`（手机版）。

```bash
# 后端集成测试（含本地扫描、元数据修改、第三方链接、代理同步全链路）
cd backend && go test ./...

# 前端类型检查与构建
cd frontend && npm run build

# 二进制构建
cd backend && go build -trimpath -ldflags="-s -w" -o mediahub ./cmd/mediahub
```

## 部署扫描代理

代理与中心是同一个可执行文件（Hub 二进制也可以直接拷到 NAS / 电脑运行 agent 模式）：

```bash
mediahub -mode agent \
  -hub http://<HA-IP>:8105 \
  -token <AGENT_TOKEN> \
  -name NAS \
  -data /data/mediahub-agent \
  -root /volume1/media \
  -root /volume1/photos
```

- `-root` 可重复多次；默认首次启动立即全量扫描，之后每 30 分钟增量重扫（`-interval 分钟` 可调）
- `-once` 表示只执行一次注册 + 扫描 + 心跳后退出，适合配合 cron / 计划任务
- 同一个代理二进制可在多台机器重复部署，各自独立 `-name` 与 `-data`

## 第三方接入模板

在「第三方接入 / 我的 → 第三方打开」中新增入口，模板占位符：

| 占位符 | 含义 |
|---|---|
| `{id}` `{path}` `{rel_path}` `{name}` `{title}` `{creator}` `{series}` `{ext}` `{kind}` | 原始值 |
| `{title_enc}` `{path_enc}` 等 `_enc` 后缀 | URL Query 编码 |
| `{path_path}` 等 `_path` 后缀 | URL Path 编码 |

预置示例：Jellyfin 搜索、Emby 搜索、`vlc://{path_enc}`、自定义文件链接。
后续接入元数据刮削 / 自动播放时，实现 `domain.MetadataProvider` 或新的 `integration` Provider 并在注册表登记即可，无需改动 API 与页面。

## 后续路线

- v0.2：扫描任务历史、目录排除规则、批量编辑、标签管理页
- v0.3：元数据 Provider（视频 TMDB / Bangumi、音频内嵌标签、电子书 ComicInfo / EPUB 元数据、图片 EXIF）
- v0.4：Jellyfin / Emby 连接器（同步已有媒体库与播放记录）、Webhook / HA 通知
- 播放 / 转码始终不内置，交给 Jellyfin 或本地播放器完成
