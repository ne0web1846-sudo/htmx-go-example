# Go + HTMX 示例

一个仅使用 Go 标准库、服务端 HTML 模板和 HTMX 的小型 Web 应用。模板和静态资源通过 `embed.FS` 编译进二进制文件。

## 运行

```powershell
go run ./cmd/web
```

然后访问 <http://localhost:5051>，用户实时搜索位于 <http://localhost:5051/users>。

## 测试

```powershell
go test ./...
```
