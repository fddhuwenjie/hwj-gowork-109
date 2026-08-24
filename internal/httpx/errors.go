package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
)

// APIError 统一 API 错误。
type APIError struct {
	HTTPStatus int            `json:"-"`
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	Details    map[string]any `json:"details,omitempty"`
}

// Error 实现 error。
func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// WithDetails 附加错误细节。
func (e *APIError) WithDetails(d map[string]any) *APIError {
	e.Details = d
	return e
}

// Validation 400 参数校验失败。
func Validation(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusBadRequest, Code: "validation", Message: msg}
}

// Validationf 带格式化的 400。
func Validationf(format string, args ...any) *APIError {
	return &APIError{HTTPStatus: http.StatusBadRequest, Code: "validation", Message: sprintf(format, args...)}
}

// NotFound 404 资源不存在。
func NotFound(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusNotFound, Code: "not_found", Message: msg}
}

// StateConflict 409 状态机非法转换。
func StateConflict(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusConflict, Code: "state_conflict", Message: msg}
}

// VersionConflict 409 乐观锁冲突。
func VersionConflict(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusConflict, Code: "version_conflict", Message: msg}
}

// RuleViolation 409 业务规则不满足。
func RuleViolation(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusConflict, Code: "rule_violation", Message: msg}
}

// IdempotencyConflict 409 幂等键负载不一致。
func IdempotencyConflict(msg string) *APIError {
	return &APIError{HTTPStatus: http.StatusConflict, Code: "idempotency_conflict", Message: msg}
}

// Internal 500 内部错误。
func Internal(err error) *APIError {
	return &APIError{HTTPStatus: http.StatusInternalServerError, Code: "internal", Message: err.Error()}
}

type errorBody struct {
	Error *APIError `json:"error"`
}

// WriteError 将 error 渲染为统一错误响应。
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		apiErr = Internal(err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(apiErr.HTTPStatus)
	_ = json.NewEncoder(w).Encode(errorBody{Error: apiErr})
}

// WriteJSON 输出成功响应。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
