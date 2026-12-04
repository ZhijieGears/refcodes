# refcodes

带生效期的码表查询与映射。每张码表是一个数据包（IP 归属地也是一张码表：按地址落在哪一段范围查）：与代码分开编版本，带齐历史，每一行是一个条目在一段时间里的代码与名称，按日期取，加一期不改变旧日期的结果。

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

### 这个 Gear 发布的表

| 表 | 来源 | 历史 |
| --- | --- | --- |
| `dbip-country-lite` | DB-IP 的 IP to Country Lite（每月一份全表，CC BY 4.0）。键 `ip`：IPv4 或 IPv6 地址，IPv4 映射的 IPv6 地址按 IPv4 查；字段 `start`、`end`（范围，两端都含）、`country`（ISO 3166-1 两字母，`ZZ` 是未分配与保留的地址） | 每一期从当月 1 日算起；一段范围在下一期变了或没了就在那一期封口，所以能按日期回答第一期以来的任何一天；第一期之前的日期回 `not_yet_valid` |

**署名**（CC BY 4.0 的要求，DB-IP 的下载页 https://db-ip.com/db/download/ip-to-country-lite）：用这张表的结果的应用要注明数据来自 DB-IP.com；网页上显示或用到结果的页面要链接到 https://db-ip.com，例如 `<a href='https://db-ip.com'>IP Geolocation by DB-IP</a>`。同样的署名写在 `gear.yaml` 的 `data:`、数据包的元数据与每个 Release 的说明里。

来源存档在 [`data/dbip-country-lite/sources/`](data/dbip-country-lite/sources/)，`sources.json` 记着每个文件的网址、取回日期与 sha256。DB-IP 只留最近的几期（2026-12-04 能取到 2026-10 到 2026-12 三期），所以每月发一版：

1. `go run ./data/build fetch dbip-country-lite data/dbip-country-lite/sources`：取回当月与前两个月的三期：内容没变的不改记录，存档里更早的期不动；当月那期还没发布时报 404、什么都不改，过一两天再取。隔了三期以上没取，中间缺的期取不回来，那几个月的变化记在下一期取到的日期上。
2. `go run ./data/build build dbip-country-lite data/dbip-country-lite/sources dist`，把印出的版本、大小与 sha256 写进 `gear.yaml`，跑测试，提交。
3. 在这个提交上打 `data/dbip-country-lite/<版本>` 并推送，CI 构建、核对并发布 Release（ZhijieGears/.github 的 `go-gear-data.yml`）。

### 由项目提供的表

这三张表由项目提供（ISO 的码表转载整张表要 ISO 书面许可）；列与索引写在 [`gear.yaml`](gear.yaml) 的 `provided`。项目这样做出数据包，放进 `--data` 的目录：

| 表 | 怎样做 | 历史 |
| --- | --- | --- |
| `iso3166-1` | 项目的 CSV：`go run github.com/ZhijieGears/refcodes/data/build@<版本> csv iso3166-1 <文件.csv> <目录>`，表头是 `valid_from,valid_to` 加清单里的列 | 项目写进 CSV 的期间；同一条目的几段用同一个 `entity` 连起来 |
| `iso639-2` | 从注册机构（美国国会图书馆）公开的代码表与变更表：`… fetch iso639-2 <来源目录>`，再 `… build iso639-2 <来源目录> <目录>` | 1989 年以来的新增、换代码与停用，精确到日；之前就有的代码不写启用日期；名称是现在的名称 |
| `iso639-3` | 从注册机构（SIL）公开的代码表与停用表：`… fetch iso639-3`、`… build iso639-3` | 停用的代码到生效日为止，带原因、改用的代码与处理办法；现行代码不写启用日期 |

构建程序与格式在 gearkit 的 `go/datapack`。测试用 [`tests/data/`](tests/data/) 里的来源节选与示例 CSV 现场构建。

## 候选与选择

还没有测量。[`bench/`](bench/) 有两组比较，用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），读数写进 [`candidates.yaml`](candidates.yaml)：

- 数据包的格式：排好序的二进制读进内存（gearkit 的 `.gpk`）、同一个文件用 mmap 映射、JSON 解码后建 map；数据是合成的 100 万行（号段、税则这类大表的规模）。两部分：读入，按代码与日期查。
- IP 归属地：这个 Gear 发布的 `dbip-country-lite` 数据包（`.gpk` 的范围索引，三期并成有效期）与 DB-IP 同一来源的 MMDB（`maxminddb-golang`，只有一期，[`bench/testdata/`](bench/testdata/)）。两部分：读入，按地址查。
