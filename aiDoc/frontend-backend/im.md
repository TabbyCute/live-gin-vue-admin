# IM 管理接口

后台动态菜单组件为 `plugin/im/view/index.vue`。浏览器使用 GVA 请求工具访问 `POST /im/{operation}`。可用操作、固定的所属菜单和字段清单见 `server/plugin/im/model/catalog.go`。统一响应为 `{code,data,msg}`，成功码为 0。每个操作同时检查 JWT、对应 API 策略、所属菜单及同名按钮。

列表接收 `{page,pageSize,values}`，返回 `{page,pageSize,total,list}`。写入接收 `{values}`。个人资料、修改个人资料及本人密码沿用 GVA 用户接口的数据结构。关系链根据路由查询参数 `userID` 加载，群成员使用 `groupID`。批量发送通知的权限与定向发送独立。

附件先提交文件名、MIME 类型和大小获取限时表单，在浏览器直接向存储提交文件，再用同菜单的完成接口交换访问 URL。GVA 登录凭据只用于同源操作。图片和视频通知包含对应的 SDK 媒体字段，视频上传附带封面。日志下载使用短期加密凭据，需要独立下载权限。

可视化服务监控由 `/im/dashboard/*` 提供，需角色同时获得对应 API、数据监控菜单及查看监控按钮。该接口在服务端以只读身份调用配置的 Grafana，后台登录信息不传给 Grafana。

创建通知账号时只需填写昵称。省略 `values.userID` 或传空串时，OpenIM Server 分配新 ID。自定义 ID 必须在所有 IM 账号中唯一。重复时后台会提示更换或留空。
