package course

import (
	"errors"
	"strings"
)

var ErrCourseNotFound = errors.New("课程不存在")
var ErrCourseNameEmpty = errors.New("课程名称不能为空")

// CourseRepository 规定了 Service 需要的六个方法。只要某个类型拥有这六个方法，并且参数和返回值类型一致，就实现了这个接口。
type CourseRepository interface {
	Create(name string) Course
	List(keyword string) []Course
	GetByID(id string) (Course, bool)
	UpdateName(id string, name string) (Course, bool)
	UpdateCompleted(id string, completed bool) (Course, bool)
	Delete(id string) bool
}

// Service 处理业务规则，通过 CourseRepository 接口读写课程。
type Service struct {
	repo CourseRepository
}

// Go 会自动判断类型是否满足接口。TypeScript 中可以显式声明：
// class Repository implements CourseRepository
// Service 持有接口值，当前传入的具体类型是 *Repository。
// 返回 Service 结构体指针

// courseRepo
//
//	↓
//
// 类型为 *Repository
//
//	↓
//
// 满足 CourseRepository 接口的六个方法
//
//	↓
//
// 可以传入 NewService
//
//	↓
//
// Service 通过接口调用具体方法
func NewService(repo CourseRepository) *Service {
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
	// s.repo     // Service 的 CourseRepository 接口字段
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
