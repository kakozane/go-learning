package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/kakozane/go-learning/course"
)

type Task struct {
	Title string
	Done  bool
}

type Completer interface {
	Complete()
}

func main() {

	courses := []course.Course{
		{
			ID:        "1",
			Name:      "学习Go结构体",
			Completed: false,
		},
		{
			ID:        "2",
			Name:      "学习Go切片",
			Completed: false,
		},
		{
			ID:        "3",
			Name:      "学习Go函数",
			Completed: false,
		},
	}

	// nextID := 4
	// var coursesMu sync.Mutex
	// 为什么没有初始化 coursesMu？
	//因为 sync.Mutex 的零值就是一把可以直接使用的未加锁的互斥锁，不需要额外初始化。
	// 	这里其实已经接触到了依赖注入（Dependency Injection）。
	// 这就是最基础的依赖注入，Handler 和 Service 共享同一个 Service 实例。
	// Handler 需要使用 Service，我们在外面创建好 Service，然后传给 Handler 使用。
	// 创建 Repository
	// CourseHandler
	//     │
	//     └── service *course.Service
	//             │
	//             └── repo CourseRepository（当前实现为 *Repository）
	//                     │
	//                     ├── courses []Course
	//                     ├── nextID int
	//                     └── mu sync.Mutex

	courseRepo := course.NewRepository(courses, 4)

	// 创建 Service
	courseService := course.NewService(courseRepo)
	// 创建课程 Handler
	h := &CourseHandler{
		service: courseService,
	}
	mux := http.NewServeMux()

	// h.listCourses   // 传递方法
	// h.listCourses() // 立即调用方法，这里还会缺少参数
	mux.HandleFunc("GET /courses", h.listCourses)

	// 查询课程详情
	mux.HandleFunc("GET /courses/{id}", h.getCourse)

	// 新增课程
	mux.HandleFunc("POST /courses", h.createCourse)

	// 修改课程名称
	mux.HandleFunc("PATCH /courses/{id}", h.updateCourse)

	// 删除课程
	mux.HandleFunc("DELETE /courses/{id}", h.deleteCourse)

	// 修改课程完成状态
	mux.HandleFunc("PATCH /courses/{id}/completed", h.updateCompleted)

	fmt.Println("准备启动服务：http://localhost:8080")

	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("端口监听失败：", err)
	}

	log.Println("服务启动成功：http://localhost:8080")

	// http.Serve 会阻塞当前 goroutine，服务运行期间不会继续往下执行。
	err = http.Serve(listener, mux)
	if err != nil {
		log.Fatal("服务运行失败：", err)
	}
}

// func addCourse(courses []Course, course Course) []Course {
// 	return append(courses, course)
// }

func (t *Task) Complete() {
	t.Done = true
}

func completeItem(item Completer) {
	item.Complete()
}

func completeAll(items []Completer) {
	for _, item := range items {
		item.Complete()
	}
}

// func main() {

// 	courses := []Course{
// 		{
// 			ID:        "1",
// 			Name:      "学习 Go 结构体",
// 			Completed: false,
// 		},
// 		{
// 			ID:        "2",
// 			Name:      "学习 Go 切片",
// 			Completed: false,
// 		},
// 	}

// 	courses = append(courses, Course{
// 		ID:        "3",
// 		Name:      "学习 Go 函数",
// 		Completed: false,
// 	})

// fmt.Println(len(courses))
// fmt.Println(courses[0].Name)

// for i := range courses {
// 	courses[i].Completed = true
// 	fmt.Println(courses[i].Name, courses[i].Completed)

// }

// course := Course{
// 	ID:        "4",
// 	Name:      "学习 Go 指针",
// 	Completed: false,
// }

// course.Complete()

// fmt.Println(course)
// for i := range courses {
// 	fmt.Println(courses[i])
// }

// fmt.Print(courses)
// course, found := findCourseByID(courses, "1")
// if found {
// 	fmt.Println("找到课程：", course.Name)
// 	course.Name = "修改课程名称"
// } else {
// 	fmt.Println("课程不存在")
// }

// err, i := updateNameByID(courses, "1", "")
// if err == nil {
// 	fmt.Println("修改成功：", courses[i].Name)
// } else {
// 	fmt.Println("修改失败:", err)
// }

// remaining, deleted := deleteCourseByID(courses, "2")
// if deleted {
// 	fmt.Println("课程已删除")
// } else {
// 	fmt.Println("课程不存在")
// }
// fmt.Println("当前课程为：", remaining)

// 指针练习
// course := Course{
// 	ID:   "5",
// 	Name: "学习 Go 指针",
// }
// completeCourse(&course)

// fmt.Println(course.Completed)

// coursePtr := findCoursePointerByID(courses, "1")
// if coursePtr == nil {
// 	fmt.Println("课程不存在")
// } else {
// 	coursePtr.Name = "通过指针修改的课程"
// 	fmt.Println("修改后的课程名称为：", coursePtr.Name)
// }
// fmt.Println("原始切片为：", courses)

// demoCourse := Course{
// 	ID:   "100",
// 	Name: "学习 Go 接口",
// }

// demoTask := Task{
// 	Title: "整理学习笔记",
// }

// fmt.Println("完成前：", demoCourse.Completed, demoTask.Done)

// completeAll([]Completer{&demoCourse, &demoTask})

// fmt.Println("完成后：", demoCourse.Completed, demoTask.Done)

// 	listData, err := json.Marshal(courses)
// 	if err != nil {
// 		fmt.Println("JSON 编码失败", err)
// 		return
// 	}
// 	fmt.Println("JSON 编码后的数据：", string(listData))

// 	var decodedCourses []Course

// 	err = json.Unmarshal(listData, &decodedCourses)
// 	if err != nil {
// 		fmt.Println("JSON解码失败", err)
// 		return
// 	}

// 	for _, course := range decodedCourses {
// 		fmt.Println("json解码数据", course.ID, course.Name, course.Completed)
// 	}

// }
