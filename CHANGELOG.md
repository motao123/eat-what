# 更新日志

## v0.7.0 (2026-06-08)

### 安全加固

- **启动配置校验** — 启动时拒绝默认 `APP_PASSWORD`、`ADMIN_PASSWORD` 和过短/默认 `JWT_SECRET`；本地开发如需临时默认值，必须显式设置 `ALLOW_INSECURE_DEFAULTS=true`，生产环境始终禁止弱默认配置
- **CORS 白名单** — 生产环境必须配置明确的 `ALLOWED_ORIGINS`，禁止使用 `*`
- **App 认证升级** — `/api/app/login` 登录成功后返回 App JWT；受保护应用接口不再接受原始 `APP_PASSWORD`，仅接受 Bearer JWT 或 `X-App-Token` 中的 JWT
- **登录限流** — 应用端登录、管理端登录和 App Token 校验增加失败限流，降低暴力尝试风险
- **恒定时间比较** — App/Admin 密码校验改为恒定时间比较，降低时序侧信道风险
- **上传安全校验** — 图片上传增加扩展名、Content-Type、真实内容 MIME 嗅探和扩展名/内容一致性校验，仅允许 JPG/PNG/WebP
- **路径边界防护** — 静态资源 fallback 增加路径边界校验，避免越界读取
- **目录权限收紧** — 数据库目录和上传备份目录权限收紧为 `0700`

### 前端安全与体验

- **凭证内存化** — 前端 App/Admin Token 改为内存保存，不再写入 `localStorage` 或 `sessionStorage`
- **管理路由同步保护** — Admin 布局改为同步鉴权跳转，避免未登录状态短暂渲染后台界面
- **安全 URL 白名单** — 图片 URL 仅允许 `/uploads/` 或 HTTPS 图片地址，视频外链仅允许 HTTPS
- **上传前置校验** — 前端上传前校验图片类型和大小，并限制文件选择类型
- **路由懒加载分包** — 页面级 `React.lazy`/`Suspense` 分包，消除 Vite 大 chunk 警告

### 测试与质量

- 新增/补齐后端配置、认证中间件、登录、菜品接口、推荐服务、上传安全测试
- 新增前端 Vitest/jsdom 测试配置与工具函数测试
- 修复 React Hooks 依赖警告，前端 lint 无错误无警告
- 验证命令全部通过：`go test ./...`、`npm run lint`、`npm run test`、`npm run build`

---

## v0.6.0 (2026-06-05)

### 新增

- **上传图片自动压缩** — 手机上传的 PNG 截图/照片自动备份原图到 `uploads_backup/`，然后 EXIF 方向修正 + 缩放 + 转 JPG（quality=85），体积减少 70-90%
- **`internal/imaging` 包** — Go 图片处理核心（AutoOrientation + Lanczos 缩放 + 白底合成 + JPG 编码），依赖 `github.com/disintegration/imaging`
- **上传错误具体提示** — 前端上传失败时展示后端返回的具体原因（如"图片大小不能超过5MB"），替代通用"上传失败"文案
- **`getUploadErrorMessage`** — `api/client.ts` 新增工具函数，从 axios error 中提取后端 `message` 字段

### 优化

- **上传大小限制可配置** — `MAX_UPLOAD_SIZE_MB` 环境变量（默认 5MB），不再硬编码
- **Gin Multipart 内存限制** — `r.MaxMultipartMemory` 按上传大小配置动态设置，确保大文件请求到达 handler 校验
- **错误提示动态化** — 大小超限提示改为 `fmt.Sprintf("图片大小不能超过%dMB", maxMB)`，跟随配置值

### 新增环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `BACKUP_DIR` | `uploads_backup` | 上传原图备份目录 |
| `MAX_UPLOAD_SIZE_MB` | `5` | 上传大小上限 MB |
| `COMPRESS_MAX_DIM` | `1200` | 压缩最大宽高 px |
| `JPEG_QUALITY` | `85` | JPG 压缩质量 |

---

## v0.5.0 (2026-06-05)

### 新增

- **明日菜单偏好推荐** — `/pick/tomorrow` 接口，支持快速/清淡/辣/收藏/均衡偏好过滤 + 评分排序
- **应用名称自定义** — `/app-info` 接口，管理后台设置页可自定义应用显示名称
- **菜品图片字段** — RecipeSpec 新增 Image 字段，所有菜谱配置图片路径
- **imgtool 图片工具** — `backend/imgtool.exe`，支持白边去除（泛洪填充变透明）、自动裁剪、多尺寸图标生成（32/64/128/180/256/512）
- **语录管理页面** — 管理后台新增语录 CRUD 页面
- **记录管理页面** — 管理后台新增用餐记录查看页面
- **PWA 支持** — 新增 `manifest.json` 和多尺寸应用图标
- **成就解锁动画** — 前端成就解锁时显示 Overlay 动效
- **PageHeader 通用组件** — 子页面标题栏组件
- **成就进度展示** — 成就页显示进度条、解锁时间、自动/手动标签

### 优化

- **数据库性能** — SQLite WAL 模式 + 复合索引优化（pick/record/shopping）
- **成就系统防抖** — 批量处理成就检测，GROUP BY 统计事件
- **Dashboard 增强** — 分类分布、热门菜品、周趋势、难度分布统计
- **菜品管理** — 支持搜索、筛选、分页、批量启禁用/删除/改分类
- **菜品编辑重构** — 分区布局，多图上传、标签、排序权重
- **菜品详情** — 记录统计、多图画廊展示
- **History 页面** — 增强菜品图片/emoji 显示
- **Settings 重构** — Toggle/SettingRow 通用组件
- **Tomorrow 页面重构** — 偏好选择、目标道数、换菜/替换单道
- **应用图标更新** — 新版图标，旧图清理
- **记录接口** — 返回菜品图片 URL 和 emoji

### 修复

- `dayRatingApi.create` mood 字段改为可选

### 其他

- 新增 `.env` 加载支持
- 新增 `.gitignore`，排除构建产物和数据库
- 新增 Python 图片工具脚本（批量生成、压缩、格式转换）
- 新增 `pyproject.toml` 管理脚本依赖
- 新增 Windows/Linux 构建脚本

---

## v0.4.0 (2026-06-02)

### 新增

- **自动成就系统** — 80+ 成就按用餐/心情/推荐/照片/收藏/购物等维度自动解锁
- **AchievementEvent 模型** — 记录推荐/盲盒/周计划等事件触发
- **购物清单分类优化** — 精确词条匹配优先 + 关键词兜底，新增配料/其他分类
- **成就目录** — 从 database seed 迁移至独立包统一管理

---

## v0.3.0

### 新增

- 初始功能：智能推荐、食谱管理、周计划、购物清单、用餐记录、照片墙、管理后台

---

## v0.1.0

- 项目上传，基础框架搭建
