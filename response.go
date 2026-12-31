package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// type ResData struct {
// 	Code    int      `json:"code"`
// 	Data    []Course `json:"data"`
// 	Message string   `json:"message"`
// }

// type FindCourseResData struct {
// 	Code    int    `json:"code"`
// 	Data    Course `json:"data"`
// 	Message string `json:"message"`
// }

// type ErrorResponse struct {
// 	Code    int    `json:"code"`
// 	Message string `json:"message"`
// 	Data    any    `json:"data"`
// }

type Response[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Message string `json:"message"`
}

// any 可以接收不同类型的值，因此你既可以传列表响应 Response[[]Course]，也可以传详情响应 Response[Course]。
// 但 any 不保证数据一定能编码成 JSON，所以仍然需要检查 json.Marshal 的错误。
func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "响应数据编码失败", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_, err = w.Write(data)
	if err != nil {
		log.Println("响应写入失败", err)
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	resData := Response[any]{
		Code:    statusCode,
		Message: message,
		Data:    nil,
	}
	writeJSON(w, statusCode, resData)
}
