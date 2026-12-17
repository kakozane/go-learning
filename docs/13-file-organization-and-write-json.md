# 第十三节 同包拆分文件与提取 writeJSON

上一篇：[第十二节 修改完成状态与结构体指针字段](./12-completion-status-and-pointer-fields.md)

## 1 从一个请求看四个文件如何配合

以新增课程为例，先看客户端传来的内容。

```json
{"name":"学习 Go HTTP"}
```

| 文件 | 在这次请求中负责什么 |
| --- | --- |
| main.go | 注册 POST /courses，解码、校验、加锁、保存课程并选择 HTTP 201 |
| request.go | 定义 CreateCourseRequest，说明接收哪些字段 |
| course.go | 定义 Course 和课程操作函数。新增时用 Course 保存 ID、名称和完成状态 |
| response.go | 定义 FindCourseResData 等响应类型，提供 writeJSON 写出结果 |

文件不会按表格顺序执行。程序从 main 启动，收到请求后由 mux 调用匹配的处理函数。处理函数在需要时使用其他文件中的类型和函数。

## 2 为什么不用 import 旁边的文件

这四个文件在同一目录，都声明了 `package main`。包级声明在同包的其他文件里也能直接使用，包括小写开头的 writeJSON 和 findCourseByID。移动定义时用剪切，保留两份会导致重复声明。

但 import 只在当前文件里生效。main.go 用 json.NewDecoder 读取请求，response.go 用 json.Marshal 编码响应，所以两边都需要导入 encoding/json。updateNameByID 移到 course.go 后，errors 也跟着移过去。

在项目根目录运行 `go run .`，Go 会一起编译当前包适用的源文件。单独执行 `go run main.go` 只指定了一个文件，可能会报 undefined: Course 或 undefined: writeJSON。

## 3 提取重复的 JSON 写入步骤

五个接口都需要编码、设置响应头、提交状态码和写入字节。把这些步骤放在 response.go，处理函数负责选好返回的数据和状态码。

```go
func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "响应数据编码失败", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_, err = w.Write(data)
	if err != nil {
		log.Println("响应写入失败", err)
	}
}
```

新增课程时，处理函数末尾这样调用。

```go
resData := FindCourseResData{
	Code:    201,
	Data:    course,
	Message: "课程创建成功！",
}

writeJSON(w, http.StatusCreated, resData)
```

- w 是当前请求的响应写入器。函数通过它把结果写给发起请求的客户端。
- statusCode 接收 http.StatusCreated，也就是 HTTP 201。
- value 接收整个 resData。若只传 course，返回的 JSON 就少了外层的 code、data 和 message。

any 是空接口 interface{} 的别名，可以接收列表响应 ResData，也可以接收单门课程响应 FindCourseResData。编码时仍按实际传入的类型处理，列表的 data 是数组，详情的 data 是对象。any 不保证一定能编码，例如函数值就不能直接编码成 JSON。

## 4 为什么先编码，再写状态码

如果 Marshal 失败，此时还没有提交成功状态，仍能用 http.Error 返回 500。提交状态后再发生写入错误，客户端可能已经收到部分结果，所以只记录日志。

writeJSON 中的 return 只退出 writeJSON，随后回到调用它的处理函数。本项目把调用放在处理函数末尾，处理函数结束时才会执行它登记的 defer coursesMu.Unlock()。

HTTP 状态码和 JSON 里的业务 code 分别由调用参数与响应结构体决定。当前修改完成状态接口返回 HTTP 200、业务 code 0，writeJSON 会原样保留这个差异。

## 5 为什么删除成功单独处理

```go
// 错误示例，会尝试写入 JSON 文本 null
writeJSON(w, http.StatusNoContent, nil)

// 正确写法，只提交 204
w.WriteHeader(http.StatusNoContent)
```

上面两行是对照写法，实际只执行第二行。json.Marshal(nil) 得到的是四个字节组成的 null。204 要求响应体为空，连这四个字节也不能写入。之前客户端虽然看到 204，服务端的 Write 仍会报错。检查时要同时看响应和服务端日志。

## 6 动手验证

用 `go run .` 启动服务，在另一个终端依次执行。以下示例假设刚启动，新增课程 ID 为 4，实际以新增响应为准。

```sh
curl -i http://localhost:8080/courses
curl -i -H 'Content-Type: application/json' -d '{"name":"学习 Go HTTP"}' http://localhost:8080/courses
curl -i http://localhost:8080/courses/4
curl -i -X DELETE http://localhost:8080/courses/4
curl -i http://localhost:8080/courses/4
```

本次在临时端口运行源码副本，验证了列表、详情、修改名称和修改完成状态返回 200，新增返回 201。这五个响应均为 JSON。删除返回 204 且响应体为空，服务端没有写入错误，删除后再查询详情返回 404。

项目目前没有 Go 测试文件，以上结果来自实际 HTTP 请求。服务重启后内存课程会重置。
