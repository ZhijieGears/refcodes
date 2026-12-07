# refcodes

带生效期的码表查询与映射。每张码表是一个数据包（IP 归属地也是一张码表：按地址落在哪一段范围查）：与代码分开编版本，带齐历史，每一行是一个条目在一段时间里的代码与名称，按日期取，加一期不改变旧日期的结果。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/refcodes`，与各 Gear 同一种形状：`refcodes.New(数据目录, 配置)` 给出 `*Gear`（实现生成的 `gen.Handler`）与加载单位（gearkit 的 `*Units`），`refcodes.Handler(g)` 给出 HTTP 处理器，`refcodes.Open` 是两者连起来，交给 gearkit；`refcodes.Manifest` 是嵌进去的 `gear.yaml`。
- 单独运行：`gear-refcodes serve --data DIR --socket PATH` 或 `--port N`；`DIR` 里放各张表的数据包 `<表名>.gpk`，缺的表查询时返回 `gear.data_missing`。
- 加载单位：每张表一个（`dbip-country-lite`、`iso3166-1`、`iso639-2`、`iso639-3`），默认启动时映射装上的表；配置的 `lazy`（`serve --config FILE`，例如 `{"lazy": ["iso639-*"]}`）列出第一次查到时才映射的表。

现在只有一个操作 `lookupCodes`。

## 操作

`lookupCodes`：给表名、哪一种代码（`key`）、日期（不给就是今天）与最多 1000 个代码，按顺序给出每个代码在那一天的状态：

| 状态 | 意思 | 带回 |
| --- | --- | --- |
| `valid` | 那一天有效 | 那一段的条目 |
| `withdrawn` | 那一天以前有效，已经停用 | 停用前的最后一段；同一条目接着的一段（例如换了代码）在 `successor` |
| `not_yet_valid` | 那一天以后才启用 | 最早的一段 |
| `unknown` | 这张表里没有过这个代码 | — |

响应带数据包的版本，调用方可以记下结果出自哪一版；旁边的 `stale` 说这一版可能已经落后于来源：来源按固定周期发布的表，版本的日期（取回来源的那天）过了一个周期就是 `true`，答案照样是这一版的。各表的周期见下面的表格。

## 码表

### 这个 Gear 发布的表

| 表 | 来源 | 历史 |
| --- | --- | --- |
| `dbip-country-lite` | DB-IP 的 IP to Country Lite（每月一份全表，CC BY 4.0；下载页写着 “updated monthly”，周期 `P1M`，没写内容管到哪一天）。键 `ip`：IPv4 或 IPv6 地址，IPv4 映射的 IPv6 地址按 IPv4 查；字段 `start`、`end`（范围，两端都含）、`country`（ISO 3166-1 两字母，`ZZ` 是未分配与保留的地址） | 快照：只有取回时最新的一期，不带历史，查询忽略日期，条目没有起止日期 |

**署名**（CC BY 4.0 的要求，DB-IP 的下载页 https://db-ip.com/db/download/ip-to-country-lite）：用这张表的结果的应用要注明数据来自 DB-IP.com；网页上显示或用到结果的页面要链接到 https://db-ip.com，例如 `<a href='https://db-ip.com'>IP Geolocation by DB-IP</a>`。同样的署名写在 `gear.yaml` 的 `data:`、数据包的元数据与每个 Release 的说明里。

来源存档在 [`data/dbip-country-lite/sources/`](data/dbip-country-lite/sources/)，只有构建用的那一期（更早的在 Git 的历史里），`sources.json` 记着网址、取回日期与 sha256。需要更新时手动发一版：

1. `go run ./data/build fetch dbip-country-lite data/dbip-country-lite/sources`：取回当月那一期，换掉存档里的旧期；当月那期还没发布时报 404、什么都不改，过一两天再取。
2. `go run ./data/build build dbip-country-lite data/dbip-country-lite/sources dist`（同一天的来源已经发过一版时在最后给出版本 `<日期>.<n>`），再 `go run ./data/build list dbip-country-lite dist https://github.com/ZhijieGears/refcodes gear.yaml` 把版本、大小、sha256 与周期写进 `gear.yaml`，跑测试，提交。
3. 在 launchpad 里用 `mise run gears:data-release refcodes dbip-country-lite <版本> <提交>` 打 `data/dbip-country-lite/<版本>`，CI 构建、核对并发布 Release（ZhijieGears/.github 的 `go-gear-data.yml`）。

### 由项目提供的表

这三张表由项目提供（ISO 的码表转载整张表要 ISO 书面许可）；列与索引写在 [`gear.yaml`](gear.yaml) 的 `provided`。项目这样做出数据包，放进 `--data` 的目录：

| 表 | 怎样做 | 历史 |
| --- | --- | --- |
| `iso3166-1` | 项目的 CSV：`go run github.com/ZhijieGears/refcodes/data/build@<版本> csv iso3166-1 <文件.csv> <目录>`，表头是 `valid_from,valid_to` 加清单里的列；版本是构建那天，没有周期（ISO 3166 随变更公告更新，不定期），不会过期 | 项目写进 CSV 的期间；同一条目的几段用同一个 `entity` 连起来 |
| `iso639-2` | 从注册机构（美国国会图书馆）公开的代码表与变更表：`… fetch iso639-2 <来源目录>`，再 `… build iso639-2 <来源目录> <目录>`；变更表按决定的日子记，相隔常是几年，两页都没写发布周期，不会过期 | 1989 年以来的新增、换代码与停用，精确到日；之前就有的代码不写启用日期；名称是现在的名称 |
| `iso639-3` | 从注册机构（SIL）公开的代码表与停用表：`… fetch iso639-3`、`… build iso639-3`；下载页写着每年一次更新（“the annual update to the 639-3 code set”），周期 `P1Y` | 停用的代码到生效日为止，带原因、改用的代码与处理办法；现行代码不写启用日期 |

构建程序与格式在 gearkit 的 `go/datapack`。测试用清单里发布的 `dbip-country-lite`（先找本机缓存，没有就从 Release 下载），由项目提供的三张表用 [`tests/data/`](tests/data/) 里的来源节选与示例 CSV 现场构建。用例在 [`tests/cases/`](tests/cases/)，每个写明期望值的出处（`source`）；全部用例在启动时加载的方式下跑，每张表另有一个用例在懒加载的方式下跑，同时发几个请求做第一次使用。别的实现的输出存在 [`tests/sources/`](tests/sources/)，`sources_test.go` 逐条比：问的地址每个一条（`internal/ipref` 定下的 1000 个随机地址），条目的 `differs` 写明参照答得不同的理由、`skip` 写明整条不比的理由；缺条目、重复、不在问的地址里、不同却没写理由、写了不同却一致的，测试都报错。参照的输出由 `bench/vectors` 写（在 `bench/` 下 `go run ./vectors`，换了月份或读法的版本就重跑，手写的 `differs` 与 `skip` 按地址保留）。

- `tests/sources/dbip-mmdb/country.json`：DB-IP 同一期（2026-12）的 MMDB 经 maxminddb-golang v2.9.1 对每个地址答的国家，与发布的 IP 表逐个一致（MMDB 没有记录的就是 CSV 里的 `ZZ`）。

## 候选与选择

各项读数在 [`candidates.yaml`](candidates.yaml)，原始输出在 [`bench/results/`](bench/results/)，对比程序在 [`bench/`](bench/)（单独的模块，候选库不进这个 Gear 的依赖）。两组比较：

- **数据包的格式**：合成的 100 万行（号段、税则这类大表的规模），比 gearkit 现在的 mmap 映射、整个 `.gpk` 读进内存（gearkit go/v0.2.0 及以前的做法）、JSON 解码后建 map。
- **IP 归属地**：这个 Gear 发布的 `dbip-country-lite`（`.gpk` 的范围索引，mmap 映射）、同一个包整个读进内存，与 DB-IP 同一期的 MMDB（`maxminddb-golang`，[`bench/testdata/`](bench/testdata/)）。

用例：数据包的格式用合成表的 1000 个查询，期望值由合成表的构造给出；IP 归属地用 `tests/sources/dbip-mmdb` 的 1000 个地址，期望值是 DB-IP 自己的 MMDB 的回答。读入的部分每个值是读入整张表、查一个、再关掉，只用第一个用例。每个候选的适配在 `bench/adapt/<候选>`：`Prepare` 在计时之外写好文件、打开要查的表，`Run` 是计时的那一次。合成表的 `.gpk` 与 JSON、解开的 MMDB 与装好的 IP 表写在用户缓存的 `gears/bench/refcodes` 里（约 0.25 GB），内容没变时不重写。

四个部分都已经足够强（用例全过、没有硬性缺陷、换实现对项目没有实际差别，数字在 `candidates.yaml` 的 `strong`），不再找新的候选。

结论（读数是 2026-12-06 的两次测量：数据包的格式在 `bench/results/2026-12-06-202249b/`，IP 归属地在 `bench/results/2026-12-06-126faf6/`；gearkit go/v0.4.5）：
- **用 mmap**：`datapack.Open` 用 mmap 只读映射文件（只支持 Unix；数据包一律先写临时文件再改名替换，见 gearkit 的 README）。
  - 读入：100 万行的表读入、查一个、再解除映射 62–63 µs，常驻堆 0.07 MB；整个读进内存要 15 ms、68 MB。文件页在页缓存里，可以回收，多个进程共用。
  - 查询：mmap 与读进内存每个都是 0.51 µs，分配 145 B。
  - 整个读进内存的旧做法留在 `bench/` 里作对照。
- **JSON 不用**：查询每个 0.19–0.20 µs，比 mmap 快约 0.3 µs，一次 1000 个代码的请求最多省约 0.3 ms；但每个进程读入每张表要 1.6 s、常驻堆 569 MB。项目里放几张大表就放不下，读入与内存的代价远大于查询省下的。
- **IP 归属地用自己的数据包**：
  - 读入、查一个地址、再解除映射 20.9–21.0 µs，MMDB 25.7–27.6 µs，每个进程只付一次；常驻堆 0.06 MB 对 0.13 MB；整个读进内存要 9 ms、44 MB。
  - 查询：自己的 275–294 ns，读进内存 290–306 ns，MMDB 305–322 ns，都在两轮约 7% 的波动之内，选择不取决于速度。每次分配 32 B 对 31 B；自己的那 32 B 在 gearkit go/v0.4.5 给 IP 键编码时，不在这个 Gear 的代码里（bench 通过 `*datapack.Pack` 调 `Find`，与 `ops.Lookup` 一样，查找的缓冲区留在栈上）。
  - 用 MMDB 要多一种格式与依赖，构建、署名与发布走不了数据包的流程（`out: deploy`）。

测量：Go 1.27.4，Intel i5-12450H，Linux 7.0，性能电源模式，devkit 的 `gearbench` v0.13.1 `-quiet 1.5`，两轮，别的程序占 0.5–0.6 个核。同一候选两轮之间最多差约 7%（MMDB 的查询 305 对 322 ns，自己的 275 对 294 ns），只把超出这个幅度的差别当作证据：上面的结论靠几十到几万倍的差别，或者是“在波动之内”。

加载的读数（每张表单独加载与全部在启动时加载的耗时与常驻内存）在 `candidates.yaml` 顶层的 `load:`，由 `bench/load` 在清单里发布的表上量；由项目提供的表大小随项目，不在其中。发布的 dbip-country-lite 单独加载约 0.11 ms、常驻约 24 KB，全部在启动时加载约 0.27 ms（`bench/results/2026-12-06-202249b/`）。

常驻内存由 `bench/footprint/` 里每个候选单独的程序量：查完全部查询、回收之后的堆比基线多出的部分，一轮。

跟随的上游：IP 表跟 DB-IP 的 IP to Country Lite（每月一期，不定时更新，需要时照上面的步骤手动取一期）；读法跟 gearkit 的 `go/datapack`，它发新版本时升级并跑测试；由项目提供的三张表的构建程序跟 ISO 639-2、639-3 注册机构公开的表，表的格式变了构建会失败，项目取新一期时就会发现。

何时复测：
- gearkit 的读法再改时；
- 候选库出了新版本；
- DB-IP 的表明显变大；
- gearkit 去掉 IP 键编码的那次分配时，复测“IP 归属地：按地址查”。
