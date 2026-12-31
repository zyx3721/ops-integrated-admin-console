<div align="center">

<h1>OPS Admin Console</h1>

<p><b>Integrated ops admin console</b> — AD · Print · VPN · credentials · sessions · audit</p>

<p><a href="README.md">简体中文</a> · <b>English</b></p>

AD accounts, print-system users and VPN accounts usually mean signing in to three separate admin consoles.  
This project pulls them into one **self-hosted** ops admin console: a Go backend, a Vue 3 console and a single-file SQLite database.  
One binary plus one Nginx config is all it takes; project credentials are isolated per admin and encrypted at rest, every operation is audited, and all data stays on your own disk. The repository holds no real accounts, no passwords and no internal hostnames.

<p>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue?labelColor=1f2937" alt="MIT License"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white&labelColor=1f2937" alt="Go 1.26+"></a>
  <a href="https://vuejs.org/"><img src="https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white&labelColor=1f2937" alt="Vue 3"></a>
  <a href="https://www.sqlite.org/"><img src="https://img.shields.io/badge/SQLite-single%20file-003B57?logo=sqlite&logoColor=white&labelColor=1f2937" alt="SQLite"></a>
  <img src="https://img.shields.io/badge/projects-AD%20%2F%20Print%20%2F%20VPN-059669?labelColor=1f2937" alt="AD / Print / VPN">
</p>

<p>
  <b><a href="#what-it-does">What it does</a></b> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#tech-stack">Tech stack</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#deployment">Deployment</a> ·
  <a href="#sessions-and-security">Sessions</a> ·
  <a href="#api-docs">API</a> ·
  <a href="#faq">FAQ</a> ·
  <a href="#repository-layout">Layout</a> ·
  <a href="#documentation">Docs</a>
</p>

</div>

---

This is a frontend/backend-split system for enterprise intranet operations, combining a Go + SQLite3 backend with a Vue 3 + Naive UI console. It integrates AD, print and VPN project management with unified sign-in, per-admin credential isolation, project session reuse, async job execution, countdown-triggered session keepalive and operation audit logging. For the full API list, Nginx/HTTPS examples and troubleshooting, see the [full manual](docs/manual.md).

## What it does

- **Unified authentication and accounts** — admin registration, sign-in and password change; sessions are token + expiry based, and the system ships with **no default account** — the first admin is created through the register endpoint.
- **Three projects in one console** — user management for AD, print and VPN systems: AD covers create, template-based bulk import, search, password reset, unlock, name/description changes and deletion (batch deletion of multiple users separated by commas, semicolons or slashes); the new print system (CPMS) covers create, search, password reset, modify and delete (batch deletion of multiple search values separated by commas, semicolons or slashes) with dynamically loaded department and role options; the legacy print (printhub) entry is disabled while its backend capabilities remain; VPN covers create (multiple users can be batch-created with comma, semicolon or slash separators), search, password change and status change (search and modification support locating by description, username or email), and batch deletion; parent-group options are fetched dynamically (on failure an error is shown and the dropdown stays empty; re-enter the page to retry), optionally deleting the matching account on the firewall as well.
- **Credential isolation and encryption** — every admin maintains their own project credentials, invisible to others; passwords are stored encrypted with an `enc:v1:` prefix, with historical-key fallback for key rotation; saving credentials clears that project's session immediately so the next action re-validates.
- **Session reuse and keepalive** — the first visit to a project establishes a session and later operations reuse it instead of signing in again; when the cache countdown expires the console only keeps cached sessions alive silently instead of forcing a re-login; multiple windows in the same browser share one countdown; closing the page beyond the idle threshold clears all tokens and project sessions.
- **Async job execution** — bulk operations return a `job_id` that the console polls for progress percentage, incremental log lines, result text and result item lists — built for long-running batch create/delete tasks.
- **Operation audit log** — sign-in, registration, project loads and project operations (success or failure) are all recorded, with paginated queries (20/30/50/100/200 rows per page).
- **Mobile support** — responsive layout: drawer navigation on narrow screens, a function selector on project pages, adaptive credential card columns and horizontal scrolling for log tables.

**It is not** a monitoring platform and not a CMDB. This project covers the *action* surface of account operations — create, reset, unlock, delete. It does not scan networks, collect metrics or proxy alerts.

The same ops scenario, two ways of running it:

| Situation | Three separate consoles | With this system |
| --- | --- | --- |
| Onboarding a new employee | Sign in to AD, print and VPN in turn | One console for all three; AD supports template-based bulk import |
| Resetting a VPN password | Sign in to the VPN console again | The project session is already reused — just act |
| Credentials for each system | Scattered across personal notes | Isolated per admin, encrypted at rest |
| Who did what | Three logs, three formats | One unified audit log for the full chain |
| Session expiry | A mid-task error sends you back to square one | Silent keepalive on countdown expiry keeps sessions usable |

## How it works

```text
        Browser
           │  http / https
           ▼
  ┌──────────────────────────────────────┐
  │  Nginx (host)                         │
  │  /          → Vue 3 statics (dist)    │
  │  /api/ · /health → Go backend         │
  └──────────────────────────────────────┘
        │                        │
        ▼                        ▼
  Vue 3 console             Go 1.26 backend
  static hosting            HTTP :8080
                                   │
          ┌────────────────┼────────────────┐
          ▼                ▼                ▼
      ITOPS (AD)       Print system     Topsec VPN / firewall
      HTTP API         HTTP API         SSH
                                   │
                          db/ops_admin.db
                          SQLite single file
```

- **Who does what** — the console renders and orchestrates; project sign-ins and the actual operations run in the backend using the stored project credentials, with every change and result written to the audit log.
- **Where data lives** — the single-file SQLite database is the source of truth for accounts and credentials (`backend/db/ops_admin.db`); AD bulk templates and uploaded files live in `backend/data/`.
- **Sensitive values** — project passwords are encrypted with `CREDENTIAL_SECRET` as the master key, with `CREDENTIAL_SECRET_FALLBACKS` for rotation; no real credentials appear in the repository or docs.
- **External surface** — only health checks, sign-in and registration are anonymous; every other endpoint requires `Authorization: Bearer <token>`.

## Tech stack

| Layer | Choice |
| --- | --- |
| Backend language | Go 1.26 |
| Database | SQLite ([modernc.org/sqlite](https://gitlab.com/cznic/sqlite), pure Go, no CGO) |
| Excel processing | [excelize](https://github.com/qax-os/excelize) v2 (AD bulk templates and result files) |
| Crypto | golang.org/x/crypto (project credential encryption) |
| Frontend framework | Vue 3 + Naive UI |
| Language and build | TypeScript 5 + Vite 5 |
| State and routing | Pinia (with persistence plugin) + Vue Router |
| Charts and terminal | ECharts 6, xterm |
| Code quality | ESLint 9 (flat config) + Prettier + vue-tsc |

## Quick start

Local development needs **Go 1.24+ (1.26.x recommended)** and **Node.js 18+ (20 LTS recommended)**.

```bash
git clone https://github.com/zyx3721/ops-integrated-admin-console.git
cd ops-integrated-admin-console
```

**Backend**

```bash
cd backend
go mod tidy
cp .env.example .env      # adjust internal addresses and keys as needed
go run main.go
```

The backend listens on `http://localhost:8080` (controlled by `ADDR`) and initializes the database schema on first start. Register the first admin account in the console — **there is no default account**.

**Frontend** (in another terminal)

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on `http://localhost:3000`; the dev server proxies `/api` to `http://127.0.0.1:8080` (set `VITE_API_BASE` in `frontend/.env` if your backend runs on another port).

Open `http://localhost:3000`, register an admin account and sign in. Save the AD/print/VPN credentials on the *Project credentials* page, then start managing each project.

## Deployment

One path only: **build from source + Nginx reverse proxy**. For systemd service files, HTTPS and the complete Nginx examples, see [chapter 7 of the full manual](docs/manual.md#七生产环境部署).

**1. Build the backend**

```bash
cd backend
go mod tidy
cp .env.example .env      # replace CREDENTIAL_SECRET for production
go build -o ops-backend main.go
./ops-backend
```

**2. Build the frontend**

```bash
cd frontend
npm install
npm run build
```

The build output lands in `frontend/dist`; upload the whole directory to the server (e.g. `/data/ops-integrated-admin-console/frontend/dist`).

**3. Front it with Nginx**

```nginx
server {
    listen 80;
    server_name your-domain.com;
    client_max_body_size 50m;

    root /data/ops-integrated-admin-console/frontend/dist;
    index index.html;

    # history-mode routing fallback
    location / {
        try_files $uri $uri/ /index.html;
    }

    # backend API reverse proxy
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

    # health check
    location /health {
        proxy_pass http://127.0.0.1:8080;
    }
}
```

**Access**

- Console: `http://your-domain.com`
- Health check: `http://your-domain.com/health`

**Backend environment variables**

| Variable | Default / example | Description |
| --- | --- | --- |
| `AD_API_URL` | `http://ad.example.internal/` | Base URL of the AD project backend |
| `PRINT_API_URL` | `http://print.example.internal/printhub/` | Base URL of the legacy print project backend |
| `PRINT_NEW_API_URL` | `https://10.24.1.122:8085/cpms` | Base URL of the new print (CPMS) project |
| `VPN_SSH_ADDR` | `vpn.example.internal` | SSH address of the VPN system |
| `FIREWALL_SSH_ADDR` | `firewall.example.internal` | SSH address of the firewall, used for VPN-linked deletion |
| `ADDR` | `:8080` | Backend HTTP listen address |
| `PROJECT_CACHE_TTL_MINUTES` | `10` | Project session idle timeout (also the console countdown) |
| `SESSION_IDLE_TTL_MINUTES` | `60` | Idle timeout after the page closes; all tokens are cleared |
| `CREDENTIAL_SECRET` | no safe default | Master key for credential encryption, 16+ random characters recommended |
| `CREDENTIAL_SECRET_FALLBACKS` | optional | Historical keys for rotation compatibility, comma-separated |

**Backend command-line flags**

The backend also accepts command-line flags; an explicitly passed flag takes precedence over environment variables and the `.env` file. `./ops-admin-console -v` prints version info (version, commit, build date), and `./ops-admin-console -h` lists all flags:

| Flag | Equivalent environment variable | Description |
| --- | --- | --- |
| `-addr` | `ADDR` | Backend HTTP listen address |
| `-ad-api-url` | `AD_API_URL` | Base URL of the AD project backend |
| `-print-api-url` | `PRINT_API_URL` | Base URL of the legacy print project backend |
| `-print-new-api-url` | `PRINT_NEW_API_URL` | Base URL of the new print (CPMS) project |
| `-vpn-ssh-addr` | `VPN_SSH_ADDR` | SSH address of the VPN system |
| `-firewall-ssh-addr` | `FIREWALL_SSH_ADDR` | SSH address of the firewall, used for VPN-linked deletion |
| `-credential-secret` | `CREDENTIAL_SECRET` | Master key for credential encryption |
| `-project-cache-ttl` | `PROJECT_CACHE_TTL_MINUTES` | Project session idle timeout (minutes) |
| `-session-idle-ttl` | `SESSION_IDLE_TTL_MINUTES` | Idle timeout after the page closes (minutes) |
| `-env` | none | Path to a custom `.env` file |
| `-v` / `-version` | none | Print version info and exit |

## Sessions and security

```text
Admin signs in and saves per-project credentials
        +
Bearer token checked per endpoint; only health, sign-in and register are anonymous
        +
Project passwords encrypted with a master key; key rotation via fallback list
        +
Page close beyond the idle timeout clears tokens and project sessions
```

- **Credential isolation** — project credentials are isolated per admin; each admin only sees and uses their own project accounts.
- **Session reuse** — project sessions are cached per "token + project type"; `session_state` returns `first_login` or `reused` and the console visualizes it.
- **Countdown and timeout** — `PROJECT_CACHE_TTL_MINUTES` drives the project session idle timeout and the console countdown; on expiry only a silent keepalive runs, without re-login; `SESSION_IDLE_TTL_MINUTES` drives the page-close timeout back to the sign-in page.
- **Shutdown cleanup** — when the backend receives a termination signal (e.g. Ctrl+C or `systemctl stop`), it stops accepting requests first, then actively closes every cached project session connection so no admin sessions linger on the project side.
- **Change defaults first** — replace `CREDENTIAL_SECRET` for production and serve over HTTPS via Nginx.
- **Protect the data directory** — `backend/db/ops_admin.db` and `backend/.env` hold sensitive data; grant access only to the service account. Both are excluded in `.gitignore`.
- **Back up regularly** — back up `backend/db/ops_admin.db` on a schedule.

## API docs

Backend endpoints are prefixed with `/api` (health checks accept both `/health` and `/api/health`).

| Module | Method | Path | Auth | Description |
| --- | --- | --- | --- | --- |
| Health | GET | `/health` | no | Service health check |
| Health | GET | `/api/health` | no | Prefixed health check |
| Auth | POST | `/api/auth/login` | no | Admin sign-in |
| Auth | POST | `/api/auth/register` | no | Admin registration |
| Auth | GET | `/api/auth/me` | yes | Current session info, project cache TTL and page-close TTL |
| Auth | POST | `/api/auth/window-close-start` | yes | Start the page-close idle timer for the last open tab |
| Auth | POST | `/api/auth/window-close-cancel` | yes | Cancel the timer when a page reopens in time |
| Auth | POST | `/api/auth/logout` | yes | Sign out and clear all tokens and project sessions |
| Auth | POST | `/api/auth/change-password` | yes | Change the admin password |
| Credentials | GET | `/api/projects/credentials` | yes | Get the current admin's project credentials |
| Credentials | PUT | `/api/projects/credentials/{project_type}` | yes | Save credentials (`ad/print/print_new/vpn/vpn_firewall`) |
| Project load | POST | `/api/projects/{project}/load` | yes | Enter a project, establish or reuse a session |
| AD bulk template | GET | `/api/projects/ad/batch-template` | yes | Download the AD bulk-create template |
| AD bulk upload | POST | `/api/projects/ad/batch-upload` | yes | Upload the AD bulk file (`multipart/form-data`) |
| AD bulk files | GET | `/api/projects/ad/batch-files` | yes | List uploaded bulk files |
| Operation (sync) | POST | `/api/projects/{project}/operate` | yes | Run an action on the current project session |
| Operation (async) | POST | `/api/projects/operate-async` | yes | Create an async job, returns `job_id` |
| Job status | GET | `/api/projects/operate-async/{job_id}` | yes | Poll async progress and results |
| Session keepalive | POST | `/api/projects/keepalive` | yes | Run read-only queries on cached sessions to keep them alive |
| Audit log | GET | `/api/logs` | yes | Paginated operation log queries |

Project operations take an `action` plus `params`: AD uses `add_user`, `batch_add_users`, `search_user`, `reset_password`, `unlock_user`, `modify_description`, `modify_name`, `delete_user`; the new print (CPMS) uses `add_user`, `search_user`, `get_user`, `reset_password`, `modify_user`, `delete_user`, `get_meta` (department and role options); legacy print uses `add_user`, `search_user`, `get_user`, `reset_password`, `modify_user`, `delete_user`; VPN uses `add_user`, `search_user`, `modify_password`, `modify_status`, `delete_users`, `get_sections` (parent-group options). For async request/response fields and log query parameters, see [chapter 8 of the full manual](docs/manual.md#八api-文档).

## Database

A single-file SQLite database at `backend/db/ops_admin.db`; the schema is initialized automatically when the file does not exist.

| Table | Purpose |
| --- | --- |
| `admins` | Admin accounts; no default row is injected — the first admin registers |
| `auth_tokens` | Session tokens and expiry times |
| `project_credentials` | Project credentials (passwords stored encrypted with an `enc:v1:` prefix) |
| `operation_logs` | Operation log (sign-in, registration, project loads, project operations) |

`project_load_state` is deprecated; startup deletes it from legacy databases automatically.

## FAQ

**Startup fails with `database is locked (SQLITE_BUSY)`?**

More than one backend instance is holding the same SQLite file. Kill the duplicate processes and keep a single backend instance.

**`decrypt credential failed`?**

`CREDENTIAL_SECRET` has changed and old ciphertexts cannot be decrypted. Append the old key to `CREDENTIAL_SECRET_FALLBACKS`, or re-save the project credentials.

**"Project credentials not configured" after sign-in?**

The current admin has not saved credentials for that project yet. Save them on the *Project credentials* page first, then open the project.

**Why does it not sign in to the project on every operation?**

Project sessions are reused per "token + project type". As long as the credentials have not changed and the session has been idle for less than `PROJECT_CACHE_TTL_MINUTES`, operations reuse the existing session; only the first visit, a revisit after credential changes, or a fresh sign-in after the session idles out signs in again. When the cache countdown expires, the console runs one silent read-only keepalive query on cached sessions only (no re-login, no new connections) to prevent project-side session timeouts from inactivity.

**What happens when I reopen the page more than an hour after closing it?**

Once `SESSION_IDLE_TTL_MINUTES` is reached, the backend clears all tokens and project sessions for that account and the next visit lands on the sign-in page. Reopening before the timeout cancels the timer; changing the setting mid-cycle usually has no effect until the next sign-in, because the browser still holds the old value.

**Several windows are open — whose countdown wins?**

Windows in the same browser, same account and same token share one countdown; when any window triggers a keepalive the others sync to the new state. Different browsers, private windows or fresh tokens after re-login count independently.

**Garbled Chinese text in the console?**

The file or terminal is not using UTF-8. Save and view everything as UTF-8.

For anything else, see [chapter 10 of the full manual](docs/manual.md#十常见问题).

## Repository layout

```text
ops-integrated-admin-console/
├── backend/                 Go backend
│   ├── main.go              Entry point, command-line flags and version info
│   ├── internal/
│   │   ├── runtime/         Runtime orchestration: config, database, HTTP handlers, async jobs, auth and session management
│   │   ├── buildinfo/       Build info variables injected by CI via -ldflags -X on release
│   │   └── project/         Project adapters: AD / legacy print / new print (CPMS) / VPN sign-in and operations
│   ├── db/                  SQLite database file (generated at runtime)
│   ├── data/                AD bulk templates and uploaded files
│   ├── .env.example         Environment variable template
│   └── go.mod / go.sum
├── docs/                    Full manual
├── frontend/                Vue 3 console
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── eslint.config.js     ESLint 9 flat config
│   ├── .prettierrc          Prettier config
│   ├── public/              Static assets
│   └── src/
│       ├── api/             Per-module API clients
│       ├── components/      Shared components
│       ├── config/          Project configs (AD / legacy print / new print / VPN)
│       ├── layout/          Layout
│       ├── router/          Route definitions
│       ├── stores/          Pinia stores (persisted)
│       ├── styles/          Global styles and themes
│       ├── utils/           Request wrapper, crypto, WebSocket and other utilities
│       ├── views/           Pages (sign-in/register, project credentials, the three projects, audit log, ...)
│       ├── App.vue
│       └── main.ts
├── LICENSE
├── README.md                Simplified Chinese (this repo's primary doc)
├── README.en.md             English
└── docs/manual.md           Full manual (complete API list, Nginx/HTTPS examples, troubleshooting)
```

## Documentation

| Start here | Then read |
| --- | --- |
| [Quick start](#quick-start) | Run the backend and frontend locally, register the first admin |
| [Deployment](#deployment) | Building from source, environment variables and the Nginx reverse proxy |
| [Sessions and security](#sessions-and-security) | Credential encryption, session reuse, keepalive and timeout |
| [Full manual](docs/manual.md) | Complete API parameters, full Nginx/HTTPS examples, systemd and troubleshooting |
| [简体中文 README](README.md) | The same content, in Chinese |

## Releases

| Version | Date | Changelog |
| --- | --- | --- |
| v1.2.1 | 2026-12-31 | [verchanglog/v1.2.1.md](verchanglog/v1.2.1.md) |
| v1.2.0 | 2026-12-18 | [verchanglog/v1.2.0.md](verchanglog/v1.2.0.md) |
| v1.1.3 | 2026-09-28 | [verchanglog/v1.1.3.md](verchanglog/v1.1.3.md) |
| v1.1.2 | 2026-09-28 | [verchanglog/v1.1.2.md](verchanglog/v1.1.2.md) |
| v1.1.1 | 2026-09-24 | [verchanglog/v1.1.1.md](verchanglog/v1.1.1.md) |
| v1.1.0 | 2026-09-21 | [verchanglog/v1.1.0.md](verchanglog/v1.1.0.md) |
| v1.0.0 | 2026-09-20 | [verchanglog/v1.0.0.md](verchanglog/v1.0.0.md) |

## Acknowledgements

Thanks to these open-source projects and communities:

- mars-admin — frontend base template reference
- [Naive UI](https://www.naiveui.com/) — Vue 3 component library
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) — pure-Go SQLite driver
- [excelize](https://github.com/qax-os/excelize) — Excel file reader/writer
- [ITOPS](https://github.com/openitsystem/itops) — AD management reference (modified)

Also thanks to the original `AD_Tool`, `Print_Tool` and `VPN_Tool` utilities used as migration references.

## License

This project is released under the [MIT License](LICENSE) — free to use, copy, modify, merge, publish, distribute, sublicense and sell, provided the copyright and permission notices are retained in all copies or substantial portions.

## Contact

- **Email**: 416685476@qq.com
- **GitHub Issues**: [zyx3721/ops-integrated-admin-console/issues](https://github.com/zyx3721/ops-integrated-admin-console/issues)
- **Project home**: [github.com/zyx3721/ops-integrated-admin-console](https://github.com/zyx3721/ops-integrated-admin-console)

---

**⭐ If this project helps you, a Star is appreciated!**
