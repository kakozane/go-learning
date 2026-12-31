package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Task struct {
	Title string
	Done  bool
}

type Completer interface {
	Complete()
}

func main() {

	courses := []Course{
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

	nextID := 4
	var coursesMu sync.Mutex

	mux := http.NewServeMux()

	mux.HandleFunc("GET /courses", func(w http.ResponseWriter, r *http.Request) {
		// 取得锁，其他使用同一把锁的请求需要等待。
		coursesMu.Lock()
		defer coursesMu.Unlock()
		keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))
		filteredCourses := make([]Course, 0)
		// 把返回的切片重新赋值给 filteredCourses，这样它的长度等信息才会更新。这个和你之前写的添加课程一样：
		for _, course := range courses {
			if strings.Contains(course.Name, keyword) {
				filteredCourses = append(filteredCourses, course)
			}
		}

		resData := Response[[]Course]{
			Code:    200,
			Data:    filteredCourses,
			Message: "请求成功！",
		}

		writeJSON(w, http.StatusOK, resData)
	})

	mux.HandleFunc("GET /courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		// 取得锁，其他使用同一把锁的请求需要等待。
		coursesMu.Lock()
		defer coursesMu.Unlock()
		// 处理获取特定课程的逻辑
		id := r.PathValue("id")

		course, found := findCourseByID(courses, id)

		if !found {
			writeError(w, http.StatusNotFound, "课程不存在")
			return
		}

		resData := Response[Course]{
			Code:    200,
			Data:    course,
			Message: "请求成功！",
		}

		writeJSON(w, http.StatusOK, resData)

	})

	mux.HandleFunc("POST /courses", func(w http.ResponseWriter, r *http.Request) {
		// 1. 将请求体中的 JSON 解码到 req

		// var req CreateCourseRequest

		req := CreateCourseRequest{}

		// err := json.NewDecoder(r.Body).Decode(&req)
		// 用变量保存这个解码器
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&req)

		if err != nil {
			writeError(w, http.StatusBadRequest, "请求体必须是合法的课程 JSON")
			return
		}
		// 2. 校验课程名称
		name := strings.TrimSpace(req.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "课程名称不能为空")
			return
		}
		// 3. 修改共享数据前先加锁
		coursesMu.Lock()
		defer coursesMu.Unlock()

		course := Course{
			ID:        strconv.Itoa(nextID),
			Name:      name,
			Completed: false,
		}

		courses = append(courses, course)
		nextID++
		// 4. 返回新增的课程
		resData := Response[Course]{
			Code:    201,
			Data:    course,
			Message: "课程创建成功！",
		}

		writeJSON(w, http.StatusCreated, resData)
	})

	// 修改课程名称
	mux.HandleFunc("PATCH /courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		if id == "" {
			writeError(w, http.StatusBadRequest, "id错误")
			return
		}

		var req Course

		Decoder := json.NewDecoder(r.Body)

		err := Decoder.Decode(&req)

		if err != nil {
			writeError(w, http.StatusBadRequest, "解码失败")
			return
		}

		name := strings.TrimSpace(req.Name)

		if name == "" {
			writeError(w, http.StatusBadRequest, "课程名称不能为空")
			return
		}

		coursesMu.Lock()
		defer coursesMu.Unlock()

		currentCourse := findCoursePointerByID(courses, id)

		if currentCourse == nil {
			writeError(w, http.StatusNotFound, "课程不存在")
			return
		}

		currentCourse.Name = name

		resData := Response[Course]{
			Code:    200,
			Data:    *currentCourse,
			Message: "修改成功",
		}

		writeJSON(w, http.StatusOK, resData)
	})

	// 删除课程
	mux.HandleFunc("DELETE /courses/{id}", func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		if id == "" {
			writeError(w, http.StatusBadRequest, "id错误或不能为空")
			return
		}

		coursesMu.Lock()
		defer coursesMu.Unlock()

		remaining, deleted := deleteCourseByID(courses, id)

		if !deleted {
			writeError(w, http.StatusNotFound, "课程不存在")
			return
		}

		courses = remaining
		// 204 不允许写入响应体
		// writeJSON(w, http.StatusNoContent, nil)
		w.WriteHeader(http.StatusNoContent)

	})

	// 修改课程完成状态
	mux.HandleFunc("PATCH /courses/{id}/completed", func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		// var course Course
		req := UpdateCourseCompletedRequest{}

		decoder := json.NewDecoder(r.Body)

		err := decoder.Decode(&req)

		if err != nil {
			writeError(w, http.StatusBadRequest, "请求数据格式错误")
			return
		}

		if req.Completed == nil {
			writeError(w, http.StatusBadRequest, "必须提供完成状态")
			return
		}
		if id == "" {
			writeError(w, http.StatusBadRequest, "id不存在或者错误")
			return
		}

		coursesMu.Lock()
		defer coursesMu.Unlock()

		c := findCoursePointerByID(courses, id)

		if c == nil {
			writeError(w, http.StatusNotFound, "课程不存在")
			return
		}
		// (*c).Completed
		c.Completed = *req.Completed

		resData := Response[Course]{
			Code:    200,
			Data:    *c,
			Message: "修改成功",
		}
		writeJSON(w, http.StatusOK, resData)
	})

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
