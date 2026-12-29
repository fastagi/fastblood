# Blood 编程语言的原理

调研日期：2026-12-29

Blood 是 OpenCode 团队 Anomaly 开发的系统编程语言，编译为原生代码和 WebAssembly。它的核心思路是：把程序拆成一条条定义，每条定义的检查结果都按内容缓存，所以改一行只需重查受影响的部分。

- **用什么写的：** 编译器现在用 Blood 自己写成（[自举](https://github.com/anomalyco/blood/blob/dev/compiler/README.md)）。据 [Runtime Wire 报道](https://runtimewire.com/article/anomaly-blood-compiler-public-release)，第一版用 Rust 写，后来才改为自举。
- **内存安全：** 编译期检查所有权，没有垃圾回收，也不用写生命周期标注。
- **依赖可替换：** 函数在签名里声明要用的服务，编译期就绑定到具体实现，测试时可以换成假的。
- **成熟度：** 官方标注为早期 pre-alpha，1.0 之前不保证兼容，[不要用于生产](https://github.com/anomalyco/blood/blob/dev/.github/SECURITY.md)。

本文依据 2026-12-29 的源码（提交 `4c74b636`）和 v0.0.26 官方发行版。标有“实测”的结论来自在 Linux x86-64 上运行该发行版。

## 编译流程

源码先变成一种叫 BIR 的中间表示，再按用途交给虚拟机、LLVM 或自研后端执行。

```mermaid
flowchart TD
    A["解析源码<br/>词法、语法、名称解析，拆成一条条定义"] --> B["存入定义库<br/>每条定义按内容摘要寻址，结果可复用"]
    B --> C["检查<br/>类型、所有权、服务和错误声明"]
    C --> D["BIR 中间表示<br/>校验器去掉可证明多余的运行时检查"]
    D --> E["BIR 虚拟机<br/>编译期求值、derive、属性测试、模拟并发"]
    D --> F["LLVM<br/>发行构建和 WebAssembly<br/>Linux 上开发构建也默认用它"]
    D --> G["自研机器码后端<br/>Apple 芯片上的测试默认使用<br/>x86-64 需手动开启"]
```

BIR 的[校验器](https://github.com/anomalyco/blood/blob/dev/compiler/prove/README.md)会用数值范围分析，证明某些越界、溢出和除零检查不可能触发，然后删掉它们。证明不了的检查保留到运行时。它不使用 SMT 求解器。

后端用的是 LLVM，这一点已实测：发行构建时，编译器在进程内加载系统的 `libLLVM`，再调用 `ld.lld` 链接。没有合适的 `libLLVM` 时，它改为调用 Clang，所以官方要求安装 Clang 16 或更新版本。

## 增量编译

编译器记录每一步读过哪些输入，只要这些输入的摘要没变，就直接复用上次的结果。官方称，在 360 万行的自有代码里改一行编译器函数，`blood check` [约需 0.2 秒](https://github.com/anomalyco/blood#readme)。这个数字我没有复测。

1. 每条定义（函数、类型、测试）单独存放，用 BLAKE3 摘要标识内容。
2. 每个阶段是一个查询。它读取的一切都记进缓存键，包括“某个名字不存在”这样的事实。
3. 函数对外的签名和函数体分开记录。只改函数体且对外结论不变时，调用者不用重查。
4. 测试结果也按同样方式缓存。

用两个互不相关的测试实测：

| 操作 | 重新执行的测试 | 来自缓存 |
| --- | --- | --- |
| 首次运行 | 2 | 0 |
| 不改动，再运行 | 0 | 2 |
| 修改其中一个测试用到的函数体 | 1 | 1 |
| 只加一行注释 | 0 | 2 |

## 所有权与内存

规则和 Rust 同源：一个值只有一个所有者，同一时刻要么一个写者，要么多个读者。区别在于 Blood 不让人写生命周期，由编译器为每个函数[推导一份摘要](https://github.com/anomalyco/blood/blob/dev/docs/features/ownership-spec.md)：返回值可能指向哪里，函数可能修改哪里。

- **传参方式写在签名里：** 默认只读借用，`mut` 是独占修改，`move` 是交出所有权。
- **借用到最后一次使用为止：** 之后就可以再修改原值。
- **冲突精确到字段：** 借着 `g.name` 时，仍可调用只修改 `g.score` 的函数。官方文档说 Rust 会拒绝这种写法。

```rust
let w: view str = g.name
advance(mut g)   // 只改 g.score，通过
rename(mut g)    // 会改 g.name，报错 live_view
w.len()
```

两种调用我分别实测过，结果与注释一致。

代价是：改函数体可能改变摘要，让调用者报错。编译器会在同一次检查里重查调用者。

运行时没有垃圾回收，也没有隐藏的引用计数，只有 `Shared`、`Channel` 等专门用于共享的类型才计数。不超过 23 字节的字符串[不需要分配堆内存](https://github.com/anomalyco/blood/blob/dev/docs/blood-defaults.md#memory)。

## 服务与错误

函数的外部依赖和可能的失败都是[签名的一部分](https://github.com/anomalyco/blood/blob/dev/docs/guide/effects.md)，由编译器检查。`needs` 列出服务，例如文件系统或时钟；`fails` 列出错误类型。

```rust
fn page_size() -> u64 needs { std.sys.Fs } {
    let text = std.sys.Fs.read_text("page_size.txt") ?? ""
    std.num.parse_u64(text.trim()) ?? 25
}
```

具体实现由 `main` 或测试用 `provide` 提供，比如测试里换成内存文件系统 `std.sys.MemFs`。

绑定在编译期完成，不靠运行时查表。实测中，同一个函数搭配两种实现时，生成的 LLVM IR 里有两份专用副本，各自直接调用对应的实现。代价是实现种类越多，生成的副本可能越多。

错误不是异常。`?` 向上传递，`??` 给默认值，`try`/`catch` 处理；漏掉未声明的错误会编译失败。

## 并发与测试

并发是[结构化的](https://github.com/anomalyco/blood/blob/dev/docs/guide/concurrency.md)：`scope` 会等它启动的所有任务结束才返回。`all` 并行执行，`race` 取最先完成的结果并取消其余任务，`with_timeout` 限时。正式运行时，任务跑在操作系统线程池上。

任务调度本身也是一个服务，所以测试可以换成确定性调度器。在虚拟机里，它用轻量协程和虚拟时间运行，等待 40 毫秒不必真的等。

属性测试会自动生成输入，并把失败案例缩到最小。实测 README 里的分页错误示例，编译器把失败输入从 535 行缩到 1 行，并给出可重放的命令。

## 局限与风险

Blood 适合学习和小型实验，目前不适合生产。

- **所有权检查有漏洞：** 官方承认它[仍会放过一些不安全的程序](https://github.com/anomalyco/blood/blob/dev/.github/SECURITY.md)。
- **加密和 TLS 未经审计：** 官方建议在前面放 Caddy、nginx 等来处理 TLS。
- **语法会变：** 1.0 之前不保证向后兼容，v0.0.26 就有多项破坏性改动。
- **闭包受限：** 捕获了变量的闭包还不能存进变量或字段。
- **自举依赖旧版二进制：** 从源码构建新编译器，需要先有上一版官方编译器。
- **Windows 仍是实验性支持**，项目也不接受外部 PR。

## 参考资料

- [anomalyco/blood 仓库与 README](https://github.com/anomalyco/blood)
- [编译器目录说明](https://github.com/anomalyco/blood/blob/dev/compiler/README.md)
- [所有权规则](https://github.com/anomalyco/blood/blob/dev/docs/features/ownership-spec.md)
- [服务与错误指南](https://github.com/anomalyco/blood/blob/dev/docs/guide/effects.md)
- [并发指南](https://github.com/anomalyco/blood/blob/dev/docs/guide/concurrency.md)
- [BIR 校验器说明](https://github.com/anomalyco/blood/blob/dev/compiler/prove/README.md)
- [默认行为](https://github.com/anomalyco/blood/blob/dev/docs/blood-defaults.md)
- [安全政策](https://github.com/anomalyco/blood/blob/dev/.github/SECURITY.md)
- [Runtime Wire：Blood 编译器公开发布](https://runtimewire.com/article/anomaly-blood-compiler-public-release)（第三方）
- [Flavio Copes：Blood 深入介绍](https://flaviocopes.com/blood/)（第三方）
