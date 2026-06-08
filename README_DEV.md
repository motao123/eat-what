# NiniMenu 开发指南

## 环境要求

- Go 1.25+
- Node.js 20+
- Python 3.10+（图片工具脚本）
- uv（Python 包管理）

## 后端开发

首次启动前需要准备安全配置。开发时可以先在当前终端设置环境变量：

```bash
# Linux/macOS
export APP_PASSWORD=dev-app-password
export ADMIN_PASSWORD=dev-admin-password
export JWT_SECRET=dev-jwt-secret-at-least-32-characters
export ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

```bat
REM Windows CMD
set APP_PASSWORD=dev-app-password
set ADMIN_PASSWORD=dev-admin-password
set JWT_SECRET=dev-jwt-secret-at-least-32-characters
set ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173
```

如确实只是本地临时开发，也可以显式允许弱默认值：

```bash
export ALLOW_INSECURE_DEFAULTS=true
```

```bat
set ALLOW_INSECURE_DEFAULTS=true
```

> `ALLOW_INSECURE_DEFAULTS=true` 仅用于非生产环境。生产环境必须设置非默认密码和至少 32 位的 `JWT_SECRET`。
> `.env` / `env.bak` 会从程序可执行文件所在目录加载；使用 `go run` 时建议直接通过终端环境变量传入。

启动后端：

```bash
cd backend
go run cmd/server/main.go
```

默认运行在 `http://localhost:8080`。

## 前端开发

```bash
cd frontend
npm install
npm run dev
```

Vite 开发服务器默认 `http://localhost:5173`，自动代理 API 到后端。

## 质量检查

提交或发布前建议运行完整验证：

```bash
# 后端测试
go -C backend test ./...

# 前端 lint、测试和生产构建
npm --prefix frontend run lint
npm --prefix frontend run test
npm --prefix frontend run build
```

前端构建产物会在发布脚本中复制到 `backend/static/`，由 Go 后端统一托管。

## 构建发布

发布包采用单二进制部署模型：前端先构建到 `frontend/dist`，再复制到后端 `static/`，最终由 Go 后端统一提供前端页面和 API。

### Windows

```bat
build_windows.bat
```

输出到 `dist-win/`，运行 `dist-win\ninimenu.exe`。首次运行前请在 `dist-win/` 中准备 `.env` 或 `env.bak`。

### Linux

```bat
build_linux.bat
```

输出 `ninimenu-linux-amd64.tar.gz`，部署：

```bash
sudo mkdir -p /opt/ninimenu
sudo tar -xzf ninimenu-linux-amd64.tar.gz -C /opt/ninimenu
sudo chmod +x /opt/ninimenu/ninimenu
cd /opt/ninimenu
./ninimenu
```

首次运行前请在 `/opt/ninimenu/` 中准备 `.env` 或 `env.bak`。

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 服务端口 |
| `APP_ENV` | `development` | 运行环境，生产环境建议设置为 `production` |
| `GIN_MODE` | `development` | Gin 运行模式，生产环境建议设置为 `release` |
| `ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | CORS 白名单；生产环境必须配置明确域名，不能使用 `*` |
| `APP_PASSWORD` | 无安全默认值 | 应用端登录密码，必须设置为非默认值 |
| `ADMIN_PASSWORD` | 无安全默认值 | 管理后台密码，必须设置为非默认值 |
| `JWT_SECRET` | 无安全默认值 | JWT 签名密钥，必须非默认且长度至少 32 位 |
| `JWT_EXPIRE` | `24h` | Token 过期时间 |
| `ALLOW_INSECURE_DEFAULTS` | 空 | 仅非生产本地开发可设为 `true`，允许临时使用默认弱配置 |
| `DB_PATH` | `data/ninimenu.db` | 数据库路径 |
| `UPLOAD_DIR` | `uploads` | 上传目录（压缩后的图片） |
| `BACKUP_DIR` | `uploads_backup` | 上传原图备份目录 |
| `MAX_UPLOAD_SIZE_MB` | `5` | 上传文件大小上限（MB） |
| `COMPRESS_MAX_DIM` | `1200` | 图片压缩最大宽高（px） |
| `JPEG_QUALITY` | `85` | JPG 压缩质量（1-100） |
| `REPEAT_DAYS` | `3` | 推荐去重天数 |

配置文件可写入程序运行目录的 `.env` 或 `env.bak`。构建脚本只会把项目根目录的 `env.bak` 复制到发布目录；如存在 `.env`，脚本只提示但不会自动打包，避免把真实密码误打进发布包。生产环境建议在服务器上单独维护 `.env`。

## 上传图片压缩机制

手机上传的截图和照片通常是体积很大的 PNG 格式。系统在上传时自动处理：

1. **原图备份** — 原始文件保存到 `BACKUP_DIR`（默认 `uploads_backup/YYYY/MM/DD/`）
2. **压缩转换** — EXIF 方向修正 + 缩放（不超过 `COMPRESS_MAX_DIM`）+ 转 JPG（`JPEG_QUALITY` 质量）
3. **返回压缩 URL** — 前端拿到的是压缩后的 JPG 路径
4. **容错回退** — 如果压缩失败，自动使用原图

PNG 截图转 JPG quality=85 通常减少 70-90% 体积，视觉几乎无损。

相关代码：
- 压缩核心：`backend/internal/imaging/compress.go`
- 上传处理：`backend/internal/handlers/upload.go`
- 配置项：`backend/internal/config/config.go`

上传失败时前端会展示后端返回的具体错误信息（如"图片大小不能超过5MB"），而非通用提示。

## 图片工具脚本

脚本依赖 `openai` 和 `pillow`，安装：

```bash
uv sync
```

### 单张生成

```bash
uv run python scripts/generate_dish_image.py --prompt "菜品为番茄炒蛋 将宽高比设为 1:1" --output tomato_egg.png
```

### 批量生成

编辑 `dish_images.txt`，格式为 `菜品名 输出路径`，然后：

```bash
uv run python scripts/generate_dish_images_batch.py --input dish_images.txt --output-root output
```

支持 `--submit-only`（仅提交请求）和 `--recover-history`（从历史记录下载）模式。

### 图片压缩（离线批量处理）

```bash
uv run python scripts/compress_upload_images.py --input-dir output/uploads --auto-quality
```

> 这是离线批量脚本，用于压缩预生成的菜品图片。运行时上传压缩由 Go 后端自动完成。

## Go 图片处理依赖

| 包 | 用途 |
|----|------|
| `github.com/disintegration/imaging` | 图片缩放、EXIF 方向修正、Lanczos 重采样 |
| `golang.org/x/image/webp` | WebP 格式解码（间接依赖，用于上传兼容） |
| `image/jpeg`（标准库） | JPG 编码 |
| `image/draw`（标准库） | 透明图层合成白底 |

## 项目结构

```
NiniMenu/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   ├── server/main.go      # 服务入口
│   │   └── imgtool/main.go     # 图片处理工具源码（白边去除 & 多尺寸图标生成）
│   ├── internal/
│   │   ├── config/             # 环境变量配置
│   │   ├── database/           # 数据库初始化 & 种子数据
│   │   ├── handlers/           # HTTP 处理器
│   │   ├── imaging/            # 图片压缩处理（EXIF 修正 + 缩放 + JPG 编码）
│   │   ├── middleware/         # CORS, JWT, 日志中间件
│   │   ├── models/             # 数据模型
│   │   ├── routes/             # 路由注册
│   │   ├── services/           # 业务逻辑（推荐算法, 成就引擎, 周计划）
│   │   ├── dishes/             # 菜品种子数据包
│   │   ├── achievements/       # 成就目录
│   │   └── utils/              # 工具函数
│   ├── imgtool.exe             # 图片白边去除 & 多尺寸图标生成工具
│   ├── data/                   # SQLite 数据库
│   ├── uploads/                # 用户上传图片（压缩后的 JPG）
│   ├── uploads_backup/         # 用户上传原图备份
│   └── static/                 # 前端构建产物
├── frontend/                   # React 前端
│   ├── src/
│   │   ├── pages/              # 页面组件
│   │   ├── components/         # 通用组件
│   │   ├── layouts/            # 布局组件
│   │   ├── store/              # Zustand 状态
│   │   ├── types/              # TypeScript 类型
│   │   └── api/                # API 封装（含上传错误信息提取）
│   └── public/                 # 静态资源 & PWA 图标
├── scripts/                    # Python 图片工具脚本
├── build_windows.bat           # Windows 构建脚本
├── build_linux.bat             # Linux 构建脚本
├── pyproject.toml              # Python 脚本依赖
└── .env                        # 本地环境变量
```

## API 概览

### 公开接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/app/login` | 应用端密码登录 |
| POST | `/api/admin/login` | 管理端密码登录 |
| GET | `/api/app-info` | 应用信息（名称等） |

### 应用接口（需 App JWT 或 Admin JWT）

受保护应用接口不再接受原始 `APP_PASSWORD`。调用流程：

1. 先调用 `POST /api/app/login`，请求体为 `{"password":"应用密码"}`。
2. 从响应 `data.token` 取得 App JWT。
3. 后续请求使用以下任一方式携带 token：

```http
Authorization: Bearer <app_token>
```

或：

```http
X-App-Token: <app_token>
```

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/dishes` | 菜品列表 |
| GET | `/api/dishes/:id` | 菜品详情 |
| GET | `/api/dishes/:id/records` | 菜品用餐记录 |
| GET/POST/PUT/DELETE | `/api/records` | 用餐记录 CRUD |
| POST | `/api/records/batch` | 批量创建记录 |
| GET/POST | `/api/favorites/:dishId` | 收藏/取消收藏 |
| POST | `/api/pick/lunch\|dinner\|mood\|tomorrow\|blind-box` | 各类推荐 |
| GET/POST | `/api/day-rating` | 每日评价 |
| GET | `/api/photo-wall` | 照片墙 |
| GET/POST | `/api/shopping-list` | 购物清单 |
| GET | `/api/week-plan` | 周计划 |
| GET | `/api/achievements` | 成就列表 |
| GET | `/api/stats` | 统计数据 |

### 管理接口（需 JWT）

| 方法 | 路径 | 说明 |
|------|------|------|
| CRUD | `/api/dishes` | 菜品管理 |
| POST | `/api/dishes/batch-*` | 批量操作 |
| POST | `/api/upload/image` | 图片上传（自动备份+压缩） |
| DELETE | `/api/upload/image` | 图片删除 |
| CRUD | `/api/quotes` | 语录管理 |
| CRUD | `/api/achievements` | 成就管理 |
| PUT | `/api/settings` | 系统设置 |
| GET | `/api/admin/dashboard` | 仪表盘 |
