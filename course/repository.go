package course

import (
	"strconv"
	"strings"
	"sync"
)

type Repository struct {
	courses []Course
	nextID  int
	mu      sync.Mutex
}

func NewRepository(courses []Course, nextID int) *Repository {
	return &Repository{
		courses: courses,
		nextID:  nextID,
	}
}

// Go 允许不同结构体拥有同名的方法。
// 所以我们可以同时拥有：
// service.Create()
// repo.Create()
func (r *Repository) Create(name string) Course {
	r.mu.Lock()
	defer r.mu.Unlock()

	newCourse := Course{
		ID:        strconv.Itoa(r.nextID),
		Name:      name,
		Completed: false,
	}

	r.courses = append(r.courses, newCourse)
	r.nextID++

	return newCourse
}

func (r *Repository) List(keyword string) []Course {
	r.mu.Lock()
	defer r.mu.Unlock()

	filteredCourses := make([]Course, 0)

	for _, course := range r.courses {
		if strings.Contains(course.Name, keyword) {
			filteredCourses = append(filteredCourses, course)
		}
	}
	return filteredCourses
}

func (r *Repository) GetByID(id string) (Course, bool) {
	// 取得锁，其他使用同一把锁的请求需要等待。
	r.mu.Lock()
	defer r.mu.Unlock()
	return FindByID(r.courses, id)
}

func (r *Repository) UpdateName(id string, name string) (Course, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	currentCourse := FindPointerByID(r.courses, id)
	if currentCourse == nil {
		return Course{}, false
	}

	currentCourse.Name = name
	// 我们返回课程值的副本。这样 Repository 释放锁之后，Handler 仍然可以安全地使用当前结构体中的数据。
	return *currentCourse, true
}

func (r *Repository) Delete(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	remaining, deleted := DeleteByID(r.courses, id)

	if !deleted {
		return false
	}

	r.courses = remaining

	return true
}

func (r *Repository) UpdateCompleted(id string, completed bool) (Course, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	currentCourse := FindPointerByID(r.courses, id)

	if currentCourse == nil {
		return Course{}, false
	}

	currentCourse.Completed = completed

	return *currentCourse, true
}
