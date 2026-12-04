# 千盈助播 (fn_qyzb)

[![版本](https://img.shields.io/badge/version-1.0.14-2f81f7.svg)](https://github.com/Contribuv/fn_qyzb/releases)
[![平台](https://img.shields.io/badge/platform-fnOS%20%7C%20Linux-0ea5e9.svg)](https://www.fnnas.com/)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8.svg?logo=go&logoColor=white)](https://go.dev/)
[![架构](https://img.shields.io/badge/arch-x86__64%20%7C%20ARM64-f59e0b.svg)](#支持平台)
[![许可证](https://img.shields.io/badge/license-MIT-22c55e.svg)](https://github.com/Contribuv/fn_qyzb/blob/master/LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/Contribuv/fn_qyzb?logo=github&label=stars)](https://github.com/Contribuv/fn_qyzb)

Go + SQLite + WebSocket 房产直播助播提词系统。高性能原生二进制，多房间实时消息同步，支持桌面端提词器和 Web 端访问。

## 功能特性

### 核心功能
- **多房间实时助播提词**：支持多个助播室，主持人与助理实时消息同步
- **WebSocket 实时通信**：基于 gorilla/websocket 的低延迟消息推送
- **桌面提词器**：Windows 客户端，字体大小、透明度自由调节，窗口置顶
- **多用户体系**：管理员后台管理用户和房间
- **内置反向代理**：一键配置 HTTPS 公网访问，支持域名证书自动加载

### 管理后台
- 房间管理：创建、编辑、删除助播室
- 用户管理：用户增删改查，权限控制
- 系统设置：应用名称、版权信息配置
- API 管理：接口密钥配置

### 部署特性
- 飞牛 NAS 一键安装包（FPK 格式）
- 安装时设置管理员账号和监听端口
- 数据统一存放于 data/ 子目录
- 卸载可选保留/删除数据库
- 零外部依赖，Go 原生二进制
- 支持 x86_64 / ARM64 双架构

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.26 + Gin + GORM |
| 数据库 | SQLite (modernc.org/sqlite 纯 Go 驱动) |
| 实时通信 | gorilla/websocket |
| 前端 | 原生 HTML + CSS + JavaScript（服务端渲染） |
| 桌面端 | Python + PyQt5 |
| 反向代理 | Go 原生 net/http + TLS |
| 打包 | fnpack (FPK 格式) |

## 项目结构

```
fn_qyzb/
├── server-src/              # 服务端源码
│   ├── cmd/server/          # 主程序入口
│   ├── internal/
│   │   ├── handlers/        # HTTP 处理器
│   │   ├── middleware/      # 中间件
│   │   ├── models/          # 数据模型
│   │   ├── rproxy/          # 反向代理（进程内包）
│   │   ├── services/        # 业务逻辑层
│   │   ├── utils/           # 工具类（rproxy 管理、证书管理等）
│   │   └── websocket/       # WebSocket 核心逻辑
│   ├── templates/           # HTML 模板
│   ├── static/              # 静态资源
│   │   ├── css/
│   │   └── js/
│   └── assets.go            # 静态资源嵌入
├── desk_zb/                 # 桌面端提词器（独立项目）
│   └── main.py              # PyQt5 桌面客户端
├── package/                 # FPK 打包目录
│   ├── app/
│   │   ├── server/          # 服务端二进制（已内置反代）
│   │   └── ui/              # UI 资源
│   ├── cmd/                 # 安装/卸载脚本
│   ├── config/              # 配置文件
│   └── wizard/              # 安装向导
├── .github/workflows/       # GitHub Actions CI
└── manifest                 # 飞牛应用清单
```

## 快速开始

### 飞牛 NAS 安装
1. 下载 `fn_qyzb.fpk` 安装包
2. 在飞牛管理后台上传并安装
3. 按照向导设置管理员账号和端口
4. 访问 `http://NAS_IP:3008/admin` 进入管理后台

### 本地开发

#### 服务端
```bash
cd server-src
go run cmd/server/main.go
```

#### 桌面提词器
```bash
cd desk_zb
pip install -r requirements.txt
python main.py
```

### 编译打包

#### 服务端二进制（内置反代，单二进制）
```bash
cd server-src
# Linux amd64
GOOS=linux GOARCH=amd64 go build -o fn_qyzb-server-amd64 ./cmd/server/
# Linux arm64
GOOS=linux GOARCH=arm64 go build -o fn_qyzb-server-arm64 ./cmd/server/
```

#### FPK 安装包
```bash
fnpack build -d package
```

## 主要模块说明

### WebSocket 消息系统
- `hub.go`：连接集线器，管理所有客户端连接
- `client.go`：客户端连接封装，处理消息收发
- 支持消息广播、在线用户统计、房间隔离

### 反向代理 (rproxy)
- 独立 Go 程序，通过 HTTP API 控制启停
- 支持 TLS 证书热重载
- 实时日志输出
- 自动状态恢复（重启后探测已有进程）

### 桌面提词器
- 半透明置顶窗口，直播不遮挡
- 字号 12-60 可调
- 透明度 30%-100% 可调
- WebSocket 实时接收消息
- 支持多房间切换

## API 接口

### 公共接口
- `GET /api/public/settings` - 获取公共设置
- `GET /api/rooms` - 获取房间列表

### 用户接口
- `POST /room/login` - 房间登录
- `POST /room/register` - 用户注册
- `GET /api/user/info` - 获取用户信息
- `GET /api/room/:id/latest-messages` - 获取历史消息
- `GET /ws/chat` - WebSocket 连接

### 管理后台
- `POST /admin/login` - 管理员登录
- `GET /admin/rooms` - 房间管理
- `GET /admin/users` - 用户管理
- `GET /admin/settings` - 系统设置

### 网关（反向代理）
- `GET /gateway/` - 网关配置页面
- `GET /gateway/api/status` - 获取反代状态
- `POST /gateway/api/start` - 启动反向代理
- `POST /gateway/api/stop` - 停止反向代理
- `GET /gateway/api/logs` - 获取实时日志
- `GET /gateway/api/certs` - 获取可用证书

## 配置说明

### 环境变量
- `APP_PORT`：服务监听端口（默认 3008）
- `DATA_DIR`：数据目录
- `GATEWAY_PREFIX`：网关路径前缀
- `UPLOAD_DIR`：上传文件目录

### 反向代理配置
存储于 `data/rproxy-config.json`，包含域名、端口、证书路径、API 端口等信息。

## 支持平台

- Linux amd64 (x86_64)
- Linux arm64 (aarch64)
- Windows（桌面提词器）

## 许可证

MIT License

## 维护者

- 豪子 - [GitHub](https://github.com/Contribuv)

## 版本日志

### v1.0.14 (2026-12-04) <sub>最新</sub>

继续收敛视觉风格，让图标和网关页更接近飞牛官方应用的自然质感。

- 更新：应用图标改为超椭圆底板 + 内侧白色细边线，投影更轻，形状与边线向飞牛官方图标看齐
- 优化：网关页面去掉渐变光晕、卡片阴影与胶囊徽章，改为纯色平面布局与分割线信息列表
- 优化：运行状态页改用系统设置式列表展示，主题切换从导航项移到侧栏底部与版本号并排
- 优化：按钮去掉发光与按压缩放，圆角统一为 6px，文案同步精简

### v1.0.13 (2026-12-04)

全新应用图标，向飞牛官方应用的简洁风格看齐。

- 更新：重绘应用图标，采用飞牛蓝渐变底 + 白色提词卡片，整体更干净现代
- 优化：去掉旧图标的玻璃高光、厚重投影和画笔元素，小尺寸下依然清晰
- 同步：桌面图标、登录页 Logo、favicon 全部替换为新图标
- 修复：favicon 改为多尺寸 ICO（16/32/48/64/128/256），标签页与书签显示更清晰

<details>
<summary><b>历史版本日志</b>（点击展开）</summary>

### v1.0.12 (2026-12-04)

网关页面全面重构，表单交互与主题适配同步升级。

- 重构：网关（反向代理）页面采用全新侧栏 + 卡片式布局，信息层级更清晰，右侧内容不再高于左侧
- 新增：移动端底部固定 Tab 栏与「更多」抽屉（实时日志 / 帮助说明 / 切换主题 / 版本），适配刘海屏安全区
- 新增：自定义下拉框、数字步进输入、确认弹窗、Toast 提示，全面替换原生表单组件
- 修复：飞牛系统证书读取失败（证书为 `root:www-data` `0660`，应用加入 `www-data` 组）
- 修复：主题自适应改为跟随飞牛 fnOS 官方主题（`os-theme-mode`），深浅色切换实时同步
- 修复：页面版本号与 manifest 自动同步，静态资源缓存版本号统一跟随版本号
- 优化：日志框适配浅色主题（浅底深字），端口状态标签与输入框等高
- 优化：移除侧栏冗余品牌元素与微信反馈入口，意见反馈改为外链直达

### v1.0.11 (2026-08-28)
- 修复：发送多张图片后聊天区未自动滚动到底的问题（图片加载完成后再次滚动）
- 修复：暗色主题下移动端登录页标题「千盈助播」文字颜色异常（深底深字不可见）
- 优化：静态资源缓存版本号改为自动跟随版本号，升级时无需再逐个模板修改
- 优化：主题切换按钮尺寸加大，前台/后台点击命中区域更准确

### v1.0.10 (2026-08-27)
- 更新：全新应用图标（3D 玻璃质感、连续曲率圆角、透明背景、高光学细节），全端统一 1024×1024 尺寸
- 更新：favicon、桌面图标等全部采用最新 logo

### v1.0.9 (2026-08-26)
- 改版：网关（反向代理）页面 PC + 移动端全新设计
- 新增：PC 端 macOS 风格侧边栏，深浅色主题自动跟随系统并可手动切换
- 新增：移动端底部固定 Tab 栏 + 「更多」抽屉（实时日志 / 帮助说明 / 切换主题 / 版本）
- 修复：暗色主题下聊天输入框聚焦时仍为白底的问题

### v1.0.8 (2026-08-25)
- 新增：聊天室图片消息功能（Web 端上传 + 桌面端提图窗口）
- 新增：Web 端单次上传最多 10 张图片，支持 jpg/jpeg/png/gif/webp，单张上限 5MB
- 新增：Web 端图片消息以网格布局展示，支持点击查看大图
- 新增：桌面端收到图片消息后在主显示器居中弹出独立提图窗口（标题：千盈助播系统-提图窗口）
- 新增：提图窗口置顶显示，支持多图左右翻页、放大缩小（按钮/滚轮/键盘）、双击重置
- 新增：图片全部下载并解码完成后才弹出窗口，避免逐张加载闪烁
- 优化：登出/切换房间时自动关闭提图窗口并清理下载线程
- 优化：历史图片消息不再触发弹窗，仅实时新图片触发

### v1.0.7 (2026-07-18)
- 修复：系统重启后残留 socket 文件导致 status() 误判应用在运行，飞牛系统不调用 start()
- 修复：start() 启动前不清理残留 socket 文件
- 优化：status() 移除 socket 文件存在性检查，仅检查 PID 和 TCP 端口

### v1.0.6 (2026-07-18)
- 修复：系统重启后统一网关不可用（/var 目录被清空导致 socket 创建失败）
- 优化：移除不可靠的符号链接方案，改为多路径 socket 创建
- 优化：Go 程序增加默认 socket 路径，不依赖环境变量
- 优化：socket 目录创建失败时打印详细错误信息便于排查

### v1.0.5 (2026-07-14)
- 新增：网关页面访问限制，仅允许统一网关路径访问
- 修复：TCP 端口直连时前缀传递问题（通过 X-Gateway-Prefix 头）
- 修复：manifest 描述去除技术术语，改为更易懂的介绍

### v1.0.4 (2026-07-14)
- 新增：网关页面采用 macOS 风格 UI（侧边栏导航、亮色/暗色主题切换）
- 新增：反向代理配置、运行状态、实时日志单独 Tab 展示
- 新增：运行状态显示作者信息（联系反馈 微信：CQGGTF）
- 新增：证书获取规则优化（排除 fnOS 内置和 fnos.net 动态域名证书）
- 修复：HTTPS 默认端口改为 5558
- 修复：证书 API 返回格式与参考项目一致（包含 sans、expired、expires 等字段）
- 修复：微信 ID 点击可复制功能

### v1.0.3 (2026-07-09)
- 修复：同一端口同时支持 HTTP 和 HTTPS，HTTP 自动 301 跳转到 HTTPS
- 修复：并发请求下网关前缀互相覆盖导致 CSS/JS 路径错误（goroutine ID 隔离）
- 修复：反向代理 gzip 压缩数据可能损坏（复制独立副本）
- 修复：移动端 CSS/JS 偶发加载失败（增加 Cache-Control 头）
- 修复：反代重启后不会自动恢复（配置持久化 + 自动重启）

### v1.0.2 (2026-07-09)
- 修复：网关 404（socket 路径不一致，ARM 架构）
- 修复：登录按钮变形（admin.css 全局覆盖 .btn 样式）
- 修复：网关页面限制内网访问（去除 RequireLocalNetwork）
- 修复：安装向导密码不生效（initDefaultAdmin 每次启动对比更新）
- 修复：卸载向导"删除数据"不执行（uninstall_callback 补充删除逻辑）
- 修复：端口直连/反代访问强制 301 到 /app/fn_qyzb（区分 TCP/Unix Socket 来源）
- 新增：网关页面显示内网地址+端口超链接
- 新增：Session Secret 持久化（避免重启后 Cookie 失效）

### v1.0.1 (2026-07-08)
- 修复：统一网关 404（重定向路径缺少前缀）
- 修复：模板路径硬编码导致网关模式下 CSS/JS/链接 404
- 修复：模板嵌套 {{.ID}} 语法错误导致 500
- 修复：头像/WebSocket 路径在网关模式下 404
- 新增：GitHub Actions 工作流自动编译二进制

### v1.0.0 (2026-07-07)
- Go 重构版本，原生二进制高性能
- SQLite 本地数据库，零外部依赖
- 内置反向代理，支持公网域名 HTTPS 访问
- 支持 x86_64 / ARM64 双架构
- 飞牛 NAS FPK 安装包

</details>
