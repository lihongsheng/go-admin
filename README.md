# go-admin

[界面规范与抽屉用法](docs/UI.md) · [项目开发规范](AGENTS.md)

基于 **Go + Gin + GORM** 与 **Vue + Element-UI** 的插件化后台管理系统。

特性：
- 启动期自动检测 DB 连通性 → 未配置 / 未安装 时进入 **在线安装向导**（`/install/*`）
- 安装向导支持 **MySQL / PostgreSQL / SQLite**，一键 AutoMigrate + 种子数据
- 用户 / 角色 / 菜单 / API 四件套，菜单树驱动前端 **动态路由**，按钮级 `v-permission`
- 插件机制：放一个目录到 `server/plugin/<name>` 即可注入 Model、菜单、API、路由，
  插件 Model 会自动参与首次安装与日常迁移；前端同步在 `web/src/plugin/<name>` 提供视图

## 目录结构

```
server/   Go 后端
  cmd/server         启动入口
  config             config.yaml + 加载/写回
  core/installer     【关键】DB 检测 + 在线初始化
  api/v1/install     /install 路由实现
  api/v1/base        登录 / 当前用户 / 当前菜单
  api/v1/system      用户/角色/菜单/API 增删改查
  initialize         路由/日志/DB/插件 初始化
  middleware         InstallGuard / JWT / Cors / RequestLog
  model/system       核心 Model
  plugin/<name>      插件包（init 内调用 plugin.Register）
web/      Vue 前端
  src/views/install  三步安装向导
  src/views/system   系统管理页面
  src/plugin         插件入口和插件视图
```

新增或编辑菜单时，组件选择器会列出 `web/src/views` 和 `web/src/plugin/<插件名>/view` 下的 Vue 文件。
例如，`views/system/user/index.vue` 保存为 `system/user/index`，
`plugin/mch/view/index.vue` 保存为 `plugin/mch/view/index`。已有菜单无需修改。

## 运行

```bash
# 后端
cd server
go mod tidy
go run ./cmd/server -c config/config.yaml

# 前端
cd web
npm i
npm run dev          # 默认将 /api/ 与 /private/v1/ 代理到 http://127.0.0.1:8989
```

首次访问 `http://127.0.0.1:5173` 会自动跳到 `/install` 完成数据库与管理员初始化。

## 接口鉴权

所有需要登录的接口以 `/private/v1/` 开头，客户端发送 `Authorization: Bearer <token>`。下表为后端路径。

| 路径 | 用途 | 校验 |
| --- | --- | --- |
| `/api/v1/base/captcha`、`/api/v1/base/login` | 验证码、登录 | 已安装，免登录 |
| `/private/v1/base/*` | 当前用户、个人菜单、登出、上传、系统类型 | JWT |
| `/private/v1/system/*` | 用户、角色、菜单、商户 | JWT 和 Casbin |
| `/private/v1/plugin/list`、`/private/v1/plugin/<插件名>/*` | 插件列表和插件业务 | JWT 和 Casbin |

升级时同时部署前后端。Vite 和 Nginx 原样转发 `/private/v1/`，前端使用的 `/api/` 代理前缀仍按原方式转发公开请求。第三方客户端需要切换旧鉴权地址，例如将 `/api/plugin/example/v1/note/list` 改为 `/private/v1/plugin/example/note/list`。插件通过 `RegisterRoute(g *gin.RouterGroup)` 注册相对路径。

服务启动或接入已有库时，在加载 Casbin 策略前自动迁移菜单和角色权限路径。迁移保留原角色、请求方法和路径参数，支持重复启动。升级前请备份数据库。旧鉴权路径不再注册。

## 在线初始化状态机

```
读 config.yaml ─► driver 为空 ──────────────► 安装向导
                │
                └► 尝试连接 ─► 失败 ────────► 安装向导
                            └► 成功
                                 │
                            sys_installs 表无记录 ──► 安装向导
                            sys_installs 表有记录 ──► 正常启动
```

测试连接成功后，点击「下一步」。修改连接信息后需要重新测试。

使用项目自带的 Docker Compose 时，主机填 `127.0.0.1`，端口填 `3306`，数据库填 `go_admin`。数据库用户 `root` 的初始密码取自 `docker-compose.yml` 中的 `MYSQL_ROOT_PASSWORD`。遇到 MySQL 1045 请核对当前数据库密码。已有数据卷时，修改 Compose 中的初始密码不会重置数据库账号密码。

- 空库进入「设置管理员」。手动输入账号和密码后，点击「创建账号并安装」。系统只创建这个平台超级管理员账号，不提供默认登录账号或密码。商户账号可登录后在用户管理中添加。
- 已有安装记录的库会进入「接入已有系统」。先备份旧库，再使用原平台超级管理员账号和密码确认接入。验证通过后，系统按启动流程同步表结构和插件，保留原有账号和密码。

服务完成安装或接入后会拒绝再次初始化或切换数据库。Docker Compose 分别使用 `server_config` 和 `mysql_data` 卷保存后端配置和 MySQL 数据，重建容器时请保留这两个卷。
