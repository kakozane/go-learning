package course

import (
	"errors"
	"strings"
)

// 首字母大写，可以被其他包访问。
// 首字母小写，只能在当前包内访问。
// 告诉 JSON 编码器使用什么字段名
type Course struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

// FindByID 根据课程 ID 查找课程
func FindByID(courses []Course, id string) (Course, bool) {
	for _, course := range courses {
		if course.ID == id {
			// 结束
			return course, true
		}
	}
	// 没找到的情况
	return Course{}, false
}

func findCourseByName(courses []Course, name string) (Course, bool) {

	for _, course := range courses {
		if course.Name == name {
			return course, true
		}
	}
	return Course{}, false
}

// FindPointerByID 通过 ID 查找课程并返回指向切片元素的指针。
func FindPointerByID(courses []Course, id string) *Course {
	for i := range courses {
		if courses[i].ID == id {
			return &courses[i]
		}
	}
	return nil
}

// updateNameByID 根据课程 ID 更新课程名称
func updateNameByID(courses []Course, id string, newName string) (error, int) {

	name := strings.TrimSpace(newName)

	if name == "" {
		return errors.New("课程名称不能为空"), -1
	}

	for i, course := range courses {
		if course.ID == id {
			courses[i].Name = name
			return nil, i
		}
	}
	return errors.New("课程不存在"), -1
}

// DeleteByID 根据课程 ID 删除课程
func DeleteByID(courses []Course, id string) ([]Course, bool) {

	for i, course := range courses {
		if course.ID == id {
			newCourses := append(courses[:i], courses[i+1:]...)
			return newCourses, true
		}
	}
	return courses, false
}

func completeCourse(course *Course) {
	course.Completed = true
}

func (c *Course) Complete() {
	c.Completed = true
}
