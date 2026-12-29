# FastBlood 架构

| | |
|---|---|
| 日期 | 2026-12-29 |
| 对应版本 | FastBlood 0.2.0，Blood 0.0.26 |

标了“计划”的还没有做。资料都在 2026-12-29 查看。

## 1. 对标谁

**主要对标 Flutter，命令行和交付参考 Tauri。** 依据是我们和它们的相同之处：

- 我们自己绘制整个界面，和 Flutter 一样。Tauri 用系统的 WebView 显示网页，它的界面层对我们没有参考价值。
- 所以渲染、组件、文字输入、滚动手感、无障碍、热重载和界面测试这些难题，Flutter 都遇到过，答案可以直接参考。
- Tauri 做得好的是界面以外的部分：一套命令、按能力声明权限、插件、签名和更新，以及很小的包。

## 2. 分层

```
  app/                 你写的：State、Msg、begin、look、draw、on
    │
  fast                 组件、长列表、环境、Fx（想让设备做的事）
    │
  runtime              所有平台共有：恢复数据、分发消息、收集 Fx
    │
  hosts/               desktop · android · ios · web：窗口、存储、回答 Fx
    │
  Blood 的 ui 库        布局、绘制、文字、输入、动画
    │
  Metal · Vulkan · WebGPU 或 Canvas
```

和 Flutter 对应起来：

| Flutter | FastBlood | 不同之处 |
|---|---|---|
| Framework（Widget、Material） | `fast` + Blood `ui` | 只有一种组件风格，按平台调整点击区域和布局 |
| Engine | Blood `ui` 的绘制部分 | 由 Blood 官方维护，我们不改 |
| Embedder | `hosts/*` | 同样负责窗口、输入法、事件循环 |
| Runner（在你的项目里，由你维护） | 不生成 | 外壳由框架更新，你的项目里只有自己的代码 |
| Platform channel（按名字发消息） | `fast.Fx` | 能力是有类型的，漏了哪个平台，编译就不通过 |

**规则：** 依赖只能往下，宿主之间互不相干。`tools/guards/check_layers.py` 检查这一点，做法来自自家的 fastbuild。

### 为什么中间要有 runtime

0.1 里每个宿主各自保存数据、处理消息，于是手机会保存数据，桌面和浏览器不会。现在这些只写一次，四个宿主只剩平台自己的事。

## 3. 应用怎么写

| 你写的 | 什么时候运行 |
|---|---|
| `State` | 应用的全部数据，框架负责保存和恢复 |
| `Msg` | 会发生的事 |
| `State.new()` | 第一次打开 |
| `begin(mut s, start, mut fx)` | 每次打开，数据已经恢复。`start.args` 是启动参数 |
| `look(s, env)` | 决定深浅色和主题色 |
| `draw(s, env, mut v)` | 把数据画成界面，只读 |
| `on(mut s, msg, mut fx)` | 收到消息后改数据 |

`draw` 和 `on` 都不能碰文件和网络，这由 Blood 的能力检查保证。好处是同一份代码能在四个平台编译，也能不开窗口就测试。

### 想让设备做事：Fx

`on` 不直接写剪贴板，而是把愿望写进 `fx`，宿主在这一轮之后去做。需要结果的，结果作为 `Msg.Device` 回来。

```blood
.CopyAll => fx.clip(listed(s))
```

- 愿望是普通数据，测试直接检查它，不需要真的剪贴板。
- 加一种能力，就是在 `fast.Ask` 里加一项。每个宿主都用 `match` 处理它，漏掉的宿主编译不过。
- 平台做不到时回答 `Unsupported`，应用可以告诉用户。

### 需要直接用系统能力的应用：native/（计划）

SQLite 查看器要随机读取很大的文件，“读完再回来”不适合它。试过直接让 `app` 声明读写文件的能力，结果编译器要求所有宿主都授权，手机和浏览器也被牵连。

所以计划加一个可选的 `native/` 包，只在桌面编译：

```
app/       照旧，不碰系统
native/    State 放打开的文件；work(job) 在另一个线程运行，可以读写文件，结果作为 Msg 回来
```

它同时解决两件事：应用能声明自己需要的能力（F-04），以及耗时工作不卡住窗口、能显示进度和取消（S-06）。先用 SQLite 查看器验证，再定下来。

## 4. 目录

### 仓库

```
fastblood/
├── cli/                  fastblood 命令：new、dev、build、test、doctor
├── framework/
│   ├── fast/             组件库和 Fx，应用只依赖它
│   ├── runtime/          所有宿主共用
│   └── hosts/
│       ├── desktop/      Linux、Mac
│       ├── android/
│       ├── ios/
│       └── web/
├── templates/            new 用的模板：tasks、list
├── tools/                分层检查、测量、更新 Blood 的外壳代码
├── bench/                每帧耗时
├── docs/                 架构、需求、迭代记录
└── registry/             计划：官方插件的源码
```

和 fastbuild 的对应：`apps/` 是 `hosts/`，`packages/` 是 `fast` 和 `runtime`，`tools/guards/`、`AGENTS.md`、`UPGRADING.md` 用同样的做法。

### 新建的应用

```
my-app/
├── app/                  代码和测试
├── assets/               数据文件，可以没有
├── fastblood.json        名称、ID、版本、语言、窗口大小
├── package.lock
├── .fastblood/           框架，由命令行更新，不提交
└── build/                打包结果，不提交
```

只有 `app/`、`assets/` 和 `fastblood.json` 归开发者管。Flutter 和 Tauri 会在项目里生成各平台的工程，升级时要自己合并，我们不这样做。代价是要改 Android 或 iOS 外壳时没有地方改，只能通过插件。

## 5. 关键细节

| 主题 | 做法 |
|---|---|
| 保存数据 | 有改动时最多每 0.5 秒存一次，退出时再存一次。先写新文件再替换，中途断电不会留下半个文件 |
| 读不懂旧数据 | 旧文件改名留着，应用用新数据打开，并在终端说明 |
| 不该保存的数据 | 放在 `fast.Live` 里，重新打开后是空的，由 `begin` 重新加载 |
| 数据文件 | 只能读 `assets/` 里的，`..` 和绝对路径会被拒绝。打包时自动带上 |
| 长列表 | `fast.rows` 只声明看得见的行。1 万行和 100 万行每次滚动都约 0.02 毫秒 |
| 开发时 | 保存代码后重新编译并重启，数据因为已保存而还在。增量编译约 1 到 3 秒。这还不是 Flutter 那样的热重载 |
| 框架版本 | 命令行把框架复制到 `.fastblood/`，版本变了就重新复制 |

## 6. 一套框架必须有什么

“自己”一列只写实际运行过的结果；括号里是没有验证的平台。

| 能力 | Flutter | Tauri | OneVein | FastBlood |
|---|---|---|---|---|
| 自绘界面和布局 | 有 | 用 WebView | 有 | 有：Linux、Chromium（Mac、手机未验证） |
| 组件和主题 | 很全 | 用前端库 | 有 | 基础 10 个，深浅色 |
| 中文输入 | 有 | 靠 WebView | Windows、Linux 不完整 | Chromium 已测，手机用模拟事件测过 |
| 长列表 | 有 | 用前端库 | 有，支持不等高 | 有，只支持等高 |
| 页面导航和返回 | 有 | 用前端库 | 有 | 没有，只有标签 |
| 保存数据 | 插件 | 插件 | 有 | 有：Linux、Chromium |
| 数据文件 | 有 | 有 | 有 | 有：Linux、Chromium；手机没有 |
| 后台任务 | Isolate | Rust 线程 | 未查 | 没有，下一轮 |
| 网络 | 有 | 有 | 有 | 没有 |
| 剪贴板 | 有 | 插件 | 有 | 有：Linux、Chromium；手机没有 |
| 文件对话框 | 插件 | 插件 | 未查 | 没有 |
| 权限声明 | 各平台自己配 | 有，按窗口 | 未查 | 靠 Blood 的能力检查，还不能给应用配置 |
| 插件 | 有，生态大 | 有 | 未查 | 没有 |
| 热重载 | 有，保留数据 | 前端部分有 | 有，保留数据 | 自动重启，保留已保存的数据 |
| 界面测试 | 有 | WebDriver | 有 | 有，不开窗口 |
| 调试和性能工具 | 很全 | 浏览器工具 | 部分 | 只有测量脚本 |
| 图标、签名、安装包 | 有 | 有 | 没有安装包 | 没有 |
| 自动更新 | 靠商店或第三方 | 官方插件 | 没有 | 没有 |
| 无障碍 | 有 | 靠 WebView | 部分 | Blood 提供，没有验证 |
| 多语言 | 有 | 用前端库 | 未查 | 没有 |

排先后的办法：先补挡住真实应用的（后台任务、文件对话框），再补让人用着顺手的（导航、热重载），最后是上线要用的（签名、安装包、更新）。

## 7. 取舍

| 决定 | 换来什么 | 代价 | 什么情况下要改 |
|---|---|---|---|
| 只依赖 Blood 官方 `ui` | 不用自己维护绘制引擎 | 它的缺口要等官方，例如 iPhone 没有惯性滚动 | 官方长期不修，而且挡住真实应用 |
| `Fx` 是一个固定的列表 | 漏了平台编译不过，测试简单 | 第三方不能随意加能力 | 做插件时，留一个 `Native` 通道 |
| 整个 `State` 一起存成 JSON | 应用不用写任何保存代码 | 数据很大时每次都全部重写 | `State` 超过约 1 MB 时改用数据库 |
| 框架复制进每个应用 | 版本清楚，离线也能编译 | 应用里多约 2 MB 文件 | Blood 有了包仓库 |
| 插件发布源码，写进锁定文件（计划） | 能审查，和 fastbuild 一致 | 比二进制插件编译慢 | |

## 8. 没有验证的

- **Mac、iPhone：** 代码能通过类型检查，没有在设备上编译和运行过。
- **Android：** 见[第 1 轮记录](iterations/001.md)，没有在真机上运行过。
- **浏览器：** 只试过 Chromium。
- **Wayland、Windows：** 没有试过；Windows 不支持。

## 9. 全栈模板（方案，待确认，没有写代码）

有些应用需要登录、云同步和付费，这就需要后端和网站。方案是：

- **FastBlood 的客户端保持纯 Blood。** 默认模板不变，只做本地工具的人看不到任何后端代码。
- **后端用 Go，网站和管理后台用 React，都直接用自家的 fastbuild。** 只在新建项目时选择才会有。

### 为什么不全用 Blood

| 部分 | 用什么 | 原因 |
|---|---|---|
| 应用界面和逻辑 | Blood | 一份代码，桌面、手机、浏览器都能用 |
| 后端接口 | Go | Blood 有 HTTP、Postgres 和 Redis 的包，但官方写明加密和 TLS 没有经过安全审计，不要用于生产。登录和付费不能冒这个险 |
| 官网、内容页、管理后台 | React（Next.js、Vite） | 我们的网页版画在 canvas 上，搜索引擎读不到内容 |

### 目录

```
fastblood new my-app --template fullstack

my-app/
├── client/               FastBlood 应用，和现在的模板一样
│   ├── app/
│   ├── api/              由接口定义生成的 Blood 类型和调用代码，不手改
│   └── fastblood.json
├── server/               fastbuild 的完整项目，保持它自己的结构
│   ├── api/              Go
│   ├── apps/web/         Next.js 网站
│   ├── apps/admin/       管理后台
│   └── packages/contracts/openapi.yaml
└── AGENTS.md
```

`server/` 由 fastbuild 自己的 `make init-project` 生成，FastBlood 不复制、不修改它，两边各自升级。fastbuild 里的 Electron 和 Expo 客户端在这里不需要，`client/` 代替它们。`make init-project` 现在能用 `DESKTOP=none` 去掉桌面端，还没有去掉手机端的选项。

### 怎么连起来

| 要共享的 | 做法 |
|---|---|
| 接口定义 | 只有一份：fastbuild 的 `packages/contracts/openapi.yaml`。加一个命令，从它生成 Blood 的类型和调用代码，并检查生成结果没有过期，和 fastbuild 生成 TypeScript 类型的做法一样 |
| 登录 | 直接用 fastbuild 已有的原生客户端接口 `/v1/auth/native/login`、`refresh`、`logout`：访问令牌默认 15 分钟，刷新令牌每次换新，旧的被重用时整组失效 |
| 令牌存哪里 | 刷新令牌必须放进系统的钥匙串，这是 fastbuild 的规定。FastBlood 要先加这个能力，不能写进 `state.json` |
| 网站登录 | 继续用 fastbuild 的 Cookie 登录，和客户端分开 |

### 能直接沿用的

Go 后端的账号、组织、权限、通知、设置、文件上传和 Webhook，网站和管理后台，以及接口定义。fastbuild 是 MIT 许可。

### 代价和前提

1. **客户端要先有网络、后台任务和钥匙串。** 这三样现在都没有。
2. **HTTPS 不能用 Blood 自带的 TLS。** 要调用系统的网络库（Mac 和 iPhone 的 URLSession、Android 的 HttpsURLConnection、Linux 的 libcurl），每个平台写一次。
3. **应用开发者要会三种语言：** Blood、Go、TypeScript。所以只能是可选的。
4. 两个仓库要约定兼容的版本，并一起测试。

所以建议等第一个需要登录的产品确定后再做。SQLite 查看器和词典都用不到。

### Laravel Go

已查证：Laravel 在 2026-12-02 [发布了 Go 版的第一个测试版](https://laravel.com/blog/introducing-laravel-for-go)，包含路由、登录、数据库模型、队列、邮件和 Inertia，前端可以用 React。它说明“Go 后端加 React 前端”是有人在走的路。但它还是测试版，发布文章里没有提到 OpenAPI，而我们的客户端需要接口定义来生成代码。fastbuild 已经有这些，所以不建议换。这是只读发布文章得出的结论，没有试用过。

## 10. 参考资料

- Flutter：[架构概览](https://docs.flutter.dev/resources/architectural-overview)、[插件开发](https://docs.flutter.dev/packages-and-plugins/developing-packages)
- Tauri：[能力和权限](https://v2.tauri.app/security/capabilities/)
- Kotlin Multiplatform：[推荐的项目结构](https://kotlinlang.org/docs/multiplatform/multiplatform-project-recommended-structure.html)，应用入口和共用代码分开的做法和我们一样
- 同类 Blood 项目：[OneVein](https://github.com/21prnv/onevein)、[BloodKit](https://github.com/copey02/bloodkit)、[MarrowKit](https://github.com/wannabespace/marrowkit)。只看结构，没有复制代码
- fastagi/fastbuild：分层检查、契约优先、源码插件、给 AI 看的文档
