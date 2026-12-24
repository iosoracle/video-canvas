package version_test

import (
	"os"
	"strings"
	"testing"

	"lemon/pkg/version"
)

// 兜底版本号必须与仓库根 VERSION 一致：发版改了 VERSION 却忘了改 default.go 时在这里拦下。
// 测试不注入 ldflags，version.Version 即 defaultVersion。
func TestDefaultVersionMatchesVERSIONFile(t *testing.T) {
	raw, err := os.ReadFile("../../../../VERSION")
	if err != nil {
		t.Fatalf("读仓库根 VERSION 失败：%v", err)
	}
	want := strings.TrimSpace(string(raw))
	if version.Version != want {
		t.Fatalf("default.go 的 defaultVersion=%q 与 VERSION 文件 %q 不一致，发版请两处一起改", version.Version, want)
	}
	if info := version.Get(); info.Version != want {
		t.Fatalf("Get().Version=%q 应为 %q", info.Version, want)
	}
}
