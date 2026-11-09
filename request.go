package main

type CreateCourseRequest struct {
	Name string `json:"name"`
}

type UpdateCourseCompletedRequest struct {
	Completed *bool `json:"completed"`
}
