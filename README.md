<div align="center">

<h1>OPS Admin Console</h1>

<p><b>运维集成管理后台</b> — AD · 打印 · VPN · 凭据 · 会话 · 审计</p>

<p><b>简体中文</b> · <a href="README.en.md">English</a></p>

AD 账号、打印系统用户、VPN 账号，通常要分别登录三套管理端来回切换。  
本项目把它们收进一个**自托管**的运维管理后台：Go 后端 + Vue 3 控制台 + 单文件 SQLite。  
一个二进制加一份 Nginx 配置就能跑起来；项目凭据按管理员隔离并加密存储，操作全量留痕，数据都落在你自己的磁盘上；仓库里没有真实账号、没有密码、没有内网主机名。

<p>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue?labelColor=1f2937" alt="MIT License"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white&labelColor=1f2937" alt="Go 1.26+"></a>
  <a href="https://vuejs.org/"><img src="https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white&labelColor=1f2937" alt="Vue 3"></a>
  <a href="https://www.sqlite.org/"><img src="https://img.shields.io/badge/SQLite-single%20file-003B57?logo=sqlite&logoColor=white&labelColor=1f2937" alt="SQLite"></a>
  <img src="https://img.shields.io/badge/%E9%A1%B9%E7%9B%AE-AD%20%2F%20%E6%89%93%E5%8D%B0%20%2F%20VPN-059669?labelColor=1f2937" alt="AD / 打印 / VPN">
</p>

<p>
  <b><a href="#它做什么">它做什么</a></b> ·
  <a href="#怎么工作">怎么工作</a> ·
  <a href="#技术栈">技术栈</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#部署">部署</a> ·
  <a href="#会话与安全">会话与安全</a> ·
  <a href="#api-文档">API</a> ·
  <a href="#常见问题">常见问题</a> ·
  <a href="#项目结构">项目结构</a> ·
  <a href="#文档">文档</a>
</p>

</div>

---

本项目是面向企业内网运维场景的前后端分离系统，由 Go + SQLite3 后端与 Vue 3 + Naive UI 前端组成，整合 AD、打印、VPN 三类项目管理能力，提供统一登录、项目凭据隔离、项目会话复用、异步任务执行、缓存倒计时保活与操作日志审计。全量接口清单、Nginx/HTTPS 示例与排障手册见 [《完整手册》](docs/manual.md)。

## 它做什么

- **统一认证与账号** — 管理员注册、登录、修改密码；登录态为 Token + 过期时间，系统不内置默认账号，首个管理员由注册接口创建。
- **三类项目聚合** — 在一个控制台里完成 AD、打印、VPN 三类系统的用户管理：AD 支持新增、模板批量导入、查询、重置密码、解锁、修改姓名/描述、删除（支持多用户批量删除，用户名可用逗号、分号或斜杠分隔）；新打印（CPMS）支持新增、查询、重置密码、修改、删除（支持多用户批量删除，查询值可用逗号、分号或斜杠分隔），部门与角色下拉动态加载；旧打印（printhub）入口已停用，后端能力保留；VPN 支持新增（多用户可用逗号、分号或斜杠分隔批量创建）、查询、修改密码、修改状态（查询与修改均支持按描述、用户名或邮箱定位）、批量删除，所属父组下拉动态获取（获取失败时报错且下拉为空，重新进入页面重试），并可选同步删除防火墙上的 VPN 账户。
- **项目凭据隔离与加密** — 每个管理员独立维护各项目的账号密码，互不可见；密码以 `enc:v1:` 前缀加密落库，支持密钥轮换后的历史密钥回退解密；保存凭据会立即清理该项目会话，下次进入重新校验。
- **会话复用与保活** — 首次进入项目建立会话，后续操作默认复用，不重复登录；缓存倒计时到期后前端仅对已缓存会话静默保活，不再强制重登；同一浏览器同 Token 多窗口共享倒计时；页面关闭超过设定时长自动清理全部 Token 与项目会话。
- **异步任务执行** — 批量操作提交后返回 `job_id`，前端轮询进度：百分比、逐条日志、结果文本与结果项列表，适合批量创建、批量删除这类长任务。
- **操作日志审计** — 登录、注册、项目加载、项目操作成功/失败全链路记录，支持分页查询（每页 20/30/50/100/200 条）。
- **移动端适配** — 响应式布局：窄屏抽屉导航、项目页功能下拉切换、凭据卡片自适应列数、日志表格横向滚动。

**它不是**运维监控平台，也不是资产台账系统：本项目管的是「账号操作」这个动作面——开号、改密、解锁、销户，不做网络扫描，不采集指标，不代理日常告警。

同一个运维场景，放在两种做法里大致是这样：

| 现场 | 分别登录三套管理端 | 用本系统 |
| --- | --- | --- |
| 新员工入职开号 | 依次登录 AD、打印、VPN 三套系统 | 统一入口逐项办理，AD 支持模板批量导入 |
| 重置 VPN 密码 | 重新登录 VPN 管理端 | 项目会话已复用，直接操作 |
| 各系统账号密码 | 散落在个人笔记里 | 按管理员隔离保存，加密落库 |
| 谁做过什么操作 | 三套系统三份日志，口径不一 | 统一操作日志，全链路留痕 |
| 会话过期 | 操作到一半突发报错，从头再来 | 倒计时归零静默保活，会话持续可用 |

## 怎么工作

```text
        浏览器
           │  http / https
           ▼
  ┌──────────────────────────────────────┐
  │  Nginx（宿主机）                       │
  │  /          → Vue 3 静态资源 (dist)   │
  │  /api/ · /health → Go 后端           │
  └──────────────────────────────────────┘
        │                        │
        ▼                        ▼
  Vue 3 控制台              Go 1.26 后端
  静态托管                  HTTP :8080
                                   │
          ┌────────────────┼────────────────┐
          ▼                ▼                ▼
     ITOPS（AD）      迅维打印系统      天融信 VPN / 防火墙
     HTTP 接口        HTTP 接口         SSH
                                   │
                          db/ops_admin.db
                          SQLite 单文件
```

- **谁负责什么** — 控制台负责展示与操作编排；项目登录、实际运维动作由后端以保存的项目凭据执行，变更与结果写入操作日志。
- **数据放哪** — SQLite 单文件数据库是账号与凭据的事实来源（`backend/db/ops_admin.db`），AD 批量导入模板与上传文件在 `backend/data/`。
- **敏感信息** — 项目密码以 `CREDENTIAL_SECRET` 为主密钥加密存储，支持 `CREDENTIAL_SECRET_FALLBACKS` 历史密钥回退；仓库与文档中不出现真实凭据。
- **对外暴露** — 只有健康检查、登录、注册接口可匿名访问，其余接口一律要求 `Authorization: Bearer <token>`。

## 技术栈

| 层 | 选型 |
| --- | --- |
| 后端语言 | Go 1.26 |
| 数据库 | SQLite（[modernc.org/sqlite](https://gitlab.com/cznic/sqlite) 纯 Go 驱动，无 CGO） |
| Excel 处理 | [excelize](https://github.com/qax-os/excelize) v2（AD 批量模板与结果文件） |
| 加密 | golang.org/x/crypto（项目凭据加密存储） |
| 前端框架 | Vue 3 + Naive UI |
| 语言与构建 | TypeScript 5 + Vite 5 |
| 状态与路由 | Pinia（含持久化插件）+ Vue Router |
| 图表与终端 | ECharts 6、xterm |
| 代码质量 | ESLint 9（扁平配置）+ Prettier + vue-tsc |

## 快速开始

本地开发需要 **Go 1.24+（推荐 1.26.x）** 与 **Node.js 18+（推荐 20 LTS）**。

```bash
git clone https://github.com/zyx3721/ops-integrated-admin-console.git
cd ops-integrated-admin-console
```

**后端**

```bash
cd backend
go mod tidy
cp .env.example .env      # 按需修改内网地址与密钥
go run main.go
```

后端默认监听 `http://localhost:8080`（由 `ADDR` 控制），数据库不存在时自动初始化表结构。首次使用需先在前端注册管理员账号，**系统不内置默认账号**。

**前端**（另开一个终端）

```bash
cd frontend
npm install
npm run dev
```

前端默认运行在 `http://localhost:3000`；开发服务器会把 `/api` 反向代理到 `http://127.0.0.1:8080`（后端端口不是 8080 时，在 `frontend/.env` 中设置 `VITE_API_BASE` 覆盖）。

打开 `http://localhost:3000`，先注册管理员账号再登录。到「项目凭据」页面保存 AD/打印/VPN 的账号密码后，即可进入各项目管理。

## 部署

只保留一种方式：**源码构建 + Nginx 反向代理**。systemd 常驻、HTTPS 与完整 Nginx 示例见 [《完整手册》第七章](docs/manual.md#七生产环境部署)。

**1. 构建后端**

```bash
cd backend
go mod tidy
cp .env.example .env      # 生产环境务必替换 CREDENTIAL_SECRET
go build -o ops-backend main.go
./ops-backend
```

**2. 构建前端**

```bash
cd frontend
npm install
npm run build
```

构建产物在 `frontend/dist`，整体上传到服务器（如 `/data/ops-integrated-admin-console/frontend/dist`）。

**3. Nginx 收口**

```nginx
server {
    listen 80;
    server_name your-domain.com;
    client_max_body_size 50m;

    root /data/ops-integrated-admin-console/frontend/dist;
    index index.html;

    # 前端路由回退（history 模式）
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 后端 API 反向代理
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_connect_timeout 60s;
        proxy_send_timeout 300s;
        proxy_read_timeout 300s;
    }

    # 健康检查
    location /health {
        proxy_pass http://127.0.0.1:8080;
    }
}
```

**访问**

- 控制台：`http://your-domain.com`
- 健康检查：`http://your-domain.com/health`

**后端环境变量**

| 变量 | 默认值 / 示例 | 说明 |
| --- | --- | --- |
| `AD_API_URL` | `http://ad.example.internal/` | AD 项目后端接口基础地址 |
| `PRINT_API_URL` | `http://print.example.internal/printhub/` | 旧打印项目后端接口基础地址 |
| `PRINT_NEW_API_URL` | `https://10.24.1.122:8085/cpms` | 新打印（CPMS）项目接口基础地址 |
| `VPN_SSH_ADDR` | `vpn.example.internal` | VPN 系统 SSH 登录地址 |
| `FIREWALL_SSH_ADDR` | `firewall.example.internal` | 防火墙 SSH 地址，VPN 联动删除时使用 |
| `ADDR` | `:8080` | 后端 HTTP 监听地址 |
| `PROJECT_CACHE_TTL_MINUTES` | `10` | 项目会话空闲超时时长（同时作为前端缓存倒计时时长） |
| `SESSION_IDLE_TTL_MINUTES` | `60` | 页面关闭后的空闲超时时长，超时清理全部 Token |
| `CREDENTIAL_SECRET` | 无安全默认值 | 凭据加密主密钥，建议不少于 16 位随机字符串 |
| `CREDENTIAL_SECRET_FALLBACKS` | 可选 | 历史密钥回退列表（密钥轮换兼容），英文逗号分隔 |

**后端命令行参数**

后端同时支持命令行参数，显式传入的参数优先于环境变量与 `.env` 文件；`./ops-admin-console -v` 可查看版本信息（版本、commit、构建时间），`./ops-admin-console -h` 查看全部参数：

| 参数 | 等价环境变量 | 说明 |
| --- | --- | --- |
| `-addr` | `ADDR` | 后端 HTTP 监听地址 |
| `-ad-api-url` | `AD_API_URL` | AD 项目后端接口基础地址 |
| `-print-api-url` | `PRINT_API_URL` | 旧打印项目后端接口基础地址 |
| `-print-new-api-url` | `PRINT_NEW_API_URL` | 新打印（CPMS）项目接口基础地址 |
| `-vpn-ssh-addr` | `VPN_SSH_ADDR` | VPN 系统 SSH 登录地址 |
| `-firewall-ssh-addr` | `FIREWALL_SSH_ADDR` | 防火墙 SSH 地址，VPN 联动删除时使用 |
| `-credential-secret` | `CREDENTIAL_SECRET` | 凭据加密主密钥 |
| `-project-cache-ttl` | `PROJECT_CACHE_TTL_MINUTES` | 项目会话空闲超时时长（分钟） |
| `-session-idle-ttl` | `SESSION_IDLE_TTL_MINUTES` | 页面关闭空闲超时时长（分钟） |
| `-env` | 无 | 指定 `.env` 配置文件路径 |
| `-v`、`-version` | 无 | 显示版本信息并退出 |

## 会话与安全

```text
管理员登录控制台，保存各项目凭据
        +
Bearer Token 逐接口校验，匿名仅开放健康检查 / 登录 / 注册
        +
项目密码以主密钥加密落库，密钥轮换走回退列表
        +
页面关闭超时自动清理 Token 与项目会话
```

- **凭据隔离** — 项目凭据按管理员隔离，每人只能看到并使用自己的项目账号。
- **会话复用** — 项目会话按「系统 Token + 项目类型」缓存复用，`session_state` 返回 `first_login` / `reused` 两种状态，前端可视化展示。
- **倒计时与超时** — `PROJECT_CACHE_TTL_MINUTES` 控制项目会话空闲超时，同时作为前端缓存倒计时；倒计时归零仅对已缓存会话静默保活，不重新登录；`SESSION_IDLE_TTL_MINUTES` 控制页面关闭超时，超时后回到登录页。
- **服务停止清理** — 后端进程收到退出信号（如 Ctrl+C、`systemctl stop`）时，会先停止接收新请求，再主动关闭全部缓存的项目会话连接，避免项目端管理员会话残留。
- **先改默认配置** — 生产环境务必替换 `CREDENTIAL_SECRET`，并通过 Nginx 配置 HTTPS。
- **保护数据目录** — `backend/db/ops_admin.db` 与 `backend/.env` 含敏感数据，目录权限只授予运行服务的账号；二者已在 `.gitignore` 中排除。
- **定期备份** — 建议定期备份 `backend/db/ops_admin.db`。

## API 文档

后端接口以 `/api` 为主前缀（健康检查同时支持 `/health` 与 `/api/health`）。

| 模块 | 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- | --- |
| 健康检查 | GET | `/health` | 否 | 服务健康检查 |
| 健康检查 | GET | `/api/health` | 否 | 兼容前缀形式的健康检查 |
| 认证 | POST | `/api/auth/login` | 否 | 管理员登录 |
| 认证 | POST | `/api/auth/register` | 否 | 管理员注册 |
| 认证 | GET | `/api/auth/me` | 是 | 当前登录信息、项目缓存 TTL 与页面关闭超时 TTL |
| 认证 | POST | `/api/auth/window-close-start` | 是 | 最后一个系统页面关闭后开始超时计时 |
| 认证 | POST | `/api/auth/window-close-cancel` | 是 | 超时前重新打开页面后取消计时 |
| 认证 | POST | `/api/auth/logout` | 是 | 退出登录并清理全部 Token 与项目会话 |
| 认证 | POST | `/api/auth/change-password` | 是 | 修改管理员密码 |
| 项目凭据 | GET | `/api/projects/credentials` | 是 | 获取当前管理员项目凭据 |
| 项目凭据 | PUT | `/api/projects/credentials/{project_type}` | 是 | 保存项目凭据（`ad/print/print_new/vpn/vpn_firewall`） |
| 项目加载 | POST | `/api/projects/{project}/load` | 是 | 进入项目并建立或复用会话 |
| AD 批量模板 | GET | `/api/projects/ad/batch-template` | 是 | 下载 AD 批量创建模板 |
| AD 批量上传 | POST | `/api/projects/ad/batch-upload` | 是 | 上传 AD 批量文件（`multipart/form-data`） |
| AD 批量文件列表 | GET | `/api/projects/ad/batch-files` | 是 | 查询已上传批量文件 |
| 项目操作（同步） | POST | `/api/projects/{project}/operate` | 是 | 基于当前项目会话执行操作 |
| 项目操作（异步） | POST | `/api/projects/operate-async` | 是 | 创建异步任务，返回 `job_id` |
| 异步任务查询 | GET | `/api/projects/operate-async/{job_id}` | 是 | 查询异步进度与结果 |
| 项目会话保活 | POST | `/api/projects/keepalive` | 是 | 复用缓存会话静默执行只读查询，防止项目端会话超时 |
| 操作日志 | GET | `/api/logs` | 是 | 分页查询操作日志 |

项目操作通过 `action` + `params` 传入：AD 为 `add_user` / `batch_add_users` / `search_user` / `reset_password` / `unlock_user` / `modify_description` / `modify_name` / `delete_user`；新打印（CPMS）为 `add_user` / `search_user` / `get_user` / `reset_password` / `modify_user` / `delete_user` / `get_meta`（部门与角色下拉数据）；旧打印为 `add_user` / `search_user` / `get_user` / `reset_password` / `modify_user` / `delete_user`；VPN 为 `add_user` / `search_user` / `modify_password` / `modify_status` / `delete_users` / `get_sections`（所属父组下拉数据）。异步接口的请求响应字段与日志查询参数见 [《完整手册》第八章](docs/manual.md#八api-文档)。

## 数据库

SQLite 单文件数据库，固定路径 `backend/db/ops_admin.db`，数据库不存在时自动初始化表结构。

| 表 | 用途 |
| --- | --- |
| `admins` | 管理员账号；表为空时不注入默认账号，由注册接口创建首个管理员 |
| `auth_tokens` | 登录态 Token 与过期时间 |
| `project_credentials` | 项目凭据（密码以 `enc:v1:` 前缀加密存储） |
| `operation_logs` | 操作日志（登录、注册、项目加载、项目操作） |

`project_load_state` 已废弃，旧版本数据库启动时会自动删除该表。

## 常见问题

**启动报 `database is locked (SQLITE_BUSY)`？**

多个后端实例同时占用了同一个 SQLite 文件。结束重复进程，确保只保留一个后端实例。

**报 `decrypt credential failed`？**

`CREDENTIAL_SECRET` 已更换，旧密文无法解密。将旧密钥追加到 `CREDENTIAL_SECRET_FALLBACKS`，或重新保存一次项目凭据。

**登录后提示「项目凭据未配置」？**

当前管理员还没有保存对应项目的账号密码。先到「项目凭据」页面保存，再进入项目管理。

**为什么不是每次操作都重新登录项目？**

项目会话按「系统 Token + 项目类型」复用。只要凭据未变更且空闲时长未超过 `PROJECT_CACHE_TTL_MINUTES`，后续操作直接复用现有会话；只有首次进入、凭据更新后再次进入，或会话空闲超时后再次操作时才会重新登录。缓存倒计时归零时，前端仅对已缓存的项目会话静默执行一次只读保活查询（不重新登录、不新建连接），防止长时间未操作导致项目端会话超时。

**关闭页面超过 1 小时后重新打开会发生什么？**

达到 `SESSION_IDLE_TTL_MINUTES` 后，后端自动清理该账号全部 Token 与项目会话缓存；再次访问会先回到登录页。超时前重新打开页面会取消计时；中途修改该配置，本次关闭周期通常仍按浏览器里保存的旧值判断，下次登录后才按新值生效。

**同账号开了多个窗口，缓存倒计时以谁为准？**

同一浏览器、同一账号且同一 Token 的多窗口共享同一份倒计时；任一窗口触发保活后，其它窗口同步新状态。不同浏览器、无痕窗口或重新登录后的新 Token 各自独立。

**前端中文显示乱码？**

文件或终端编码不是 UTF-8。统一使用 UTF-8 编码保存与查看。

其余问题见 [《完整手册》第十章](docs/manual.md#十常见问题)。

## 项目结构

```text
ops-integrated-admin-console/
├── backend/                 Go 后端服务
│   ├── main.go              服务入口、命令行参数与版本信息
│   ├── internal/
│   │   ├── runtime/         运行时编排：配置、数据库、HTTP 处理、异步任务、认证与会话管理
│   │   ├── buildinfo/       构建信息变量，发布时由 CI 通过 -ldflags -X 注入
│   │   └── project/         项目适配器：AD / 旧打印 / 新打印（CPMS）/ VPN 的登录与操作实现
│   ├── db/                  SQLite 数据库文件（运行时生成）
│   ├── data/                AD 批量模板与上传文件
│   ├── .env.example         环境变量模板
│   └── go.mod / go.sum
├── docs/                    完整手册
├── frontend/                Vue 3 控制台
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── eslint.config.js     ESLint 9 扁平配置
│   ├── .prettierrc          Prettier 配置
│   ├── public/              静态资源
│   └── src/
│       ├── api/             按模块划分的接口封装
│       ├── components/      通用组件
│       ├── config/          项目配置（AD / 旧打印 / 新打印 / VPN）
│       ├── layout/          布局
│       ├── router/          路由定义
│       ├── stores/          Pinia 状态（含持久化）
│       ├── styles/          全局样式与主题
│       ├── utils/           请求封装、加密、WebSocket 等工具
│       ├── views/           页面（登录注册、项目凭据、三类项目管理、操作日志等）
│       ├── App.vue
│       └── main.ts
├── LICENSE
├── README.md                中文说明（本文件）
├── README.en.md             English
└── docs/manual.md           完整手册（全量接口清单、Nginx/HTTPS 示例与排障）
```

## 文档

| 先看这个 | 再往下 |
| --- | --- |
| [快速开始](#快速开始) | 本地起后端与前端，注册首个管理员 |
| [部署](#部署) | 源码构建、环境变量与 Nginx 反向代理 |
| [会话与安全](#会话与安全) | 凭据加密、会话复用、保活与超时机制 |
| [完整手册](docs/manual.md) | 全量接口参数、Nginx/HTTPS 完整示例、systemd 与排障 |
| [English README](README.en.md) | 同样的内容，英文版 |

## 版本历史

| 版本 | 发布日期 | 更新日志 |
| --- | --- | --- |
| v1.2.1 | 2026-12-31 | [verchanglog/v1.2.1.md](verchanglog/v1.2.1.md) |
| v1.2.0 | 2026-12-18 | [verchanglog/v1.2.0.md](verchanglog/v1.2.0.md) |
| v1.1.3 | 2026-09-28 | [verchanglog/v1.1.3.md](verchanglog/v1.1.3.md) |
| v1.1.2 | 2026-09-28 | [verchanglog/v1.1.2.md](verchanglog/v1.1.2.md) |
| v1.1.1 | 2026-09-24 | [verchanglog/v1.1.1.md](verchanglog/v1.1.1.md) |
| v1.1.0 | 2026-09-21 | [verchanglog/v1.1.0.md](verchanglog/v1.1.0.md) |
| v1.0.0 | 2026-09-20 | [verchanglog/v1.0.0.md](verchanglog/v1.0.0.md) |

## 致谢

感谢以下开源项目与技术社区：

- mars-admin — 前端基础模板参考
- [Naive UI](https://www.naiveui.com/) — Vue 3 组件库
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) — 纯 Go 实现的 SQLite 驱动
- [excelize](https://github.com/qax-os/excelize) — Excel 文件读写库
- [ITOPS](https://github.com/openitsystem/itops) — AD 管理参考（经二开）

也感谢原工具 `AD_Tool`、`Print_Tool`、`VPN_Tool` 提供的业务逻辑迁移对照。

## 许可证

本项目采用 [MIT License](LICENSE) 开源协议，可自由使用、复制、修改、合并、发布、分发、再许可与销售，只需在所有副本或重要部分中保留版权声明与许可声明。

## 联系方式

- **Email**：416685476@qq.com
- **GitHub Issues**：[zyx3721/ops-integrated-admin-console/issues](https://github.com/zyx3721/ops-integrated-admin-console/issues)
- **项目主页**：[github.com/zyx3721/ops-integrated-admin-console](https://github.com/zyx3721/ops-integrated-admin-console)

---

**⭐ 如果这个项目对您有帮助，欢迎 Star 支持！**
