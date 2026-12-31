# 第十六节 把六个课程接口拆成 Handler 方法

上一篇：[第十五节 用泛型统一课程响应](./15-generic-response.md)

## 1 为什么把函数搬出去后找不到 courses

原来的匿名函数写在 main 内部，可以访问 main 的局部变量 courses、nextID 和 coursesMu。这就是闭包。把函数直接移到文件顶层，即使还在同一个文件里，它也看不到 main 的局部变量。

本次拆分把三个共享变量放在 [handler.go](../handler.go) 的结构体里，再让六个处理方法通过同一个指针访问它们。

```go
type CourseHandler struct {
	courses   []Course
	nextID    int
	coursesMu sync.Mutex
}
```

[main.go](../main.go) 创建初始课程切片后，只创建一次处理器。

```go
h := &CourseHandler{
	courses: courses,
	nextID:  4,
}
```

左边的 courses 是结构体字段名，右边的 courses 是 main 中准备好的切片。初始课程 ID 为 1、2、3，所以从 4 开始计数。sync.Mutex 的零值就是可用的未加锁状态，省略该字段即可。

## 2 方法为什么能直接传给路由

```go
func (h *CourseHandler) listCourses(w http.ResponseWriter, r *http.Request) {
	// 通过 h.courses 访问共享课程
}
```

括号里的 h 是方法接收者。它和之前的 `func (c *Course) Complete()` 使用相同的语法。

```go
mux.HandleFunc("GET /courses", h.listCourses)
```

表达式 `h.listCourses` 得到一个已经绑定 h 的函数值。注册时它记住了这个处理器指针，收到请求时只需要由 HTTP 服务提供 w 和 r。可以用下面两行理解这种绑定，实际项目直接写上面的一行即可。

```go
handleList := h.listCourses
mux.HandleFunc("GET /courses", handleList)
```

这类似 React 中的 `onClick={handleClick}`。加上括号写成 `h.listCourses()` 会尝试立即调用，而且缺少 w 和 r 两个参数。

## 3 六个接口如何分工

| 路由 | 方法 | 主要工作 |
| --- | --- | --- |
| GET /courses | h.listCourses | 按 keyword 筛选，返回课程数组 |
| GET /courses/{id} | h.getCourse | 查找课程，未找到返回 404 |
| POST /courses | h.createCourse | 校验名称、分配 ID、追加课程，返回 201 |
| PATCH /courses/{id} | h.updateCourse | 通过课程指针修改名称 |
| DELETE /courses/{id} | h.deleteCourse | 接住缩短后的切片，返回空响应 204 |
| PATCH /courses/{id}/completed | h.updateCompleted | 区分缺失状态和 false，更新完成状态 |

main.go 负责初始化、注册路由和启动服务。handler.go 处理请求，调用 course.go 的查找和删除函数、request.go 的请求类型，以及 response.go 的泛型响应和写入函数。文件仍属于同一个 main 包，标准库依赖由使用它的文件分别导入。

## 4 用新增后再查询理解指针接收者

下面摘自 createCourse 的共享数据操作。请求解码和名称校验在加锁前完成。

```go
h.coursesMu.Lock()
defer h.coursesMu.Unlock()

course := Course{
	ID:        strconv.Itoa(h.nextID),
	Name:      name,
	Completed: false,
}

h.courses = append(h.courses, course)
h.nextID++
```

假设服务刚启动，第一次新增使用 ID 4，追加后 h.courses 的长度变成 4，h.nextID 变成 5。下一个列表请求通过同一个 h 读取课程，因此能看到第 4 门课。

如果写成值接收者 `(h CourseHandler)`，每次调用都会复制结构体。对副本执行 nextID++ 或替换切片不会更新原结构体，还会复制互斥锁。已经使用过的 sync.Mutex 不能复制。因此查询方法也统一使用指针接收者。

指针让多个方法访问同一份状态，互斥锁负责协调并发访问。两者各有用途。当前 defer 在处理方法退出时才解锁，所以写响应时仍持有锁，慢请求可能让其他课程请求等待。

## 5 拆分时容易漏掉什么

- 所有路由都绑定同一个 h。每条路由各建一个 Handler 会让计数器和锁分开。
- 初始化完成后，新增和删除都要把返回的切片赋回 h.courses。只修改底层数组无法同步外层切片长度。
- 解码失败、字段不合法或找不到课程时，调用 writeError 后仍要 return。
- handler.go 是新文件。提交时记得包含它，否则其他人拉取后会找不到 CourseHandler。

## 6 验证不同方法是否共享数据

启动服务后依次运行以下命令。假设从初始数据开始，若实际创建返回的 ID 不同，请替换后续命令里的 4。

```sh
curl -i -H 'Content-Type: application/json' -d '{"name":"Handler"}' http://localhost:8080/courses
curl -i 'http://localhost:8080/courses?keyword=Handler'
curl -i -X PATCH -H 'Content-Type: application/json' -d '{"completed":true}' http://localhost:8080/courses/4/completed
curl -i http://localhost:8080/courses/4
curl -i -X DELETE http://localhost:8080/courses/4
curl -i http://localhost:8080/courses/4
```

先看列表能否搜到新增项，再看详情能否读到更新后的 true，最后确认删除返回 204，详情变为 404。这样能发现各个方法单独返回成功、共享数据却没有同步的问题。

本次拆分已在临时服务上验证六条路由、400 和 404 错误响应，并发查询和新增期间竞态检测器没有报告问题。项目当前没有 Go 测试文件，以上结果来自实际 HTTP 请求检查。
