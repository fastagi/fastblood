# FastBlood

用 [Blood](https://github.com/anomalyco/blood) 写一份代码，做桌面、手机和浏览器应用。界面用 Blood 官方的 `ui` 库绘制：桌面和手机上是原生的，不用 WebView；浏览器里编译成 WebAssembly，画在 canvas 上。

> 很早期的版本。Blood 本身也是 pre-alpha，请不要用在正式产品里。

## 开始

需要 Blood 0.0.26。

```sh
git clone https://github.com/fastagi/fastblood && cd fastblood
blood pkg fetch
blood build fastblood.main -o bin/fastblood
export PATH="$PWD/bin:$PATH"

fastblood doctor          # 这台电脑能打包什么，还缺什么
fastblood new my-app      # 默认带 Go 后端；纯本地工具加 --local；加 --template list 从长列表示例开始，words 从登录并存取后端数据的示例开始
cd my-app
fastblood dev             # 运行，保存 app/ 里的文件后自动重启
fastblood dev server      # 运行后端，自带数据库，需要 Go 1.26 以上
fastblood add word        # 给后端加一个功能：接口、数据表和测试，每个人只看到自己的数据
fastblood check           # 检查并测试客户端和后端
fastblood build           # 或 build android、build ios、build web
```

`bin/fastblood` 会在旁边找 `framework/`、`templates/` 和 `backend/`，不要单独移动它。

## 应用里有什么

| 路径 | 内容 |
|---|---|
| `app/app.blood` | 你的代码：`State`（数据）、`Msg`（会发生的事）、`begin`（打开时）、`look`（外观）、`draw`（画界面）、`on`（改数据） |
| `app/app_tests.blood` | 测试，不用打开窗口就能点按钮 |
| `assets/` | 随应用发布的数据文件，可以没有 |
| `fastblood.json` | 名称、ID、版本、语言、窗口大小 |
| `api/openapi.yaml` | 客户端和后端之间的接口定义 |
| `server/` | Go 后端，先看里面的 `AGENTS.md`。客户端用 `fx.http` 调用它 |
| `.fastblood/` | 框架，由 `fastblood` 自动更新，不要改 |
| `build/` | 打包结果 |

`State` 要有 `@derive(std.Json)`，每个字段都要有默认值，这样新版本加了字段也能读回旧数据。框架会自动保存它，下次打开时恢复。不需要保存的数据（例如从文件读进来的词库）放在 `fast.Live` 里。

桌面端的数据在 `~/.local/share/<id>/state.json`（Mac 在 `~/Library/Application Support/<id>/`）。新版本读不懂旧数据时，旧文件会改名为 `state.unreadable.json` 留着，不会被覆盖。

想让设备做事时，写进 `on` 和 `begin` 收到的 `fx`：

| 写法 | 作用 | Linux、Mac | 浏览器 | 手机 |
|---|---|---|---|---|
| `fx.clip(text)` | 复制文字 | 有 | 有 | 还没有，不起作用 |
| `fx.paste()` | 读剪贴板，结果是 `Msg.Device(.Pasted { text })`。只在用户要求时用 | 有 | 回答 `Unsupported` | 回答 `Unsupported` |
| `fx.http(fast.Call.get("words", url))` | 调用服务器，结果是 `Msg.Device(.Http { id, status, body })`，失败时是 `.No`，会说明是连不上、超时还是不安全 | Linux 有，Mac 没试过 | 回答 `Unsupported` | 回答 `Unsupported` |
| `fx.keep`、`fx.recall`、`fx.forget` | 在系统的安全存储里存、取、删登录凭据 | Linux 有，Mac 还没做 | 回答 `Unsupported` | 回答 `Unsupported` |
| `fx.asset("words.txt")` | 读 `assets/` 里的文件，结果作为 `Msg.Device` 回来 | 有 | 有 | 还没有，回答 `Unsupported` |
| `fx.ui.focus(..)`、`fx.ui.after(..)` | Blood 自带的界面命令 | 有 | 有 | 有 |

在电脑上，用户来到窗口时，应用会收到 `Msg.Device(.Front)`。

## 组件

都在 `fast` 里，手机上可点区域至少 48 点高，桌面上 36 点：

`nav`（窄屏是底部标签，宽屏是侧边栏）、`page`（会滚动的一页）、`sheet`（不滚动的一页，给长列表用）、`rows`（长列表，只画看得见的行）、`section`、`row`、`check`、`toggle`、`button`、`field`。

`fast.Env` 告诉你平台、宽窄、安全区、深浅色和主题色。官方的 `ui.kit` 组件也可以一起用。

## 目前的状态

| 平台 | 状态 |
|---|---|
| Linux | 已在 X11 窗口里实际运行。需要 Clang 19 和 wgpu-native，`fastblood doctor` 会告诉你怎么装 |
| macOS | 代码已写，没有在 Mac 上试过，没有签名 |
| Android | 代码已写，触摸、滚动和中文输入用模拟事件测过，能打出安装包（arm64，Android 9 以上），还没有在手机上运行过。用调试签名 |
| iPhone | 代码已写，同样用模拟事件测过，没有用 Xcode 编译过。只支持模拟器 |
| 浏览器 | 已在 Chromium 里实际运行：点击、滚动、中文输入、深色模式、宽窄布局。只测过 Canvas 2D 绘制，没有测过 WebGPU、Safari、Firefox 和真实手机浏览器 |
| Windows | 还不支持 |

还没有：应用图标、网络、通知、相机、上架签名、后台任务、选择文件的窗口。接下来做什么见 [docs/iterations/](docs/iterations/)。

## 性能

`blood build bench.main -o bin/bench && bin/bench` 测每一帧里应用自己的计算时间，不含显卡和真实字体测量。`tools/measure.py 程序...` 测 Linux 上的第一帧画面、内存和体积。

## 已知的坑

- 系统语言不是中文的 Linux 上，Blood 的 `ui` 会把中文画成方框。`fastblood` 用 `fastblood.json` 里的 `language` 告诉系统选中文字体，所以请用打包结果里的启动脚本打开应用。
- Blood 0.0.26 的 `ui.web` 不测量真实字体，把每个字都算成字号的 0.6 倍，中文会被切掉。`fast` 的组件已经绕开。你自己写 `v.text` 时，请改用 `fast.words`，或者用 `v.text_box` 并让宽度填满。
- 官方的 iPhone 视图在手指离开后不会继续滑动（没有惯性滚动）。

## 许可

MIT。`framework/hosts/*/native/` 和 `framework/hosts/web/js/` 里的文件来自 Blood 0.0.26，同为 MIT，用 `vendor.sh` 更新。

## 更多文档

| 文档 | 内容 |
|---|---|
| [docs/architecture.md](docs/architecture.md) | 架构、目录和取舍 |
| [docs/iterations/](docs/iterations/) | 每一轮迭代做了什么、数据怎么变 |
| [docs/requirements.md](docs/requirements.md) | 需求文档 |
| [docs/blood-principles.md](docs/blood-principles.md) | Blood 语言的原理调研 |
| [UPGRADING.md](UPGRADING.md) | 从旧版升级 |
| [AGENTS.md](AGENTS.md) | 给用 AI 写代码的人和 AI 看的规则 |
