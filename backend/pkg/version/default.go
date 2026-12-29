package version

// defaultVersion 是不传 -ldflags 时的兜底版本号，让裸机 `go build`、IDE 直接运行也能显示正确版本。
// 必须与仓库根 VERSION 文件保持一致，由 tests/version 的同步测试强制校验；发版时两处一起改。
const defaultVersion = "0.8.6.1"
