# lol 对局先知

qq 群: 102158075

网站: [https://lol.buffge.com](https://lol.buffge.com)

[下载地址](https://lol.buffge.com)

### 程序逻辑
- 监控 LCU 客户端
  - 存在   -> 订阅游戏事件
  - 不存在 -> 自动重连
- 进入英雄选择阶段 -> 分析队伍成员最近战绩并计算得分
- 根据得分判定马匹等级 -> 发送到选人界面 / 复制到剪贴板

## 特性
- Windows x64 桌面 GUI（WebView2）：自动检测系统 WebView2 运行时，缺失时下载官方 Evergreen Bootstrapper 静默安装，随后在原生窗口打开初始化网址；仅支持 Windows amd64，其它平台或启动失败时自动降级为默认浏览器
- Windows 构建为 GUI 子系统（`-H=windowsgui`），双击运行不弹出控制台黑框；从命令行启动时自动附加父控制台保留输出，双击启动时日志写入 `%AppData%\hh-lol-prophet\app.log`，致命错误弹窗提示
- 启动体验：先绑定本地端口再打开窗口/浏览器，保证首屏接口已就绪且端口被占用时直接弹窗说明；单实例运行，重复双击会直接把已有窗口置前；开启 Per-Monitor V2 DPI 感知，高分屏下页面不再发虚
- 日志按 4MiB 自动轮转（`app.log` / `app.log.1`），长期运行不无限增长；退出后空闲时降低 LCU 轮询频率以减少后台唤醒
- 自动更新（原子替换 + 回滚）
- 自动接受对局
- 自动 Ban / Pick
- 查询用户马匹信息：默认统计匹配（430）、排位（420/440）、大乱斗（450）、斗魂竞技场（1700）、经典模式 5v5（4300/4310）与海克斯大乱斗（2400/2401/2403/2405，含经典海斗 2450）战绩；可在 `config.json` 的 `calcScore.allowQueueIDList` 自定义
- 敌方队伍分析（进入对局后）

## LCU 代理模式

`http://127.0.0.1:4396/v1/lcu/proxy/{path...}` 为 LCU 反向代理，可调用 LCU 接口。
默认只监听本机，且仅允许来自 `*.buffge.com` 与 `localhost` 的跨域请求。

敏感接口（`/v1/lcu/proxy/*`、`/api/v1/lcu/auth`、`/api/v1/client/conf/update`）在请求不带白名单 `Origin` 时还需携带访问令牌（本地脚本调用）：

- 令牌在每次启动时随机生成并写入工作目录下的 `api_token` 文件（可用 `PROPHET_API_TOKEN` 环境变量指定固定令牌，此时不写文件）；
- 通过请求头 `X-Prophet-Token: <token>` 或查询参数 `?token=<token>` 携带；
- 浏览器（WebView2/白名单站点）请求自带白名单 `Origin`，无需令牌。

## 日志

`config/config.json` 的 `log.level` 支持 `debug` / `info` / `warn` / `error`，留空按运行模式取默认值（`prod`=info，`debug`=debug）。

## GUI 配置

`config/config.json` 的 `webView` 节点可调整 Windows 桌面窗口：

```json
{
  "webView": {
    "indexUrl": "https://lol.buffge.com/dev/client",
    "title": "lol对局先知",
    "width": 1100,
    "height": 760,
    "debug": false,
    "enableGUI": true,
    "bootstrapperURL": "",
    "installTimeoutSec": 300,
    "browserArguments": ""
  }
}
```

- `enableGUI: false` 时 Windows 也改走默认浏览器；`bootstrapperURL` 留空使用微软官方引导程序直链。GUI 仅支持 Windows amd64（x64），不支持 Windows ARM / 32 位。
- `browserArguments` 留空时使用内置 Chromium 参数：禁用后台定时器/渲染进程节流与窗口遮挡计算以保证最小化后 WebSocket 长连接持续运行，允许 HTTPS 页面访问 `http://127.0.0.1` 与 `ws://127.0.0.1`（混合内容与私有网络访问）。后端 CORS 同时对白名单来源的 PNA 预检返回 `Access-Control-Allow-Private-Network: true`。
- 因 WebView2 会忽略以管理员权限运行的宿主进程通过环境变量设置的浏览器标志，GUI 模式请勿以管理员身份启动。
- 用户配置 `prophet.data` 中的 `shouldAutoOpenBrowser` 控制是否自动打开界面（默认 `true`）。
- 关闭窗口即退出程序；按 `Ctrl+C` 或收到 `SIGTERM` 时同步关闭窗口与服务。
- 程序为单实例运行：重复启动不会报错，而是将已存在的窗口恢复并置前（若尚未开窗则弹窗提示程序已在运行）。
- 启动时即完成端口绑定，若端口被其它程序占用会直接提示监听失败原因，不会先闪出空白窗口。
- `make build` 生成的 `bin/hh-lol-prophet.exe` 为 Windows GUI 子系统（无控制台窗口）；`-v` 版本信息、`-u` 更新模式在命令行下输出到附加的父控制台，双击场景以弹窗提示结果/错误。

## 项目结构（分层解耦）

依赖方向单向无环：`config` / `bdk` → `platform` / `gui` / `lcu` / `score` → `prophet` → `server` → `app` → `bootstrap` → `cmd`

| 目录 | 职责 |
|---|---|
| `cmd/hh-lol-prophet` | 程序入口、命令行参数、更新/清理标记 |
| `internal/bootstrap` | 依赖注入组装、配置加载与持久化 |
| `internal/app` | 应用生命周期编排与优雅关闭 |
| `internal/server` | HTTP 路由、中间件、统一响应；通过 `Backend` 接口与业务解耦 |
| `internal/prophet` | 业务编排：LCU 监控、选人分析、自动 Ban/Pick、消息推送 |
| `internal/score` | 纯计分引擎（无 IO、无全局状态、可单测） |
| `internal/lcu` | LCU HTTP/WS/反向代理客户端与数据模型 |
| `internal/platform` | 平台适配（进程命令行、剪贴板、浏览器、原子替换） |
| `internal/gui` | Windows WebView2 桌面窗口：运行时检测、引导程序下载与静默安装、窗口生命周期 |
| `internal/update` | 版本检测与自更新 |
| `internal/third/buffapi` | 外部 buff API 客户端 |
| `internal/config` | 配置模型、默认值与校验 |
| `internal/bdk` | 通用纯函数工具 |

## 开发

```bash
make test          # 竞态单元测试
make vet           # 静态检查
make build         # 构建 Windows 可执行文件
make build-linux   # 构建 Linux 可执行文件
make lint          # golangci-lint
```

非 Windows 平台调试时，通过环境变量 `LCU_PORT` 与 `LCU_TOKEN` 指向 LCU 代理服务，避免在源码中硬编码凭证。

## [计分规则](./计分方式.md)

## Code signing policy
- Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/)
- Team roles and their members
  - Committers and reviewers：[Members team](https://github.com/orgs/real-web-world/teams/members)
  -  Approvers：[Owners](https://github.com/orgs/real-web-world/people?query=role%3Aowner)
- [Privacy policy](https://lol.buffge.com/privacyPolicy.html)

# Sponsors

感谢以下赞助商 :heart:

| ![signpath](https://signpath.org/assets/favicon-50x50.png) | Free code signing on Windows provided by [SignPath.io](https://about.signpath.io/),certficate by [SignPath Foundation](https://signpath.org/) |
|------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
                                                                |

## 🔋 JetBrains 开源证书支持

`hh-lol-prophet` 项目一直以来都是在 JetBrains 公司旗下的 GoLand 集成开发环境中进行开发，基于 **free JetBrains Open Source license(s)** 正版免费授权，在此表达我的谢意。

<a href="https://www.jetbrains.com/?from=hh-lol-prophet"><img src="https://raw.githubusercontent.com/panjf2000/illustrations/master/jetbrains/jetbrains-variant-4.png" width="250" align="middle"/></a>
