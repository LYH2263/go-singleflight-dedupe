# go-singleflight-dedupe

singleflight 泄漏

internal/flight/group.go 完成后未删除 in-flight 表项

```bash
go test ./... -count=1
```
