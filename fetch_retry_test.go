package main

import "testing"

// TestShouldRetryHTTPStatus 检查本练习的状态码重试分类。
// 用例包含普通响应及 499/500、599/600 的区间边界；无需临时 HTTP 服务。
// 每条用例实际调用被测函数，实际值与预期值不一致时才标记失败。
// 学习过程：本人编写用例和调用，测试组织及失败条件经分步提示修正。
// 实际错点：最初将测试表放进被测函数；随后用 !got 将正确的 false 结果误判为失败。
// 验证：2026-10-13，原七条用例全部通过；AI 临时副本把 500 的预期改为 false 后，子测试失败。
// 临时副本已清理；未将本次分类验证记作完整下载器重试功能验收。
func TestShouldRetryHTTPStatus(t *testing.T) {
	type retryStatusCase struct {
		name       string
		statusCode int
		want       bool
	}

	cases := []retryStatusCase{
		{name: "1", statusCode: 200, want: false},
		{name: "2", statusCode: 404, want: false},
		{name: "3", statusCode: 499, want: false},
		{name: "4", statusCode: 500, want: true},
		{name: "5", statusCode: 503, want: true},
		{name: "6", statusCode: 599, want: true},
		{name: "7", statusCode: 600, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldRetryHTTPStatus(tc.statusCode)

			if got != tc.want {
				t.Errorf("状态码：%v,实际:%v，预期:%v", tc.statusCode, got, tc.want)
			}
		})
	}
}
