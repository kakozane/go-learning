package course

import (
	"errors"
	"strings"
)

var ErrCourseNotFound = errors.New("课程不存在")
var ErrCourseNameEmpty = errors.New("课程名称不能为空")

// Service 处理业务规则，通过 Repository 读写课程。
type Service struct {
	repo *Repository
}

// 现在 Service 持有一个 Repository 指针。
// 返回 Service 结构体指针
func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

// before
// s := &Service{
// 	Courses: courses,
// 	nextID:  4,
// }

// now
// s := NewService(repo)

// other packages
// s := course.NewService(courseRepo)

// create course
func (s *Service) Create(name string) (Course, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return Course{}, ErrCourseNameEmpty
	}
	// s          // 当前 Service 实例的指针
	// s.repo     // Service 持有的 Repository 指针
	// s.repo.Create(name) // 调用 Repository 的新增方法
	newCourse := s.repo.Create(name)

	return newCourse, nil
}

// course list
func (s *Service) List(keyword string) []Course {
	keyword = strings.TrimSpace(keyword)

	return s.repo.List(keyword)
}

// course detail
func (s *Service) GetByID(id string) (Course, bool) {
	return s.repo.GetByID(id)
}

// update course name by id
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

// delete course by id 删除操作成功后不需要返回课程数据，只需要告诉调用方有没有发生错误。
func (s *Service) Delete(id string) error {
	if !s.repo.Delete(id) {
		return ErrCourseNotFound
	}
	return nil
}

// update course completed status by id
func (s *Service) UpdateCompleted(id string, completed bool) (Course, error) {
	currentCourse, found := s.repo.UpdateCompleted(id, completed)
	if !found {
		return Course{}, ErrCourseNotFound
	}
	return currentCourse, nil
}
