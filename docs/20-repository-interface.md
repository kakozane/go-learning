# 第二十节 用 interface 解耦 Service 和 Repository

上一篇：[第十九节 把课程数据的读写移到 Repository](./19-course-repository.md)

## 1 先读懂构造函数里的两个 repo

打开 [course/service.go](../course/service.go)，先看这几行。

```go
type Service struct {
    repo CourseRepository
}

func NewService(repo CourseRepository) *Service {
    return &Service{
        repo: repo,
    }
}
```

把 `repo CourseRepository` 和熟悉的 `name string` 放在一起读。前面是参数名，后面是参数类型。这句话只声明了一个参数，没有发生继承。

在 `repo: repo` 中，左边是 Service 的字段名，右边是传进来的参数。把参数临时换个名字，关系就更清楚了。

```go
func NewService(storage CourseRepository) *Service {
    return &Service{repo: storage}
}
```

两种写法等价，项目里保留第一种。末尾的 `*Service` 表示返回值类型，和参数是否需要星号是两个独立的问题。

## 2 谁实现了接口？

Service 需要下面六种操作。把它们写在一起，就得到了项目里的接口。

```go
type CourseRepository interface {
    Create(name string) Course
    List(keyword string) []Course
    GetByID(id string) (Course, bool)
    UpdateName(id string, name string) (Course, bool)
    UpdateCompleted(id string, completed bool) (Course, bool)
    Delete(id string) bool
}
```

再看 [course/repository.go](../course/repository.go) 中的一个方法。

```go
func (r *Repository) GetByID(id string) (Course, bool) {
    r.mu.Lock()
    defer r.mu.Unlock()
    return FindByID(r.courses, id)
}
```

去掉接收者和方法体，剩下的签名正好对应接口中的 `GetByID`。另外五个方法也都匹配，所以 `*Repository` 实现了 `CourseRepository`。Go 编译器会在赋值或传参时检查这一点，无需写 `implements`。

参数名可以不同。把 `id string` 写成 `courseID string` 仍然匹配。把返回值改成 `(Course, error)` 就不匹配了，因为接口要求第二个返回值是 `bool`。

## 3 为什么接口前面不用加星号？

[main.go](../main.go) 里创建对象的两行代码没有变化。

```go
courseRepo := course.NewRepository(courses, 4)
courseService := course.NewService(courseRepo)
```

第一行已经拿到了一个指针。第二行把这个指针传给接口类型的参数。可以把中间发生的赋值单独写出来。

```go
var storage course.CourseRepository = courseRepo
```

| 写法 | 在这次调用里的含义 |
| --- | --- |
| `course.Repository` | 保存切片、下一个 ID 和锁的结构体类型 |
| `*course.Repository` | `courseRepo` 的类型，也是接口里保存的具体类型 |
| `course.CourseRepository` | `storage` 声明时使用的接口类型 |
| `*course.CourseRepository` | `&storage` 的类型，指向接口变量本身 |

Go 传参仍然按值复制。这里复制的是指针值，Service 和调用方仍然指向同一个仓库。写成 `NewService(repo *CourseRepository)` 就要求调用方提供接口变量的地址，现有的 `courseRepo` 无法直接传入。

还有一个容易混淆的地方。当前六个方法都使用指针接收者，所以满足接口的是 `*Repository`。即使 Go 允许对可取地址的结构体变量直接调用指针方法，把结构体值赋给接口时，编译器也不会自动替你取地址。

## 4 为什么字段和构造函数要一起改？

| 位置 | 第十九节 | 第二十节 |
| --- | --- | --- |
| Service 的字段 | `repo *Repository` | `repo CourseRepository` |
| NewService 的参数 | `repo *Repository` | `repo CourseRepository` |

只改字段时，旧代码仍能编译，因为原有的指针满足接口。但构造函数依然只接受一种具体类型。两个地方都改完，另一种实现只要满足相同的六个方法，就能传给 NewService。

以新增课程为例，Handler 调用 `h.service.Create(req.Name)`。Service 校验完名称后执行 `s.repo.Create(name)`。当前接口里保存的是 `*Repository`，最终执行的就是内存仓库的 Create 方法。接口自己不会生成 ID，也不会保存数据。

项目目前只有内存实现。将来接入 MySQL 时，数据库可能连接失败，单靠 `bool` 很难区分“没找到”和“查询失败”。那时需要重新考虑错误返回值，并同步调整调用方。

## 5 动手验证两个变量是否指向同一份数据

在项目根目录新建临时目录 `demo`，把以下示例保存成 `demo/main.go`。在根目录运行 `go run ./demo`，无需启动 HTTP 服务。练习结束后可删除这个临时示例。

```go
package main

import (
    "fmt"

    "github.com/kakozane/go-learning/course"
)

func main() {
    repo := course.NewRepository(nil, 4)
    var storage course.CourseRepository = repo
    service := course.NewService(storage)

    fmt.Printf("接口里的具体类型 %T\n", storage)
    fmt.Printf("接口变量的地址类型 %T\n", &storage)

    created, err := service.Create("  学习接口  ")
    if err != nil {
        fmt.Println(err)
        return
    }

    saved, found := repo.GetByID(created.ID)
    fmt.Println(saved.ID, saved.Name, found)
}
```

预期输出如下。

```text
接口里的具体类型 *course.Repository
接口变量的地址类型 *course.CourseRepository
4 学习接口 true
```

留意最后一行。写入走的是 Service，读取直接使用最初创建的 repo。能读到去掉首尾空白的名称，说明 Service 执行了校验和处理，写入的结果也保留在同一个仓库里。

**再试一次**。把示例中的 `course.NewService(storage)` 改为 `course.NewService(&storage)`，观察编译器提示。想一想这时传入的是表格中的哪一种类型，再把代码改回来。
