# 第十五节 用泛型统一课程响应

上一篇：[第十四节 用 writeError 统一业务错误响应](./14-write-error-and-http-server.md)

## 1 从三个结构体里找共同点

课程列表、详情和错误响应都带有 code、data 和 message。以前每换一种 data 类型，就要重复定义另外两个字段。现在只在 [response.go](../response.go) 里定义一次。

```go
type Response[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Message string `json:"message"`
}
```

把 T 理解成一个留给使用者填写的**类型参数**。它和函数参数有点像，区别在于这里填写的是类型。T 是常用名字，也可以取名为 D，只要定义和使用处一起改。

- `[T any]` 声明类型参数 T，约束 any 允许选择任意类型。
- `Data T` 表示 Data 字段使用选定的类型。
- `Response[Course]` 把 T 定为 Course，此时编译器要求 Data 是 Course。

对照 TypeScript 理解，Go 的 `Response[Course]` 类似 TypeScript 的 `ResponseData<Course>`。Go 在泛型类型名后使用方括号。

## 2 看懂两层方括号

```go
resData := Response[[]Course]{
	Code:    200,
	Data:    filteredCourses,
	Message: "课程列表获取成功！",
}

writeJSON(w, http.StatusOK, resData)
```

先读里面的 `[]Course`，它表示课程切片。再把整个切片类型填到 `Response[T]` 的 T 上。即使筛选后只剩一门课，data 仍是数组。

| 原来的结构体 | 当前写法 | Data 的 Go 类型 | 当前接口返回的 JSON |
| --- | --- | --- | --- |
| ResData | `Response[[]Course]` | `[]Course` | 数组，零条时为 `[]` |
| FindCourseResData | `Response[Course]` | `Course` | 单个对象 |
| ErrorResponse | `Response[any]` | `any` | 传入 nil 时为 `null` |

列表没有结果时能得到空数组，是因为 listCourses 用 `make([]Course, 0)` 初始化了切片。如果 Data 是 nil 切片，默认编码仍会得到 null。

## 3 泛型和直接写 any 有什么区别

下面是类型检查练习，最后一行故意写错，别放进正在运行的服务。

```go
course := Course{ID: "1", Name: "学习 Go"}
courses := []Course{course}

one := Response[Course]{Data: course}
list := Response[[]Course]{Data: courses}
// 编译错误，单门课程字段不能接收切片
one.Data = list.Data
```

如果把结构体里的 Data 直接声明成 any，编译器就允许同一个字段先存单门课程，再存课程切片。使用泛型后，选择 `Response[Course]` 的那一刻就确定了这份响应的 Data 类型。

项目里 any 出现了三次，作用略有不同。

- `Response[T any]` 允许使用者选择类型，选好后按该类型检查。
- `Response[any]` 明确选择了 any 作为字段类型。writeError 给它传 nil，得到 `"data":null`。这个类型本身也允许传入其他值。
- `writeJSON(w, statusCode, value any)` 接收已经构造好的整份响应，只需要把它编码并写出去。能传给 any 的值未必能编码成 JSON，因此仍要检查 Marshal 的错误。

## 4 从指针到 JSON

修改完成状态的处理函数里，c 的类型是 *Course。确认 c 和 req.Completed 都非 nil 后，执行以下代码。

```go
c.Completed = *req.Completed

resData := Response[Course]{
	Code:    200,
	Data:    *c,
	Message: "修改成功",
}
writeJSON(w, http.StatusOK, resData)
```

第一行更新原课程。构造响应时 Data 要的是 Course，所以用 *c 取出课程值。泛型的类型参数不会额外出现在客户端收到的 JSON 中。

业务 code 和 HTTP 状态码仍需分别指定。项目把完成状态接口的成功 code 从 0 调整为 200，这是手动修改的约定。删除成功只有 HTTP 204，无需创建 Response。

## 5 动手验证

在项目目录运行 `go run .`，在另一个终端按顺序发请求。

```sh
curl -i 'http://localhost:8080/courses?keyword=zzzz'
curl -i http://localhost:8080/courses/1
curl -i http://localhost:8080/courses/999
```

使用初始数据时，先预测每个 data 的形状，再对照输出。第一条应为 200 和空数组，第二条为 200 和课程对象，第三条为 404 和 null。泛型改造时已用临时服务验证这三种返回形状。
