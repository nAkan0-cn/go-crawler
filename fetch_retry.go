package main

import "time"

// shouldRetryHTTPStatus 判断状态码是否符合本练习的 HTTP 重试条件。
// 输入：响应状态码。输出：true 表示可重试，false 表示不因该状态码重试。
// 本练习规则：500～599 可重试，其他值返回 false。
// 本函数练习区间判断；有限循环见fetchOneWithRetry，完整错误分类与等待后续处理。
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

// fetchOneWithRetry 按本阶段的HTTP状态规则进行有限次尝试。
// maxRetries不小于0，最多尝试maxRetries+1次；0次重试也会请求一次。
// 每轮复用fetchOneWithContext的500ms期限及该轮资源清理。
// 5xx可继续尝试，其他状态停止；本阶段请求或正文读取错误先停止。
// 返回最后一次完整Result，Duration覆盖整个调用。
// 全部网络错误分类、等待退避和串行/worker接入留后续阶段。
// 学习过程：需求/语法与签名讲解后本人写核心；首版保留占位返回，last未使用。
// 经提示改return last后，本人整块补停止条件及总耗时，首版组合逻辑正确。
// AI提供计数/响应测试辅助；不记无提示独立实现或完整重试功能已完成。
// 验证：2026-10-13 17:45，8组行为检查和全套test/build/vet实际通过。
func fetchOneWithRetry(url string, maxRetries int) Result {

	var last Result
	start := time.Now()

	for i := 1; i <= maxRetries+1; i++ {
		last = fetchOneWithContext(url)

		if last.Err != nil {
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
