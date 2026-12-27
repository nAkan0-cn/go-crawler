package main

// 辅助测试（AI 编写，不要改）：第 1 步 saveBody。
// 运行：go test -v -count=1 -timeout 30s -run TestSaveBody

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// brokenReader 先给出 data，给完以后返回 err，模拟下载到一半断开。
type brokenReader struct {
	data io.Reader
	err  error
}

func (b *brokenReader) Read(p []byte) (int, error) {
	n, err := b.data.Read(p)
	if err == io.EOF {
		return n, b.err
	}
	return n, err
}

// onlyFiles 检查目录里正好只有 want 这些文件。
func onlyFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("目录里的文件是 %v，应该是 %v", got, want)
	}
}

func fileIs(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("读 %s：%v", filepath.Base(path), err)
		return
	}
	if string(b) != want {
		t.Errorf("%s 的内容是 %q，应该是 %q", filepath.Base(path), b, want)
	}
}

func TestSaveBodyOK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "000.html")
	n, err := saveBody(path, strings.NewReader("hello"))
	if err != nil || n != 5 {
		t.Fatalf("返回 n=%d err=%v，应该是 5 和 nil", n, err)
	}
	fileIs(t, path, "hello")
	onlyFiles(t, dir, "000.html")
}

func TestSaveBodyEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "000.html")
	n, err := saveBody(path, strings.NewReader(""))
	if err != nil || n != 0 {
		t.Fatalf("返回 n=%d err=%v，应该是 0 和 nil", n, err)
	}
	onlyFiles(t, dir, "000.html")
}

// 同名的旧文件更长：新内容要完全换掉旧的。
func TestSaveBodyReplaceOld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "000.html")
	if err := os.WriteFile(path, []byte("old old old old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := saveBody(path, strings.NewReader("new")); err != nil {
		t.Fatalf("旧文件存在时返回了错误：%v", err)
	}
	fileIs(t, path, "new")
	onlyFiles(t, dir, "000.html")
}

// 下载到一半断开：返回原来的错误和已经写了几个字节，目录里什么都不留。
func TestSaveBodyBroken(t *testing.T) {
	dir := t.TempDir()
	broken := errors.New("连接断了")
	n, err := saveBody(filepath.Join(dir, "000.html"), &brokenReader{strings.NewReader("half"), broken})
	if !errors.Is(err, broken) {
		t.Errorf("返回的错误是 %v，应该能用 errors.Is 认出原来的错误", err)
	}
	if n != 4 {
		t.Errorf("n=%d，应该是 4", n)
	}
	onlyFiles(t, dir)
}

// 上次下载成功的旧文件，不能因为这次断开就没了。
func TestSaveBodyBrokenKeepsOld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "000.html")
	if err := os.WriteFile(path, []byte("good"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := saveBody(path, &brokenReader{strings.NewReader("ha"), io.ErrUnexpectedEOF}); err == nil {
		t.Error("断开了却没有返回错误")
	}
	fileIs(t, path, "good")
	onlyFiles(t, dir, "000.html")
}

func TestSaveBodyNoDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "没有这个目录", "000.html")
	if _, err := saveBody(path, strings.NewReader("x")); err == nil {
		t.Error("目录不存在，应该返回错误")
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { return len(p), nil }

// 存 50 MB，过程中申请的内存不能超过 5 MB：要一边读一边写，不能先全部读进内存。
func TestSaveBodyMemory(t *testing.T) {
	const size = 50 << 20
	path := filepath.Join(t.TempDir(), "big.html")
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	n, err := saveBody(path, io.LimitReader(zeros{}, size))
	runtime.ReadMemStats(&b)
	if err != nil || n != size {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if used := (b.TotalAlloc - a.TotalAlloc) >> 20; used > 5 {
		t.Errorf("存 50 MB 申请了 %d MB 内存，应该边读边写", used)
	}
}

// 改名失败：要存的名字已经被一个文件夹占了。返回错误，不留下临时文件。
func TestSaveBodyRenameFail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "000.html")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := saveBody(path, strings.NewReader("hello")); err == nil {
		t.Error("改名应该失败，却没有返回错误")
	}
	onlyFiles(t, dir, "000.html") // 这里的 000.html 是那个文件夹
}
