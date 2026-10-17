# go-crawler —— 并发爬虫

> **这是什么**：第 2 周的收官项目，对应学习计划里的验收标准
> ——「用 goroutine + channel 写一个**并发下载器 / 并发爬虫**」。
>
> ★ 它也是你**第一个能写进简历的项目**。所以标准不只是"能跑"，
> 还要做到**"能讲清楚"**——面试官问"你这个并发怎么设计的"时，你能答上来。

---

## 文件和函数导览（2026-10-17）

10/15本人已完成的行为测试在 `fetch_retry_network_behavior_test.go`：
`TestFetchOneWithRetryNetworkTimeoutThenSuccess`。
该测试的调用与断言由本人实现并已验收；同文件的安装函数、传输类型和边界用例是AI辅助。

程序文件：

| 文件 | 包含的函数/类型 | 用途 |
|---|---|---|
| `main.go` | `DownloadSummary`、`summarizeResults`、`main`、`printResults` | 整批汇总类型/统计函数、菜单和打印；逐条尝试次数及整批重试任务数 |
| `serial.go` | `Result`、`DownloadAllSerial`、`fetchOne` | 结果类型、串行下载；fetchOne是旧超时对照版 |
| `fetch.go` | `DownloadAll` | worker并发下载和按Index收集结果 |
| `fetch_context.go` | `fetchOneWithContext` | 进行一次带500ms期限的下载 |
| `fetch_retry.go` | `shouldRetryHTTPStatus`、`shouldRetryError`、`fetchOneWithRetry` | 判断是否重试、有限循环和等待配置 |
| `testserver/main.go` | `main`、四个Handler | 手动运行下载器时使用的本地HTTP服务 |

测试文件：

| 文件 | 主要测试/作用 |
|---|---|
| **`fetch_retry_network_behavior_test.go`** | **本人已实现并通过：`TestFetchOneWithRetryNetworkTimeoutThenSuccess`；下方`installRetryNetworkTransport`和`RoundTrip`是辅助** |
| `fetch_retry_network_error_test.go` | `TestShouldRetryErrorNetworkKinds`：真实内存连接I/O超时、非超时与取消优先 |
| `fetch_retry_error_test.go` | `TestShouldRetryError`：最初六组错误分类 |
| `fetch_retry_test.go` | `TestShouldRetryHTTPStatus`：HTTP状态码分类 |
| `fetch_retry_behavior_test.go` | HTTP状态重试次数、非法URL、读取错误、总耗时 |
| `fetch_retry_timeout_test.go` | context期限触发的重试、次数耗尽和错误收尾 |
| `fetch_retry_backoff_test.go` | 首次不等、等待递增、零间隔、无尾等 |
| `download_retry_test.go` | 顶部本人测试 `TestSummarizeResultsMixed`；AI汇总边界 `TestSummarizeResultsBoundaries`；原串行/worker接入与空输入 |
| `fetch_context_test.go` | 单次下载的成功、超时、500、非法URL和表驱动 |

调用关系：菜单 → 串行/worker → `fetchOneWithRetry` → `fetchOneWithContext`。
重试函数调用两个分类函数，决定下一步是否继续。
下载结果返回菜单后，printResults调用summarizeResults计算整批统计，再打印；汇总函数本身不发送请求。

10/17本人新增统计核心及顶部Mixed测试，后者五条断言首版通过；核心首版成功计数和尝试重复计数经提示修正。
AI补六组边界，打印接入由本人完成，汇总漏项和Printf括号经提示修正。
最终全套test、vet、build和差异检查通过；固定四条测试数据得到成功2、失败2、总字节35、总尝试7、重试任务2，空输入全零。
总尝试包含首次；重试任务是Attempts>1的输入条数，相同URL的不同任务分别计数。
TotalBytes只汇总每条最终Result中的Bytes，含失败已读字节；不代表所有历史尝试的总传输字节。
逐条/空输入打印已用临时观察辅助核对并清理辅助文件，该观察不冒充计时压测或额外断言测试。

`*_test.go` 是验证代码；普通 `.go` 文件实现下载器。今后布置练习时直接给文件、函数和定位行，不要求先在目录里搜索。


---

## 一、总目标

一个命令行爬虫：

```
输入：种子 URL + 并发数 + 最大页数
输出：把爬到的页面存到本地，并打印统计（成功/失败/总字节/总耗时）
```

**核心要求：它是真并发的**——不是循环里一个个慢慢抓，而是 N 个 worker 同时干活。

---

## 二、里程碑与当前进度

截至2026-10-15：M1已完成，M2-①请求超时已提交；M2-②限定GET的重试/等待/串行worker接入已于10/14验收。10/15新增网络超时分类11条/vet通过，本人网络超时后成功测试与AI五组边界、全套test/vet/build及相关race检查已通过。限流、M3/M4按学习计划v3为可选。

| 里程碑 | 做什么 | 当前状态 | 主要用到 |
|---|---|---|---|
| M1 | 并发下载器核心 | 已完成：4 worker，812ms → 201ms，4.04x | goroutine / WaitGroup / channel / Worker Pool |
| M2-① | 请求超时与取消 | 已验收：2000ms 慢请求约 501ms 返回超时 | select / time.After / context |
| M2-② | 重试与退避 | 本阶段已验收；其他网络错误规则按后续范围扩展 | 错误处理 / time |
| M2-③ | 限流 | 待实现 | time.Ticker |
| M3 | 提取链接与去重 | 后续迭代 | Mutex / map / regexp |
| M4 | 多页爬取与结果落盘 | 后续迭代 | 综合 |

M2-① 的运行方法、两种超时版本区别和踩坑记录见 [docs/M2.md](docs/M2.md)，
实际数字证据见 [docs/M2-timeout-output.txt](docs/M2-timeout-output.txt)。

每个里程碑至少一次 commit，并保留一个可复现的运行证据。

---

## 三、M1 详细需求：并发下载器核心

> 📄 **完整需求文档在 [`docs/M1.md`](docs/M1.md)** —— 开工前请先通读一遍。
>
> 里面包含：
> - 4 个**你要自己想清楚**的接口设计决策（返回值类型 / 顺序 / 500 算不算失败 / workers=0 怎么办）
> - `net/http` 的最小用法（3 个必须知道的点）
> - **5 步开发顺序**（测试服务器 → 串行版 → 并发版 → 耗时对比 → 自查提交）
> - 9 条可打勾的验收标准
> - 8 个常见坑预警
> - 做完后"讲给面试官听"的自检问题
>
> **下面只是摘要。**

### 要做的事

给定一组 URL，用 **N 个 worker 并发下载**，最后汇总结果。

### 建议的接口（可以调整，但要想清楚为什么）

```go
// 单个 URL 的下载结果
type Result struct {
    URL      string
    Bytes    int           // 下载到的字节数
    Err      error         // 失败原因（成功时为 nil）
    Duration time.Duration // 这一条花了多久
}

// 下载一批 URL
func DownloadAll(urls []string, workers int) []Result
```

### 硬性要求

1. **用 Worker Pool 模式**（`lesson3/part8-workerpool` 那套：任务队列 + N 个 worker + 结果队列 + close）
2. **不许用 `time.Sleep` 等 goroutine 干完** —— 必须用 `WaitGroup` 或 channel
3. **必须是真并发**：5 个各要 200ms 的任务，3 个 worker 跑完应该在 **~400ms** 左右，而不是 1000ms
4. `go run -race` 必须干净
5. 失败不能拖垮整体：某个 URL 挂了，其他照样跑完

### 验收方式（要自己给出证据）

运行后打印：

```
并发数 = 3，共 5 个 URL
成功 5 / 失败 0，总字节 = 12345，总耗时 = 412ms

对照：串行下载同样 5 个 URL 耗时 = 1010ms
加速比 ≈ 2.5x
```

★ **这个"串行 vs 并发"的耗时对比一定要打印出来**——它是"并发真的有用"的量化证据，也是简历上能写的一句话。

### 自己造靶子（强烈建议）

别一上来就爬真实网站。先写个**本地测试服务器**（20~30 行，用 `net/http`）：

```go
// 思路
http.HandleFunc("/slow", ...)   // 故意 sleep 200ms 再返回
http.HandleFunc("/fast", ...)   // 立刻返回
http.HandleFunc("/error", ...)  // 返回 500
http.HandleFunc("/big", ...)    // 返回一大段内容
```

**为什么值得做**：

| 好处 | 说明 |
|---|---|
| 不依赖外网 | 国内访问外网不稳定，调试会被网络问题干扰 |
| **可控** | 想模拟慢响应就慢响应、想 500 就 500 → M2 的超时/重试**必须有可控的靶子** |
| 面试加分 | "我写了个测试服务器来验证超时逻辑" 比 "我爬了某网站" 专业得多 |

---

## 四、M2 详细需求：超时 + 重试 + 限流

### 1. 超时（已验收，待提交）

- 每次请求有 500ms 超时上限，设置集中在 `fetch_context.go` 的 `requestTimeout`。
- 保留 `select + time.After` 学习版；串行和并行正式调用 context 版，覆盖请求和响应体读取。
- 超时记录为失败，结果包含 URL、错误和耗时。
- 2000ms 慢请求约 501ms 返回；完整验收见 [docs/M2.md](docs/M2.md)。

### 2. 重试（下一步，尚未实现）

- 失败的请求按规则自动重试，次数有上限。
- 重试间隔递增，例如 100ms → 200ms → 400ms，这叫退避（backoff）。
- 重试次数、初始间隔可配置；明确首次请求不计入重试次数。

### 3. 限流（后续，尚未实现）

- 控制所有 worker 合计的请求启动速度，重试也遵守同一限制。
- 可以用 `time.Ticker` 学习版开始，再考虑令牌桶。

---

## 五、M3 详细需求：提取链接 + 去重

> ⏳ **本节是"后续迭代"，不是本周任务。**

### 1. 提取链接

从下载到的 HTML 里提取所有链接。两种做法：

| 做法 | 说明 |
|---|---|
| **`regexp`（先用这个）** | 标准库，零依赖。提取 `<a href="...">` 够用 |
| `golang.org/x/net/html`（进阶） | Go 官方扩展库，正经的 HTML 解析器。需要 `go get` |

★ 先用 regexp 跑通，再考虑换正经解析器。

### 2. 规范化 + 去重

- **相对链接要转成绝对链接**（`/about` → `https://example.com/about`）
- **去重**：同一个 URL 只爬一次 → `map[string]bool` + `Mutex`（`lesson4/part5` 的用法）
  - ★ 想想为什么这里用 `Mutex` 而不是 channel？
- **过滤**：只要 `http`/`https`；只留同域名（或者做成可配置）

---

## 六、M4 详细需求：多页爬取 + 落盘

> ⏳ **本节是"后续迭代"，不是本周任务。**

### 1. 广度优先爬取（BFS）

- 从**种子 URL** 开始，爬完一页就把新链接加入待爬队列
- 必须有限制，否则会爬遍整个互联网：
  - **最大页数**（比如 100 页）
  - **最大深度**（比如 3 层）
  - **同域名限制**
- ★ 这个"边爬边发现新任务"的结构比 M1 复杂：**队列会被不断喂新东西，什么时候算完？**
  （提示：想想 `WaitGroup` 在这里够不够用，或者需要"还有多少任务在途"的计数）

### 2. 结果落盘

- 每个页面存成一个文件（`output/<hash或域名>.html`），或者汇总成一个 JSON
- 至少要能记录：URL、深度、字节数、抓取时间

### 3. 最终输出

```
种子: https://example.com
爬取页数: 87 / 上限 100
成功: 85  失败: 2
总字节: 1.2 MB
总耗时: 12.4s
结果已保存到 ./output/
```

---

## 七、技术约束

1. **只用 Go 标准库**（`net/http`、`regexp`、`encoding/json`、`sync`、`time`、`os`）
   - 不引入第三方框架（避免被依赖问题干扰学习）
   - M3 如果要用 `golang.org/x/net/html`，可以，但先说明理由
2. **Go 1.27**，`go.mod` 已建好
3. **不许 ctrl+C / ctrl+V 抄教程代码** —— 可以查文档、可以看 `lesson3`/`lesson4`/`exp`，但要自己敲

---

## 八、工程要求（这部分体现"专业度"）

| 要求 | 检查方式 |
|---|---|
| 格式统一 | `gofmt -l .` 必须为空 |
| 静态检查过 | `go vet ./...` 必须无输出 |
| 并发正确 | 涉及并发的地方都要 `go run -race` 跑过 |
| **提交节奏** | **每个里程碑至少一次 commit**，message 写清这次做了什么 |
| 代码分文件 | 别把一个文件写到 500 行。建议 `main.go` / `fetch.go` / `parse.go` / `store.go` |

★ commit message 示例：

```
M1: 并发下载器核心（worker pool + 统计）
M1: 加串行/并发耗时对比，证明加速比
M2: 用 select + time.After 实现超时
M2: 失败重试 + 指数退避
```

---

## 九、爬虫的规矩（工程素养，面试可能问）

1. **先看 `robots.txt`**：`https://目标站/robots.txt` 写着哪些路径不许爬
2. **设置 User-Agent**：别用 Go 默认的，写明自己是谁（比如 `go-crawler/0.1 (learning project)`）
3. **限流**：别把人家网站打挂。练手阶段**每秒别超过 2~3 个请求**
4. **别爬**：需要登录的、付费的、明确声明禁止爬的
5. **本地测试优先**：调 bug 一律用自己写的测试服务器，别拿真实网站当靶子

---

## 十、怎么开始（M1 的第一步）

```powershell
cd C:\Users\Zhang\go\src\go-crawler
```

**建议顺序**：

1. 先写**本地测试服务器**（单独放一个目录，比如 `testserver/main.go`），跑起来验证 4 个路由都能访问
2. 写**串行版**下载器（一个 for 循环，逐个下载）—— 先让它跑对
3. 打印串行耗时
4. **再改成并发版**（worker pool）—— 对比耗时
5. 跑 `go run -race` 确认干净
6. commit

★ **先串行、后并发**这个顺序很重要：先确认"逻辑是对的"，再引入并发。否则一旦出错，你分不清是逻辑错了还是并发写错了。

---

## 十一、这个项目能写进简历的话术（做完再回来看）

> 用 Go 实现了一个并发爬虫：基于 worker pool 模型支持 N 路并发抓取，
> 用 `select` + `time.After` 实现请求超时，带指数退避重试和令牌桶限流；
> 通过 `Mutex` + `map` 做 URL 去重，支持 BFS 多页爬取和结果落盘。
> 用 `go run -race` 验证无数据竞争；实测并发比串行提速约 X 倍。

★ 现在看不懂没关系——**做完 M4 再回来看，你会发现每句话你都能讲出细节**。
