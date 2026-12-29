# FastBlood（暂用名）

用 [Blood](https://github.com/anomalyco/blood) 写一份代码，做桌面、手机和浏览器应用。界面用 Blood 官方的 `ui` 库绘制：桌面和手机上是原生的，不用 WebView；浏览器里编译成 WebAssembly，画在 canvas 上。

> 很早期的版本。Blood 本身也是 pre-alpha，请不要用在正式产品里。

## 开始

需要 Blood 0.0.26。

```sh
cd fastblood
blood pkg fetch
blood build fastblood.main -o bin/fastblood
export PATH="$PWD/bin:$PATH"

fastblood doctor          # 这台电脑能打包什么，还缺什么
fastblood new my-app
cd my-app
fastblood dev             # 运行，保存 app/ 里的文件后自动重启
fastblood test
fastblood build           # 或 build android、build ios、build web
```

`bin/fastblood` 会在旁边找 `framework/` 和 `template/`，不要单独移动它。

## 应用里有什么

| 路径 | 内容 |
|---|---|
| `app/app.blood` | 你的代码：`State`（数据）、`Msg`（会发生的事）、`draw`（画界面）、`on`（改数据） |
| `app/app_tests.blood` | 测试，不用打开窗口就能点按钮 |
| `fastblood.json` | 名称、ID、版本、语言、窗口大小 |
| `.fastblood/` | 框架，由 `fastblood` 自动更新，不要改 |
| `build/` | 打包结果 |

`State` 要有 `@derive(std.Json)`。手机关闭应用时会保存它，下次打开时恢复。桌面端和浏览器目前不保存，刷新页面会回到初始数据。

## 组件

都在 `fast` 里，手机上可点区域至少 48 点高，桌面上 36 点：

`nav`（窄屏是底部标签，宽屏是侧边栏）、`page`、`section`、`row`、`check`、`toggle`、`button`、`field`。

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

还没有：应用图标、网络、通知、相机、上架签名、长列表的按需绘制。

## 性能

`blood build bench.main -o bench-app && ./bench-app` 测每一帧里应用自己的计算时间，不含显卡和真实字体测量。

## 已知的坑

- 系统语言不是中文的 Linux 上，Blood 的 `ui` 会把中文画成方框。`fastblood` 用 `fastblood.json` 里的 `language` 告诉系统选中文字体，所以请用打包结果里的启动脚本打开应用。
- Blood 0.0.26 的 `ui.web` 不测量真实字体，把每个字都算成字号的 0.6 倍，中文会被切掉。`fast` 的组件已经绕开。你自己写 `v.text` 时，请改用 `fast.words`，或者用 `v.text_box` 并让宽度填满。
- 官方的 iPhone 视图在手指离开后不会继续滑动（没有惯性滚动）。

## 许可

MIT。`framework/*/native/` 和 `framework/web/js/` 里的文件来自 Blood 0.0.26，同为 MIT，用 `vendor.sh` 更新。
