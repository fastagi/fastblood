# AGENTS.md

给在这个仓库里写代码的 AI 和人。架构和原因见 [docs/architecture.md](docs/architecture.md)。

## 改什么，看哪里

| 要做的事 | 位置 |
|---|---|
| 加组件 | `framework/fast/components.blood`，长列表在 `rows.blood` |
| 加一种设备能力 | `framework/fast/fx.blood` 加 `Ask`，然后每个宿主都要回答，编译器会指出漏了谁 |
| 改所有平台共有的行为 | `framework/runtime/model.blood` |
| 改某个平台 | `framework/hosts/<平台>/`。`native/` 和 `web/js/` 是从 Blood 复制的，只能用 `vendor.sh` 更新 |
| 改命令行 | `cli/` |
| 加模板 | `templates/<名字>/`，里面有 `workspace.blood`、`app/`，可以有 `assets/` |
| 改新应用带的后端 | `backend/server/`，先看它的 `AGENTS.md`。`backend/AGENTS.md` 会接在应用的 `AGENTS.md` 后面 |

## 规则

1. 依赖只能往下：`app` 用 `fast`；`runtime` 用 `app` 和 `fast`；`hosts/*` 用这三个；`fast` 不用它们。宿主之间不互相用。
2. `fast` 和 `app` 的 `caps` 保持为空。要读文件、写剪贴板，都通过 `fast.Fx`。
3. 平台做不到的能力要回答 `Unsupported`，不能悄悄忽略。
4. 界面和逻辑都用 Blood 写，不加 WebView 和 React。
5. 没有实际运行过的平台，文档里要写明没有验证。
6. 不删测试、不放宽标准来通过检查。

## 提交前

```sh
blood check
blood test
tools/guards/check_layers.py
```

改了 `backend/` 时，在 `backend/server` 里运行 `go run ./cmd/dev check`。

改了宿主、命令行或模板时，再用 `fastblood new` 从零新建一个应用，运行一次。Linux 需要 `BLOOD_CC=clang-19`。

`blood test` 报出的失败，修的时候只重跑失败的那几个。
