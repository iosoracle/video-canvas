// Package version 保存构建信息。Version 默认取 defaultVersion（与仓库根 VERSION 同步），
// 因此裸机 `go build` 不传参数也有正确版本；发布构建可用 -ldflags 覆盖并补充提交信息：
//
//	go build -ldflags "-X lemon/pkg/version.Version=v1.0.0 -X lemon/pkg/version.GitCommit=$(git rev-parse --short HEAD)"
package version

import "runtime"

var (
	// Version 用常量初始化，-ldflags -X 仍可覆盖（非常量初始化会让 -X 失效）。
	Version   = defaultVersion
	GitCommit = "none"
	BuildTime = "unknown"
)

type Info struct {
	Version   string `json:"version"`
	GitCommit string `json:"git_commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

func Get() Info {
	return Info{
		Version:   Version,
		GitCommit: GitCommit,
		BuildTime: BuildTime,
		GoVersion: runtime.Version(),
	}
}
