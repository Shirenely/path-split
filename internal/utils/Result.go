package utils

import (
	"changeme/internal/types"
	"net/http"
)

type Type interface {
	types.Config | []types.Config | types.ListenPort | ~bool | any | types.Listen | types.Log | []types.Log |
		types.LogColumn | []types.LogColumn | types.ReleaseInfo | ~string | types.DownloadResult
}
type Result[T Type] struct {
	Data    T
	Code    int
	Message string
}

func Success[T Type](data T, message string) Result[T] {
	return Result[T]{
		Data:    data,
		Code:    http.StatusOK,
		Message: message,
	}
}

func Error[T Type](code int, message string) Result[T] {
	return Result[T]{
		Data:    *new(T),
		Code:    code,
		Message: message,
	}
}
