package course

import (
	"errors"
	"strconv"
	"strings"
	"sync"
)

var ErrCourseNotFound = errors.New("课程不存在")
var ErrCourseNameEmpty = errors.New("课程名称不能为空")

// Service 管理课程数据和业务规则，字段仅在 course 包内可见。
type Service struct {
	courses []Course
	nextID  int
	mu      sync.Mutex
}

// 返回 Service 结构体指针
func NewService(courses []Course, nextID int) *Service {
	// &Service{}	创建结构体并取得地址
	return &Service{
		courses: courses,
		nextID:  nextID,
	}
}

// before
// s := &Service{
// 	Courses: courses,
// 	nextID:  4,
// }

// now
// s := NewService(courses, 4)

// other packages
// s := course.NewService(courses, 4)

// create course
func (s *Service) Create(name string) (Course, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Course{}, ErrCourseNameEmpty
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	newCourse := Course{
		ID:        strconv.Itoa(s.nextID),
		Name:      name,
		Completed: false,
	}

	s.courses = append(s.courses, newCourse)
	s.nextID++

	return newCourse, nil
}

// course list
func (s *Service) List(keyword string) []Course {
	keyword = strings.TrimSpace(keyword)

	s.mu.Lock()
	defer s.mu.Unlock()

	filteredCourses := make([]Course, 0)

	for _, course := range s.courses {
		if strings.Contains(course.Name, keyword) {
			filteredCourses = append(filteredCourses, course)
		}
	}
	return filteredCourses
}

// course detail
func (s *Service) GetByID(id string) (Course, bool) {

	// 取得锁，其他使用同一把锁的请求需要等待。
	s.mu.Lock()
	defer s.mu.Unlock()
	return FindByID(s.courses, id)

}

// update course name by id
func (s *Service) UpdateName(id string, name string) (Course, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return Course{}, ErrCourseNameEmpty
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	currentCourse := FindPointerByID(s.courses, id)
	if currentCourse == nil {
		return Course{}, ErrCourseNotFound
	}

	currentCourse.Name = name
	// 我们返回课程值的副本。这样 Service 释放锁之后，Handler 仍然可以安全地使用当前结构体中的数据。
	return *currentCourse, nil
}

// delete course by id 删除操作成功后不需要返回课程数据，只需要告诉调用方有没有发生错误。
func (s *Service) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	remaining, deleted := DeleteByID(s.courses, id)

	if !deleted {
		return ErrCourseNotFound
	}

	s.courses = remaining

	return nil
}

// update course completed status by id
func (s *Service) UpdateCompleted(id string, completed bool) (Course, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentCourse := FindPointerByID(s.courses, id)

	if currentCourse == nil {
		return Course{}, ErrCourseNotFound
	}

	currentCourse.Completed = completed

	return *currentCourse, nil
}
