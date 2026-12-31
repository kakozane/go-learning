# 第十九节 把课程数据的读写移到 Repository

上一篇：[第十八节 把课程业务移到 Service](./18-course-service.md)

## 1 新增课程后，列表为什么能查到它？

上一节的 Service 既检查课程名称，又管理切片、ID 和锁。这一节把数据读写集中到 [course/repository.go](../course/repository.go)。跟着一次新增和一次查询，看看它们在哪里用到了同一份数据。

1. [handler.go](../handler.go) 解析 `POST /courses` 的请求体 `{"name":"  学习 Go  "}`，调用 `h.service.Create(req.Name)`。
2. [course/service.go](../course/service.go) 用 `strings.TrimSpace` 得到 `"学习 Go"`。名称为空就提前返回错误，只有校验通过才调用 `s.repo.Create(name)`。
3. Repository 加锁，生成 ID，把课程追加到 `r.courses`，递增 `r.nextID`。方法返回时释放锁，Handler 最后返回 HTTP 201。
4. 随后请求 `GET /courses`，Service 调用 `s.repo.List(keyword)`。这个方法读取刚才写入的 `r.courses`，因此能查到新课程。

这里依旧是内存存储。停止服务再启动，课程会恢复为 [main.go](../main.go) 里写的初始数据。

## 2 启动时把三个对象连接起来

```go
courseRepo := course.NewRepository(courses, 4)
courseService := course.NewService(courseRepo)
h := &CourseHandler{
    service: courseService,
}
```

初始课程的 ID 是 1、2、3，所以传入的下一个 ID 是 4。这个数字由调用方提供，构造函数不会自动查找最大 ID。

```go
type Repository struct {
    courses []Course
    nextID  int
    mu      sync.Mutex
}

type Service struct {
    repo *Repository
}
```

把已经创建好的 Repository 传给 Service，就是这里用到的依赖注入。读到 `s.repo.Create(name)` 时，可以从左往右看。

- `s` 是当前 Service 的指针。
- `s.repo` 是指向 Repository 的指针。
- `Create(name)` 调用这个 Repository 的方法。Go 根据接收者类型区分两个同名的 Create 方法。

**为什么只在启动时创建一次？** 如果每个请求都重新创建 Repository，各自的切片长度、下一个 ID 和锁就可能互相独立。即使传入相同的初始切片，也不能靠不同的锁保护共享的底层数组。

## 3 跟着改名请求理解 bool 和 error

假设请求是 `PATCH /courses/2`，请求体为 `{"name":"  Go 指针  "}`。先看 Service 如何处理名称和查询结果。

```go
func (s *Service) UpdateName(id string, name string) (Course, error) {
    name = strings.TrimSpace(name)
    if name == "" {
        return Course{}, ErrCourseNameEmpty
    }

    currentCourse, found := s.repo.UpdateName(id, name)
    if !found {
        return Course{}, ErrCourseNotFound
    }
    return currentCourse, nil
}
```

再看 Repository 如何在切片中修改课程。

```go
func (r *Repository) UpdateName(id string, name string) (Course, bool) {
    r.mu.Lock()
    defer r.mu.Unlock()

    currentCourse := FindPointerByID(r.courses, id)
    if currentCourse == nil {
        return Course{}, false
    }

    currentCourse.Name = name
    return *currentCourse, true
}
```

| 场景 | Repository | Service | Handler |
| --- | --- | --- | --- |
| 名称全是空格 | 没有调用 | ErrCourseNameEmpty | 400 |
| 名称有效，ID 不存在 | 返回零值和 false | ErrCourseNotFound | 404 |
| 找到并修改成功 | 返回课程副本和 true | 返回课程和 nil | 200 |

这里的 `bool` 回答“找到了吗”。改名时 Service 还要区分名称为空和课程不存在，所以对外返回 `error`。详情查询只有找到和没找到两种结果，当前的 `Service.GetByID` 就直接把 `(Course, bool)` 交给 Handler。

## 4 六个方法分别做什么

| 方法 | Service | Repository |
| --- | --- | --- |
| Create | 去掉首尾空白，拒绝空名称 | 生成 ID，追加课程，递增 ID |
| List | 去掉关键词首尾空白 | 用 strings.Contains 筛选，返回新切片 |
| GetByID | 转交课程和查找结果 | 调用 FindByID |
| UpdateName | 校验名称，处理未找到的情况 | 找到原元素并修改 Name |
| UpdateCompleted | 处理未找到的情况 | 找到原元素并修改 Completed |
| Delete | 删除失败时返回 ErrCourseNotFound | 调用 DeleteByID，保存缩短后的切片 |

[course/course.go](../course/course.go) 中的辅助函数仍然有用。比如 `DeleteByID` 负责计算删除后的切片，Repository 负责加锁并执行 `r.courses = remaining`。漏掉赋值，Repository 中的切片长度就不会变。

## 5 容易混淆的三个问题

**为什么迁移后会报 `s.mu undefined`？**

Service 现在只有 `repo` 字段。迁移过程中写 `s.repo.mu` 能编译，因为两个文件同属 course 包。完成迁移后，Service 只调用 Repository 的方法。锁由 Repository 自己管理。

**为什么用指针修改，再返回值？**

`FindPointerByID` 返回切片中元素的地址，所以 `currentCourse.Name = name` 能改到原课程。返回时，Go 先求出 `*currentCourse` 的值，再执行延迟的解锁操作。当前 Course 只有字符串和布尔字段，调用方拿到的副本不会跟着后续请求一起变化。

**为什么不能在 Service 里再加一次同一把锁？**

如果 Service 已经持有这把锁，再调用会获取同一把锁的 Repository 方法，当前调用就会一直等待，无法返回去执行解锁。这里让 Repository 在一次加锁期间完成查找和修改。

## 6 动手验证

用 `go run .` 启动新的服务进程，在另一个终端依次执行。下面假设刚启动且没有其他人新增课程。

```bash
curl -i http://localhost:8080/courses -H 'Content-Type: application/json' -d '{"name":"   "}'
curl -i http://localhost:8080/courses -H 'Content-Type: application/json' -d '{"name":"  Repository  "}'
curl -i 'http://localhost:8080/courses?keyword=Repo'
curl -i -X PATCH http://localhost:8080/courses/4 -H 'Content-Type: application/json' -d '{"name":"Go Repository"}'
curl -i -X PATCH http://localhost:8080/courses/4/completed -H 'Content-Type: application/json' -d '{"completed":false}'
curl -i -X DELETE http://localhost:8080/courses/4
curl -i http://localhost:8080/courses/4
```

先预测结果，再对照响应。空名称应返回 400，下一次新增仍会得到 ID 4 和去掉空白的名称。筛选能找到它，两个修改请求都应返回 200。删除返回 204，最后查详情返回 404。

**延伸练习** 把 `{"completed":false}` 换成 `{}`，在删除前再试一次。观察 Handler 为什么需要用 `*bool` 区分“没传”和“明确传了 false”，而 Repository 接收普通的 `bool` 就够了。
