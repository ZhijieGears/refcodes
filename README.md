# refcodes

带生效期的码表查询与映射。每张码表是一个数据包：与代码分开编版本，带齐历史，每一行是一个条目在一段时间里的代码与名称，按日期取，加一期不改变旧日期的结果。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/refcodes`；`refcodes.New(数据包目录)` 实现生成的 `gen.Handler`。
- 单独运行：`gear-refcodes serve --data DIR --socket PATH` 或 `--port N`；`DIR` 里放清单列出的数据包，文件名 `<名字>.gpk`。

还在设计中：现在只有一个操作 `lookupCodes` 与一张表（ISO 639-2），用来定数据包的格式与做法；别的码表等格式定下来再加。

## 操作

`lookupCodes`：给表名、哪一种代码（`key`）、日期（不给就是今天）与最多 1000 个代码，按顺序给出每个代码在那一天的状态：

| 状态 | 意思 | 带回 |
| --- | --- | --- |
| `valid` | 那一天有效 | 那一段的条目 |
| `withdrawn` | 那一天以前有效，已经停用 | 停用前的最后一段；同一条目接着的一段（例如换了代码）在 `successor` |
| `not_yet_valid` | 那一天以后才启用 | 最早的一段 |
| `unknown` | 这张表里没有过这个代码 | — |

响应带数据包的版本，调用方可以记下结果出自哪一版。

## 数据包

| 表 | 来源 | 历史 |
| --- | --- | --- |
| `iso639-2` | ISO 639-2 注册机构（美国国会图书馆）的代码表与代码变更表 | 1989 年以来的新增、换代码与停用，精确到日；1998 年版以前就有的代码不写启用日期；名称的变更还没有分期，名称是现在的名称 |

构建：`go run ./data/build fetch iso639-2 <来源目录>` 下载来源，在 `sources.json` 里记下网址、取回的日期与 sha256；`go run ./data/build build iso639-2 <来源目录> <输出目录>` 只读来源目录，核对哈希，同样的来源得到同样的字节，并放进本机的缓存（`~/.cache/gears/data/<sha256>.gpk`）。版本是取回来源的日期。测试按清单里的 sha256 从缓存或 Release 取数据包。

## 候选与选择

还没有测量。[`bench/`](bench/) 比三种数据包的格式：排好序的二进制读进内存、同一个文件用 mmap 映射、JSON 解码后建 map；两份数据：ISO 639-2（约 1000 行）与合成的 100 万行（号段、税则这类大表的规模）。读数在 `bench/run.sh <输出> <部分名>…` 跑过以后写进 [`candidates.yaml`](candidates.yaml)。
