# 第十七节 Go 包、跨目录调用与名字遮蔽

上一篇：[第十六节 把六个课程接口拆成 Handler 方法](./16-course-handler-methods.md)

本节把根目录的 course.go 移到 [course/course.go](../course/course.go)。用查询详情这条路径，理解 Handler 如何找到另一个目录里的类型和函数。

## 1 一个模块里有两个包

```text
go-learning/
├── go.mod
├── main.go          package main
├── handler.go       package main
├── request.go       package main
├── response.go      package main
└── course/
    └── course.go    package course
```

根目录的 go.mod 声明了模块路径 `github.com/kakozane/go-learning`。在它后面加上子目录路径 `/course`，就得到这个包的导入路径。

```go
import "github.com/kakozane/go-learning/course"
```

- module 表示模块，一个模块可以包含多个包。本次拆分只需要根目录的 go.mod。
- package 声明文件属于哪个包。即使两个不同目录都写 package main，也不会自动合并成一个包。
- import 按路径导入包。这里使用当前模块里的本地源码，不需要先推送 GitHub，也不用 go get。

第十三节拆分文件时，Course 和 Handler 都在同一包内。现在 main.go 和 handler.go 都直接用到了 course 包，因此两个文件都需要导入它。导入的名字只在各自文件中有效。

## 2 看懂 course.Course

```go
courses := []course.Course{
	{ID: "1", Name: "学习Go结构体"},
}
```

从左到右读，`[]` 表示切片，`course` 是当前文件里使用的包名，`Course` 是包里定义的类型。这和 `sync.Mutex` 的写法一样。

| 使用场景 | 在 main 包中的写法 |
| --- | --- |
| 声明一门课程 | `var req course.Course` |
| 创建课程值 | `currentCourse := course.Course{}` |
| 创建空切片 | `make([]course.Course, 0)` |
| 返回课程列表 | `Response[[]course.Course]` |
| 返回单门课程 | `Response[course.Course]` |

在 course 包内部仍然可以直接写 Course。原来的 Complete 方法也跟随 Course 一起移动，因为给类型定义方法时，接收者的基础类型必须定义在同一个包中。

## 3 哪些名字能跨包使用

包级类型、函数、变量、常量，以及结构体字段和方法，名字以大写字母开头时可以导出。局部变量即使大写，也不会变成其他包能访问的名字。

| 以前的函数 | 当前调用 | 结果怎么用 |
| --- | --- | --- |
| findCourseByID | `course.FindByID(h.courses, id)` | 返回 Course 值和是否找到，用于详情 |
| findCoursePointerByID | `course.FindPointerByID(h.courses, id)` | 返回 *Course，先判断 nil，再修改原课程 |
| deleteCourseByID | `course.DeleteByID(h.courses, id)` | 返回切片和删除结果，成功后赋回 h.courses |

例如 findCourseByName 仍用小写开头，只供 course 包内使用。函数名里省去了重复的 Course，因为调用时已有包名前缀。依赖方向是 main 导入 course，course 自己处理课程数据，不依赖 HTTP 响应类型。Go 不允许循环导入。

## 4 导入别名能解决什么问题

以下三种写法三选一。项目的 main.go 用第一种，handler.go 用第二种。

```go
import "github.com/kakozane/go-learning/course"
import course "github.com/kakozane/go-learning/course"
import coursepkg "github.com/kakozane/go-learning/course"
```

默认名字取自被导入文件的 package 声明。因为本项目声明了 package course，前两种都写 `course.Course`。第三种指定别名后，在这个文件里就写 `coursepkg.Course` 和 `coursepkg.FindByID`。别名不会修改其他文件里的用法。

## 5 为什么会报 course.Course is not a type

这次练习中，详情方法曾这样写。最后一行故意保留错误，用来说明作用域。

```go
course, found := course.FindByID(h.courses, id)
if !found {
	writeError(w, http.StatusNotFound, "课程不存在")
	return
}
resData := Response[course.Course]{Data: course}
```

第一行右边的 course 仍然是包名。短变量声明结束后，左边新声明的局部变量 course 在当前代码块中生效，遮蔽了同名的包。到了泛型参数的位置，编译器需要一个类型，但此处的 course 已经代表查出来的课程值。

当前 [handler.go](../handler.go) 用 currentCourse 保存查询结果，保留 course 作为包名。

```go
currentCourse, found := course.FindByID(h.courses, id)
if !found {
	writeError(w, http.StatusNotFound, "课程不存在")
	return
}

resData := Response[course.Course]{
	Code:    200,
	Data:    currentCourse,
	Message: "课程详情获取成功！",
}
writeJSON(w, http.StatusOK, resData)
```

列表循环里的同名变量也会遮蔽包名，但范围更小。

```go
for _, course := range h.courses {
	// 这里 course.Name 读取当前课程的名称
}
// 循环变量的作用域已结束，这里又能用 course.Course 表示类型
```

另一条报错 `undefined: Course` 的原因不同。类型已经移出 main 包，单独写 Course 找不到定义。需要补上包名前缀，例如把 `var req Course` 改成 `var req course.Course`。

## 6 自己验证跨包调用

在项目根目录依次运行以下命令。

```sh
go list ./...
go doc ./course
go vet ./...
go run .
```

go list 应列出根包和 course 子包。go doc 可以查看导出的类型和函数，试着找 FindByID，再观察小写的 findCourseByName 是否出现在默认列表里。

保持服务运行，在另一个终端查询详情并修改名称。

```sh
curl -i http://localhost:8080/courses/1
curl -i -X PATCH http://localhost:8080/courses/1 -H 'Content-Type: application/json' -d '{"name":"学习 Go 包管理"}'
curl -i http://localhost:8080/courses/1
```

第一次查询经过 FindByID。修改时 FindPointerByID 找到原切片元素，处理函数写入新名称。最后再查询，应该读到修改后的名称。跨包调用不会自动复制整份课程列表，读写共享数据仍由 Handler 的互斥锁保护。

本次使用临时端口验证了六条课程路由、关键词筛选、无效完成状态返回 400、删除后查询返回 404。两个包目前没有 Go 测试文件，以上接口验证来自实际 HTTP 请求。
