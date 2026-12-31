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
- 自动更新（原子替换 + 回滚）
- 自动接受对局
- 自动 Ban / Pick
- 查询用户马匹信息
- 敌方队伍分析（进入对局后）

## LCU 代理模式

`http://127.0.0.1:4396/v1/lcu/proxy/{path...}` 为 LCU 反向代理，可调用 LCU 接口。
默认只监听本机，且仅允许来自 `*.buffge.com` 与 `localhost` 的跨域请求。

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
    "installTimeoutSec": 300
  }
}
```

- `enableGUI: false` 时 Windows 也改走默认浏览器；`bootstrapperURL` 留空使用微软官方引导程序直链。GUI 仅支持 Windows amd64（x64），不支持 Windows ARM / 32 位。
- 用户配置 `prophet.data` 中的 `shouldAutoOpenBrowser` 控制是否自动打开界面（默认 `true`）。
- 关闭窗口即退出程序；按 `Ctrl+C` 或收到 `SIGTERM` 时同步关闭窗口与服务。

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
