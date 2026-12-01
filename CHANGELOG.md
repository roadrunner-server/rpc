# Changelog

## 6.0.1 (2026-12-01)

### 🎯 Core

- ✨ **JSON v2**: Migrate configuration JSON encoding to `encoding/json/v2`. The JSON encoder rejects invalid UTF-8 strings. See [PR #141](https://github.com/roadrunner-server/rpc/pull/141).
- 📦 **Dependencies**: Update `github.com/roadrunner-server/goridge/v4` to `v4.0.1`, `github.com/roadrunner-server/endure/v2` to `v2.7.2`, `github.com/roadrunner-server/errors` to `v1.6.0`, `github.com/roadrunner-server/tcplisten` to `v1.6.1`, `go.yaml.in/yaml/v3` to `v3.0.6`, and the Go toolchain in `go.mod`, `tests/go.mod`, and `go.work` to `go1.27.4`.
