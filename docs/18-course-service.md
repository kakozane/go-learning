# 第十八节 把课程业务移到 Service

上一篇：[第十七节 Go 包、跨目录调用与名字遮蔽](./17-packages-and-imports.md)

## 1 从一次新增请求理解分层

客户端发送 `POST /courses`，请求体为 `{"name":"  学习 Go  "}`。跟着这次请求看三个文件分别做了什么。

1. [main.go](../main.go) 在启动时创建 Service 和 Handler，把新增路由绑定到 h.createCourse。
2. [handler.go](../handler.go) 把 JSON 解码到 CreateCourseRequest，再调用 `h.service.Create(req.Name)`。
3. [course/service.go](../course/service.go) 去掉名称两端空白，检查名称，生成 ID，把课程加入内存切片。
4. Service 返回课程和 nil。Handler 用 `Response[course.Course]` 包装结果，通过 writeJSON 返回 HTTP 201。

如果请求体是损坏的 JSON，Handler 在第 2 步就返回 400。如果名称全是空格，JSON 可以正常解码，Service 在第 3 步返回名称为空的错误。两个请求都不会占用课程 ID。

## 2 构造函数、指针字段与依赖注入

```go
type Service struct {
	courses []Course
	nextID  int
	mu      sync.Mutex
}

func NewService(courses []Course, nextID int) *Service {
	return &Service{
		courses: courses,
		nextID:  nextID,
	}
}
```

NewService 是普通函数，New 是常见命名约定。只有显式调用才会执行。返回类型 *Service 表示指针，&Service{...} 创建结构体并取得地址。mu 使用零值，初始处于未加锁状态。

```go
// handler.go
type CourseHandler struct {
	service *course.Service
}
```

```go
// main.go 的 main 函数内
courseService := course.NewService(courses, 4)
h := &CourseHandler{service: courseService}
```

初始课程 ID 是 1、2、3，所以从 4 开始。main 在外部创建 Service，然后把指针交给依赖它的 Handler，这就是本项目的依赖注入。六个接口共用一个实例。如果每次请求都重新初始化，就无法保留上次新增的课程和递增后的 ID。

Service 首字母大写，可以跨包使用。三个字段以小写开头，只有 course 包内的代码能直接访问。构造函数接收切片时仍会共享底层数组，所以 main 初始化后不再通过原切片修改课程。

## 3 Handler 怎样调用 Service

以新增接口中间的几行为例，前面已经完成 JSON 解码。

```go
currentCourse, err := h.service.Create(req.Name)
if err != nil {
	writeError(w, http.StatusBadRequest, err.Error())
	return
}
```

从左到右读 `h.service.Create(req.Name)`。h 是当前 Handler，service 是它保存的指针，Create 是该指针接收者的方法，req.Name 是从请求中取出的字符串。这里 err 已在解码时声明，因为 currentCourse 是新变量，所以仍可以用 :=。

Service 接收普通字符串，返回 `(Course, error)`。它不依赖 HTTP，可以单独练习。以下片段放在导入了 course 和 fmt 的函数中即可运行。

```go
s := course.NewService(nil, 1)
created, err := s.Create("  学习 Go  ")
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(created.ID, created.Name) // 预期输出 1 学习 Go
```

## 4 增删改查到底写在哪个文件

[course/course.go](../course/course.go) 和 service.go 同属 course 包。Service 提供六个业务方法，其中一些复用了之前写的切片辅助函数。

| Service 方法 | Service 自己做什么 | 调用的辅助函数 |
| --- | --- | --- |
| Create | 校验名称、生成 ID、追加课程、递增计数器 | 直接使用 append |
| List | 整理关键词，遍历并收集匹配的课程 | 直接使用 strings.Contains |
| GetByID | 加锁，返回课程值和是否找到 | FindByID |
| UpdateName | 校验名称、修改 Name、返回课程副本 | FindPointerByID |
| UpdateCompleted | 修改 Completed、返回课程副本 | FindPointerByID |
| Delete | 判断是否删除成功，把缩短后的切片赋回 s.courses | DeleteByID |

例如详情方法可以直接转交两个返回值。

```go
func (s *Service) GetByID(id string) (Course, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return FindByID(s.courses, id)
}
```

FindByID 只需要知道如何在给定切片里找课程。Service 知道使用哪份切片、何时加锁。Handler 再根据 found 决定返回 200 或 404。当前仍由 Service 管理内存数据，项目还没有独立的 Repository 或数据库。

## 5 Service 如何表达业务错误

```go
var ErrCourseNotFound = errors.New("课程不存在")
var ErrCourseNameEmpty = errors.New("课程名称不能为空")
```

这两个预先定义并重复使用的错误值叫哨兵错误。创建和改名都可以返回同一个 ErrCourseNameEmpty。即使文字相同，两次单独调用 errors.New 创建的错误也不相等。

修改名称时，Handler 需要区分两种失败。

```go
currentCourse, err := h.service.UpdateName(id, req.Name)
if err != nil {
	if errors.Is(err, course.ErrCourseNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
	return
}
```

errors.Is 判断错误是否匹配目标，也能识别通过 %w 包装的错误。err.Error() 取出用于展示的文字。当前 UpdateName 只返回两种业务错误，所以剩余分支对应空名称。将来接入数据库时，需要单独处理内部错误，避免把数据库故障也当成参数错误。

## 6 哪一层检查 nil，哪一层解锁

完成状态请求中，Handler 先检查 req.Completed 是否为 nil，确认客户端提供了布尔值，再调用 `h.service.UpdateCompleted(id, *req.Completed)`。这样 false 也能正确传入。Service 内部查找课程后检查的是课程指针是否为 nil，表示这个 ID 是否存在。

六个方法都通过同一个 s.mu 保护共享数据。修改时先在锁内取得指针，再写字段，最后执行以下返回语句。

```go
return *currentCourse, nil
```

Go 先取得返回值，再执行已登记的 Unlock。当前 Course 只包含字符串和布尔值，Handler 拿到副本后即可在锁外编码 JSON。List 也用独立结果切片收集课程。若以后新增切片或指针字段，需要重新考虑副本是否仍共享可变数据。

不要在 Handler 中再次获取同一把锁，否则 Service 进入 Lock 后可能一直等待。拆分后，网络写入也不再占用课程锁。

## 7 动手验证

用 go run . 启动服务，在另一终端按顺序执行。假设刚启动且还没有新增过课程，若返回的 ID 不同请替换后续的 4。

```sh
curl -i -H 'Content-Type: application/json' -d '{"name":"   "}' http://localhost:8080/courses
curl -i -H 'Content-Type: application/json' -d '{"name":"  Service  "}' http://localhost:8080/courses
curl -i 'http://localhost:8080/courses?keyword=Service'
curl -i -X PATCH -H 'Content-Type: application/json' -d '{"completed":false}' http://localhost:8080/courses/4/completed
curl -i -X DELETE http://localhost:8080/courses/4
curl -i http://localhost:8080/courses/4
```

预期依次得到 400、201、200、200、204、404。重点观察第一次失败后 ID 是否仍从 4 开始，以及删除后详情是否马上反映变化。

本节迁移完成后，已在临时端口检查六个接口、无效参数与不存在的课程。40 次并发查询、新增、改名和修改状态期间，竞态检测器未报告问题。上述检查使用内存数据，项目当前没有 Go 测试文件。
