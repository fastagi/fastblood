# 升级

## 0.2.0 之后

`fast.Answer` 多了 `Pasted`、`Front`、`Http` 和 `Recalled`，`fast.Trouble` 多了 `Offline`、`TimedOut` 和 `Untrusted`。如果你的 `on` 逐个列出了 `Msg.Device` 的情况，编译器会提示漏了，加一行 `.Device(_) => {}` 就行。

## 0.1 到 0.2

名字从 Bloodship 改成了 FastBlood，应用的写法也有改动。旧应用按下面改：

| 原来 | 现在 |
|---|---|
| 命令 `bloodship` | `fastblood` |
| `ship.json` | `fastblood.json`，内容不变 |
| `.ship/`、`Dep { name: "ship" }`、`ship.button(..)` | `.fastblood/`、`Dep { name: "fast" }`、`fast.button(..)`；`workspace.blood` 里的 `.ship/*` 也要改 |
| `on(mut s, move msg, mut c: ui.Cmds<Msg>)` | `on(mut s, move msg, mut fx: fast.Fx<Msg>)`，原来的 `c.focus(..)` 写成 `fx.ui.focus(..)` |
| 没有 `begin` | 加上 `pub fn begin(mut s: State, start: fast.Start, mut fx: fast.Fx<Msg>) {}` |
| 没有 `Msg.Device` | 在 `Msg` 里加 `Device(fast.Answer)`，在 `on` 里加 `.Device(_) => {}` |
| 环境变量 `BLOODSHIP_HOME` | `FASTBLOOD_HOME` |

Android 上，应用的 ID 不变，已保存的数据会保留。
