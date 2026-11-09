package main

type ResData struct {
	Code    int      `json:"code"`
	Data    []Course `json:"data"`
	Message string   `json:"message"`
}

type FindCourseResData struct {
	Code    int    `json:"code"`
	Data    Course `json:"data"`
	Message string `json:"message"`
}
