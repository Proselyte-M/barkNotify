# bark-cli

独立的命令行 Bark 推送工具，脱离 qBittorrent，仅通过命令行即可按 Bark 协议完成推送。

特性：
- 单文件可执行（Windows/Linux/macOS）
- 参数与 Bark 官方完全一致（区分大小写）
- 默认 10 秒超时，可通过 BARK_TIMEOUT 调整
- 支持 BARK_PROXY 代理
- 失败时打印错误到 stderr 并返回对应错误码
- 可选 --verbose 输出完整请求与响应

快速使用：
```
bark-cli --title "123" --body "321" --device_key "abc" --server "http://your-bark-server/"
```

错误码：
- 1 缺少 device_key 或 device_keys（或必填项）
- 2 非法 level 值
- 3 非法 volume 范围（0–10）
- 4 非法 server（须以 http:// 或 https://）
- 5 JSON 解析失败
- 6 推送失败（网络异常或状态码非 200/201）

环境变量：
- BARK_TIMEOUT（秒，默认 10）
- BARK_PROXY（HTTP(S) 代理）

构建与打包：
- 一键：`make build-all` 生成 Windows/Linux/macOS 版本并生成 SHA-256
- 打包：`make package` 生成压缩包，包含可执行文件、README、参数速查表与示例脚本

下载链接与校验：
- Windows: (CI 构建完成后于 GitHub Releases 获取) / SHA-256: dist/bark-cli.exe.sha256
- Linux (amd64): Releases / SHA-256: dist/bark-cli-linux-amd64.sha256
- macOS (arm64/amd64): Releases / SHA-256: dist/bark-cli-darwin-*.sha256

参数速查表见 [docs/params.md](docs/params.md)。
示例脚本见 scripts/ 目录。

---

A standalone Bark CLI that posts notifications via Bark protocol.

Features:
- Single binary (Windows/Linux/macOS)
- Parameters match Bark official docs (case-sensitive)
- 10s default timeout via BARK_TIMEOUT
- HTTP(S) proxy via BARK_PROXY
- Errors to stderr with exit codes
- Optional --verbose prints full request/response

Quickstart:
```
bark-cli --title "123" --body "321" --device_key "abc" --server "http://your-bark-server/"
```

Exit codes:
- 1 Missing device_key or device_keys (or required fields)
- 2 Invalid level
- 3 Invalid volume (0–10)
- 4 Invalid server (must start with http:// or https://)
- 5 JSON parse error
- 6 Push failed (network or non-200/201)

Build & package:
- One-click: `make build-all`
- Package: `make package`

Downloads & checksums:
- Windows: GitHub Releases / SHA-256: dist/bark-cli.exe.sha256
- Linux (amd64): Releases / SHA-256: dist/bark-cli-linux-amd64.sha256
- macOS (arm64/amd64): Releases / SHA-256: dist/bark-cli-darwin-*.sha256

