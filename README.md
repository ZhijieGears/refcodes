# refcodes

带生效期的码表查询与映射。每张码表是一个数据包：与代码分开编版本，带齐历史，每一行是一个条目在一段时间里的代码与名称，按日期取，加一期不改变旧日期的结果。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/refcodes`；`refcodes.New(数据目录)` 实现生成的 `gen.Handler`，`refcodes.Open` 交给 gearkit。
- 单独运行：`gear-refcodes serve --data DIR --socket PATH` 或 `--port N`；`DIR` 里放各张表的数据包 `<表名>.gpk`，缺的表查询时返回 `gear.data_missing`。

现在只有一个操作 `lookupCodes`。

## 操作

`lookupCodes`：给表名、哪一种代码（`key`）、日期（不给就是今天）与最多 1000 个代码，按顺序给出每个代码在那一天的状态：

| 状态 | 意思 | 带回 |
| --- | --- | --- |
| `valid` | 那一天有效 | 那一段的条目 |
| `withdrawn` | 那一天以前有效，已经停用 | 停用前的最后一段；同一条目接着的一段（例如换了代码）在 `successor` |
| `not_yet_valid` | 那一天以后才启用 | 最早的一段 |
| `unknown` | 这张表里没有过这个代码 | — |

响应带数据包的版本，调用方可以记下结果出自哪一版。

## 码表

现在的三张表都由项目提供（ISO 的码表转载整张表要 ISO 书面许可）；列与索引写在 [`gear.yaml`](gear.yaml) 的 `provided`。项目这样做出数据包，放进 `--data` 的目录：

| 表 | 怎样做 | 历史 |
| --- | --- | --- |
| `iso3166-1` | 项目的 CSV：`go run github.com/ZhijieGears/refcodes/data/build@<版本> csv iso3166-1 <文件.csv> <目录>`，表头是 `valid_from,valid_to` 加清单里的列 | 项目写进 CSV 的期间；同一条目的几段用同一个 `entity` 连起来 |
| `iso639-2` | 从注册机构（美国国会图书馆）公开的代码表与变更表：`… fetch iso639-2 <来源目录>`，再 `… build iso639-2 <来源目录> <目录>` | 1989 年以来的新增、换代码与停用，精确到日；之前就有的代码不写启用日期；名称是现在的名称 |
| `iso639-3` | 从注册机构（SIL）公开的代码表与停用表：`… fetch iso639-3`、`… build iso639-3` | 停用的代码到生效日为止，带原因、改用的代码与处理办法；现行代码不写启用日期 |

构建程序与格式在 gearkit 的 `go/datapack`。测试用 [`tests/data/`](tests/data/) 里的来源节选与示例 CSV 现场构建。

## 候选与选择

还没有测量。[`bench/`](bench/) 比三种数据包的格式：排好序的二进制读进内存（gearkit 的 `.gpk`）、同一个文件用 mmap 映射、JSON 解码后建 map；数据是合成的 100 万行（号段、税则这类大表的规模）。两部分：读入，按代码与日期查。用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），读数写进 [`candidates.yaml`](candidates.yaml)。
