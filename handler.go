package main

import (
	"encoding/json"
	"errors"
	"net/http"

	course "github.com/kakozane/go-learning/course"
)

// 这里字段使用小写，因为目前只需要在同一个包内访问。
type CourseHandler struct {
	service *course.Service
}

// CourseHandler
// └── service → Service → repo → Repository
//                                   ├── courses
//                                   ├── nextID
//                                   └── mu
// Handler 通过 Service 的导出方法操作课程，不能直接访问上面的私有字段。

// 新增课程
func (h *CourseHandler) createCourse(w http.ResponseWriter, r *http.Request) {
	// 1. 解析请求体
	req := CreateCourseRequest{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, "请求体必须是合法的课程 JSON")
		return
	}

	// 2. 调用 Service 创建课程
	// 之前的名称校验、加锁、生成 ID、追加切片等操作，现在全部由这一行调用完成。
	currentCourse, err := h.service.Create(req.Name)

	// err.Error()它可以获取错误对象中的错误描述字符串，也就是 Service 中定义的 "课程名称不能为空"。
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 3. 返回响应
	resData := Response[course.Course]{
		Code:    201,
		Data:    currentCourse,
		Message: "课程创建成功！",
	}

	writeJSON(w, http.StatusCreated, resData)
}

// 查询课程列表
func (h *CourseHandler) listCourses(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")

	filteredCourses := h.service.List(keyword)

	resData := Response[[]course.Course]{
		Code:    200,
		Data:    filteredCourses,
		Message: "课程列表获取成功！",
	}

	writeJSON(w, http.StatusOK, resData)
}

// 查询课程详情
func (h *CourseHandler) getCourse(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	currentCourse, found := h.service.GetByID(id)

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

// 修改课程名称
func (h *CourseHandler) updateCourse(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req course.Course

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, "解码失败")
		return
	}

	currentCourse, err := h.service.UpdateName(id, req.Name)

	if err != nil {
		// 用于判断当前错误是否匹配预先定义的“课程不存在”错误，也支持检查被包装的错误。
		if errors.Is(err, course.ErrCourseNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resData := Response[course.Course]{
		Code:    200,
		Data:    currentCourse,
		Message: "修改课程成功！",
	}

	writeJSON(w, http.StatusOK, resData)
}

// 删除课程
func (h *CourseHandler) deleteCourse(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	err := h.service.Delete(id)

	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// 修改完成状态
func (h *CourseHandler) updateCompleted(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	req := UpdateCourseCompletedRequest{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, "请求数据格式错误")
		return
	}
	//这里需要注意，为什么 req.Completed == nil 仍然放在 Handler 中？

	//因为它负责判断客户端是否提供了这个 JSON 字段。确认提供后，传给 Service 的就是普通 bool 类型。
	if req.Completed == nil {
		writeError(w, http.StatusBadRequest, "必须提供完成状态")
		return
	}

	currentCourse, err := h.service.UpdateCompleted(id, *req.Completed)

	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	resData := Response[course.Course]{
		Code:    200,
		Data:    currentCourse,
		Message: "修改成功",
	}

	writeJSON(w, http.StatusOK, resData)
}
