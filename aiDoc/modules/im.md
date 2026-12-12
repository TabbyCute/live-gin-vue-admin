# IM 管理

`server/plugin/im` 和 `web/src/plugin/im` 是同一可选模块。Go 插件由 `server/plugin/register.go` 注册，启动时读取 `im.enabled`。关闭后重启，后台跳过 IM 数据库、消息服务和监听端口，动态菜单隐藏 IM 管理。

`embedded` 是独立的 Go module，固定使用 OpenIM Chat v1.8.4-patch.5。两个官方 RPC 实现通过进程内 gRPC 通信。Chat 客户端继续访问 10008，业务用户、验证码、签名和登录会话沿用 IM 专用 MongoDB 和 Redis。OpenIM Server 继续提供好友、群组、消息、对象存储及网关。GVA 的 PostgreSQL 单独保存后台角色、操作记录及菜单。

`model/catalog.go` 声明功能与固定上游路径，`router` 负责 JWT、Casbin、菜单授权和按钮授权，`api` 负责编解码，`service` 负责操作规则与官方协议转换。关系链与群成员分别挂在 IM 用户管理和群组管理下，使用隐藏路由。账号设置修改当前登录的 GVA 账号。写操作进入 GVA 操作日志，Grafana 使用独立 Viewer 账号。

## 本地启动

首次安装需已有可用的后台数据库和 IM Server。把 `server/migrations/postgresql/im_management.sql` 应用于已有 GVA 数据库，脚本只给角色 888 建立默认授权。在角色管理内分别给其他角色勾选菜单、按钮和对应接口。「数据监控」还需要 GET 和 POST 两条 `/im/dashboard/*` 策略。可重复运行安装 SQL，重新授予 888 默认权限。

IM 插件从启动时选定的后台 YAML 的 `im` 段读取全部配置。本地使用 `server/config.yaml`，Docker 使用 `server/config.docker.yaml`。`server-secret` 与 IM Server 的 `share.secret` 一致，`chat-rpc-admin.secret` 用于签发 Chat 令牌。IM 专用数据库密码分别填写在 `mongodb.password` 和 `redis.password`，验证码、短信、邮件及 LiveKit 参数填写在 `chat-rpc-chat` 下。修改配置后重启后台。

如启用本地 Grafana，将 `im.monitor-password` 设为 Grafana 只读账号 `im-viewer` 的密码。运行 `python3 deploy/local/im-monitor/setup.py ../fork-open-im-server` 配置监控。脚本使用 Ruby 标准库读取本地后台 YAML，可通过第二个参数指定其他后台 YAML。脚本从 OpenIM Server 仓库读取匹配版本的官方面板与 Prometheus 任务，采集 OpenIM Docker 网络上的服务指标。Grafana 仅绑定回环地址，后台经有权限的同源接口访问。如仅需要业务统计，可以清空 `im.monitor-origin`。

在仓库根目录执行 `sh deploy/local/start-admin.sh`。本地入口为 `http://127.0.0.1:11002/`。已有生产前端构建时，在 `server` 目录执行 `go run . -c config.yaml` 也会提供同一入口。部署到其他环境时使用对应地址、凭据和存储卷。

## 跟随上游

升级时修改 `embedded/go.mod` 中的 Chat 版本，并复核 `runtime.go` 使用的官方服务构造函数、客户端路由、接口字段和鉴权。上游源码及其许可证由所固定的 Go module 提供。业务菜单与授权变更需要同步更新前后端目录和 PostgreSQL 增量迁移。

`go test ./plugin/im/...` 可在 server 目录运行。指向专用测试环境设置 `GVA_IM_READ_TEST_CONFIG` 可启用只读接口联调。关闭模块不会移除 IM 业务数据。
