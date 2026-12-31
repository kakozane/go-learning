package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"

	course "github.com/kakozane/go-learning/course"
)

// 这里字段使用小写，因为目前只需要在同一个包内访问。
type CourseHandler struct {
	courses   []course.Course
	nextID    int
	coursesMu sync.Mutex
}

// 查询课程列表
func (h *CourseHandler) listCourses(w http.ResponseWriter, r *http.Request) {
	keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))

	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	filteredCourses := make([]course.Course, 0)

	for _, course := range h.courses {
		if strings.Contains(course.Name, keyword) {
			filteredCourses = append(filteredCourses, course)
		}
	}

	resData := Response[[]course.Course]{
		Code:    200,
		Data:    filteredCourses,
		Message: "课程列表获取成功！",
	}

	writeJSON(w, http.StatusOK, resData)
}

// 查询课程详情
func (h *CourseHandler) getCourse(w http.ResponseWriter, r *http.Request) {

	// 取得锁，其他使用同一把锁的请求需要等待。
	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	id := r.PathValue("id")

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
}

// 新增课程
func (h *CourseHandler) createCourse(w http.ResponseWriter, r *http.Request) {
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
	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	currentCourse := course.Course{
		ID:        strconv.Itoa(h.nextID),
		Name:      name,
		Completed: false,
	}

	h.courses = append(h.courses, currentCourse)
	h.nextID++
	// 4. 返回新增的课程
	resData := Response[course.Course]{
		Code:    201,
		Data:    currentCourse,
		Message: "课程创建成功！",
	}

	writeJSON(w, http.StatusCreated, resData)
}

// 修改课程名称
func (h *CourseHandler) updateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req course.Course

	if id == "" {
		writeError(w, http.StatusBadRequest, "id错误或不能为空!")
		return
	}

	decoder := json.NewDecoder(r.Body)

	err := decoder.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, "解码失败")
		return
	}

	name := strings.TrimSpace(req.Name)

	if name == "" {
		writeError(w, http.StatusBadRequest, "课程名称不能为空")
		return
	}

	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	currentCourse := course.FindPointerByID(h.courses, id)

	if currentCourse == nil {
		writeError(w, http.StatusNotFound, "课程不存在")
		return
	}

	currentCourse.Name = name

	resData := Response[course.Course]{
		Code:    200,
		Data:    *currentCourse,
		Message: "修改课程成功！",
	}

	writeJSON(w, http.StatusOK, resData)
}

// 删除课程
func (h *CourseHandler) deleteCourse(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "id错误或不能为空")
		return
	}

	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	remaining, deleted := course.DeleteByID(h.courses, id)

	if !deleted {
		writeError(w, http.StatusNotFound, "课程不存在")
		return
	}

	h.courses = remaining
	// 204 不允许写入响应体
	// writeJSON(w, http.StatusNoContent, nil)
	w.WriteHeader(http.StatusNoContent)

}

// 修改完成状态
func (h *CourseHandler) updateCompleted(w http.ResponseWriter, r *http.Request) {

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

	h.coursesMu.Lock()
	defer h.coursesMu.Unlock()

	c := course.FindPointerByID(h.courses, id)

	if c == nil {
		writeError(w, http.StatusNotFound, "课程不存在")
		return
	}
	// (*c).Completed
	c.Completed = *req.Completed

	resData := Response[course.Course]{
		Code:    200,
		Data:    *c,
		Message: "修改成功",
	}
	writeJSON(w, http.StatusOK, resData)
}
