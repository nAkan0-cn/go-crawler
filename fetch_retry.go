package main

import (
	"context"
	"errors"
	"net"
	"time"
)

const (
	defaultMaxRetries    = 2
	defaultInitiaBackoff = 100 * time.Millisecond
)

// shouldRetryHTTPStatus 判断状态码是否符合本练习的 HTTP 重试条件。
// 输入：响应状态码。输出：true 表示可重试，false 表示不因该状态码重试。
// 本练习规则：500～599 可重试，其他值返回 false。
// 本函数练习区间判断；有限循环见fetchOneWithRetry，完整网络错误分类后续扩展。
// 学习过程：规则与区间判断讲解后，本人实现状态分类；首段 false 判断冗余但不影响结果。
// 验证：2026-10-13，200/404/499/500/503/599/600 七条表驱动用例实际通过。

func shouldRetryHTTPStatus(statusCode int) bool {

	if statusCode >= 200 && statusCode <= 499 || statusCode == 600 {
		return false
	}
	if statusCode >= 500 && statusCode <= 599 {
		return true
	}
	return false
}

// shouldRetryError 判断错误是否符合本阶段新增的重试条件。
// 本阶段允许单次context截止时间及net.Error报告的超时错误重试，含包装错误。
// nil、主动取消优先停止；非超时网络错误与其他错误停止，其他分类后续再学。
// 先复习errors.Is与context.DeadlineExceeded，再由本人写判断逻辑。
// 2026-10-14：本人在规则/API讲解后实现本函数，首个实现片段逻辑正确。
// AI提供nil、截止时间、单层/多层包装、取消、其他错误六例，实际通过，go vet通过。
// 本人后续接入循环，经return/continue/break讲解修正；11:35新四组超时/错误收尾行为通过。
// 2026-10-15：本人学习As/Timeout后扩展，首版两处==未表达包装取消优先，AI边界探针检出。
// 本人改回errors.Is；17:41:54版旧6组+新5组分类及vet通过，新网络超时行为及五边界、全套test/vet/build与相关race均通过。
func shouldRetryError(err error) bool {

	var netErr net.Error
	match := errors.As(err, &netErr)

	if err == nil {
		return false
	} // nil、主动取消优先停止；非超时网络错误与其他错误停止，其他分类后续再学。

	if errors.Is(err, context.Canceled) {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	//如果错误为超时，那么就要重试，返回true

	if match && netErr.Timeout() {
		return true
	}
	return false
}

// fetchOneWithRetry 按本阶段的HTTP状态与单次截止时间规则进行有限次尝试。
// maxRetries不小于0，最多尝试maxRetries+1次；0次重试也会请求一次。
// 每轮复用fetchOneWithContext的500ms期限及该轮资源清理。
// 存在错误时先分类：单次截止时间或网络超时可重试，取消与其他错误停止；无错误才判断5xx。
// 返回最后一次完整Result，Duration覆盖整个调用，Attempts记录实际尝试总数。
// 2026-10-16：本人新增计数；首版计数和写回被continue/break绕过，经控制流提示后移到每轮公共路径。
// 21:45:22保存版计数位于单次调用之后、错误及状态分支之前；核心由本人修改，边界断言由AI补充。
// initialBackoff不小于0；首次立即请求，实际重试前以该初始间隔逐次翻倍等待。
// 初始100ms且允许重试3次时等待100/200/400ms；共享默认重试2次，只等100/200ms。
// 串行/worker已接入，完整网络错误分类后续扩展。
// 学习过程：需求/语法与签名讲解后本人写核心；首版保留占位返回，last未使用。
// 经提示改return last后，本人整块补停止条件及总耗时，首版组合逻辑正确。
// AI提供计数/响应测试辅助；不记无提示独立实现或完整重试功能已完成。
// 验证：2026-10-13旧HTTP8组通过；10/14 11:35新4组及所有旧用例、test/build/vet实际通过。
// 接入首版错误分支return空结果，另一保存版漏停落入500；本人经控制流提示改continue/break。
// 等待首版首次多等/硬编码100/先翻倍；改用参数后又重复乘Millisecond，随后首次continue误跳请求。
// 本人经单位与跳过范围讲解后修正；AI未代改核心，不据此记独立稳定掌握。
// 10/14 14:04：本人12:25:37保存版新增七组等待用例与全部旧测试、build/vet实际通过。
func fetchOneWithRetry(url string, path string, maxRetries int, initialBackoff time.Duration) Result {

	atttemps := 0
	var last Result
	start := time.Now()
	wait := 1 //初始等待倍率，以2的n次幂速度递增

	for i := 1; i <= maxRetries+1; i++ {

		if i == 1 { // 如果是第一次尝试则不需要等待
		} else { // 如果为后续尝试每次需要等待
			d := initialBackoff * time.Duration(wait)
			time.Sleep(d)
			wait *= 2
		}
		last = fetchOneWithContext(url, path)
		atttemps++
		last.Attempts = atttemps

		if last.Err != nil {
			if shouldRetryError(last.Err) {
				continue
			}
			break
		}

		if shouldRetryHTTPStatus(last.StatusCode) {
			continue
		} else {
			break
		}
	} // 每轮更新完整结果，遇到停止条件会提前结束。
	last.Duration = time.Since(start)
	return last
}
