# 第十四节 用 writeError 统一业务错误响应

上一篇：[第十三节 同包拆分文件与提取 writeJSON](./13-file-organization-and-write-json.md)

## 1 从一次查询失败看返回方式

请求 `GET /courses/999`，假设课程不存在。之前用 `http.Error` 返回纯文本，前端只能按文本读取这条消息。现在保留 HTTP 404，把错误信息放进 JSON。

```json
{"code":404,"message":"课程不存在","data":null}
```

前端可以从 `response.status` 读到 HTTP 404，解析 JSON 后从 `message` 取到错误原因。本项目让业务错误的 code 和 HTTP 状态码一致，这是代码中的约定。

## 2 在 response.go 里复用 writeJSON

```go
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	resData := ErrorResponse{
		Code:    statusCode,
		Message: message,
		Data:    nil,
	}
	writeJSON(w, statusCode, resData)
}
```

沿着一次调用看三个参数如何传递。

```go
if !found {
	writeError(w, http.StatusNotFound, "课程不存在")
	return
}
```

1. 处理函数判断课程不存在，选择 404 和提示文字。
2. writeError 把状态码、提示文字和空数据装进 ErrorResponse。Data 为 nil，编码后是 JSON 的 null。
3. writeJSON 先编码，再通过同一个 w 设置响应头、提交 404、写入 JSON。
4. 控制流程回到处理函数，外层 return 阻止后面的成功响应继续执行。已经登记的 defer 也会在退出前运行。

注意旧写法是 `http.Error(w, message, statusCode)`，新写法是 `writeError(w, statusCode, message)`。两个函数的后两个参数顺序不同。

## 3 为什么有些地方仍然不调用 writeError

- JSON 编码失败时，writeJSON 内保留标准库的 http.Error，直接返回文本 500。这样错误处理不再依赖一次新的 JSON 编码。
- 响应写入失败时，状态码可能已提交，只记录日志，避免再拼接一份错误响应。
- 删除成功用 `w.WriteHeader(http.StatusNoContent)`。204 没有响应体，而 JSON 中的 null 仍然占四个字节。
- 若路径没有匹配到处理函数，ServeMux 自己生成的 404 仍可能是文本。它和进入课程详情处理函数后发现课程不存在，是两条不同的执行路径。

## 4 用 curl 判断错误发生在哪一步

在项目目录用 `go run .` 启动服务，另开一个终端执行以下命令。

```sh
curl -i http://localhost:8080/courses/999
curl -i -H 'Content-Type: application/json' -d '{"name":"ceshi45“}' http://localhost:8080/courses
curl -i -H 'Content-Type: application/json' -d '{"name":"   "}' http://localhost:8080/courses
curl -i -H 'Content-Type: application/json' -d '{"name":"ceshi45"}' http://localhost:8080/courses
```

第二条故意使用了错误的结束引号，复现本节遇到的问题。

| 请求 | HTTP 状态 | 发生了什么 |
| --- | --- | --- |
| 查询不存在的课程 | 404 | 路由匹配成功，但查不到课程 |
| 用弯引号结束字符串 | 400 | Decode 无法解析 JSON，字符串边界要用英文双引号 |
| 名称全是空格 | 400 | JSON 解码成功，TrimSpace 后名称为空，业务校验失败 |
| 名称为 ceshi45 | 201 | 创建成功，返回课程对象 |

两个 400 发生在不同阶段。调试时先看状态码，再看 message，最后查询列表确认失败请求没有修改数据。

## 5 为什么启动成功的日志要放在 Serve 前面

`http.ListenAndServe` 将监听和处理请求放在一次调用里。正常运行期间它会阻塞当前 goroutine，返回时错误一定非 nil，所以在后面写 else 打印成功不会执行。

项目把这两步拆开，方便在监听成功后打印日志。

```go
listener, err := net.Listen("tcp", "localhost:8080")
if err != nil {
	log.Fatal("端口监听失败：", err)
}

log.Println("服务启动成功：http://localhost:8080")

err = http.Serve(listener, mux)
if err != nil {
	log.Fatal("服务运行失败：", err)
}
```

net.Listen 成功返回说明已经取得监听端口。http.Serve 持续接收连接，交给 mux 分发请求。这里复用前面声明的 err，所以用等号赋值。要确认某个接口可用，还需要实际请求它。

## 6 本次验证

在临时本机端口运行源码副本，检查了 6 个 400 和 4 个 404 请求的状态码、JSON 响应头、code、message 和 data。错误请求前后的课程列表一致。正常创建、查询、改名、修改完成状态和删除也通过了检查。

这些结果来自临时 HTTP 请求检查。项目目前没有 Go 测试文件，本次没有进行 React 联调。
