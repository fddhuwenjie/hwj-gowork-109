package httpx

import (
	"fmt"
	"net/http"
	"strconv"
)

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// Page 分页请求。
type Page struct {
	Cursor int64
	Limit  int
}

// ParsePage 解析游标分页参数，limit 默认 20，范围 1..100。
func ParsePage(r *http.Request) (Page, error) {
	p := Page{Limit: 20}
	q := r.URL.Query()
	if s := q.Get("cursor"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 0 {
			return p, Validation("cursor 非法")
		}
		p.Cursor = n
	}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return p, Validation("limit 必须在 1..100 之间")
		}
		p.Limit = n
	}
	return p, nil
}

// ListResult 稳定分页响应。
type ListResult[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// NewListResult 依据取回的多一条记录计算分页结果。
// items 应已按 id 升序排列，fetch 时取 limit+1 条。
func NewListResult[T any](items []T, limit int, idOf func(T) int64) ListResult[T] {
	res := ListResult[T]{Items: items}
	if len(items) > limit {
		res.Items = items[:limit]
		res.HasMore = true
		res.NextCursor = strconv.FormatInt(idOf(items[limit-1]), 10)
	}
	return res
}

// QueryInt64 解析可选 int64 查询参数，空返回 0。
func QueryInt64(r *http.Request, name string) (int64, error) {
	s := r.URL.Query().Get(name)
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, Validation(name + " 非法")
	}
	return n, nil
}

// QueryString 读取可选字符串查询参数。
func QueryString(r *http.Request, name string) string {
	return r.URL.Query().Get(name)
}
