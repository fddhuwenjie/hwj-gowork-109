// Package httpx 提供 HTTP 基础设施：轻量路由、统一错误、分页与中间件。
package httpx

import (
	"net/http"
	"strconv"
	"strings"
)

// Handler 业务处理器，返回 error 由框架统一渲染。
type Handler func(w http.ResponseWriter, r *http.Request) error

type route struct {
	method  string
	pattern string
	segs    []string
	handler Handler
}

// Router 轻量路由器，支持 /path/{id} 形式的路径参数。
type Router struct {
	routes []route
	mw     []Middleware
}

// NewRouter 创建路由器。
func NewRouter() *Router { return &Router{} }

// Use 注册全局中间件。
func (rt *Router) Use(mw Middleware) { rt.mw = append(rt.mw, mw) }

// Handle 注册路由，pattern 形如 "POST /api/v1/lines/{id}/approve"。
func (rt *Router) Handle(pattern string, h Handler) {
	parts := strings.SplitN(pattern, " ", 2)
	method, path := parts[0], parts[1]
	rt.routes = append(rt.routes, route{
		method:  method,
		pattern: pattern,
		segs:    splitPath(path),
		handler: h,
	})
}

// GET 注册 GET 路由。
func (rt *Router) GET(path string, h Handler) { rt.Handle("GET "+path, h) }

// POST 注册 POST 路由。
func (rt *Router) POST(path string, h Handler) { rt.Handle("POST "+path, h) }

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// PathParam 读取路径参数。
func PathParam(r *http.Request, name string) string {
	if v := r.Context().Value(ctxKeyParams); v != nil {
		return v.(map[string]string)[name]
	}
	return ""
}

// PathParamID 读取路径参数并解析为 int64，失败返回 0 与 false。
func PathParamID(r *http.Request, name string) (int64, bool) {
	s := PathParam(r, name)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// ServeHTTP 实现 http.Handler。
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	segs := splitPath(r.URL.Path)
	for _, ro := range rt.routes {
		if ro.method != r.Method {
			continue
		}
		params, ok := match(ro.segs, segs)
		if !ok {
			continue
		}
		h := applyMiddleware(ro.handler, rt.mw)
		ctx := withParams(r.Context(), params)
		if err := h(w, r.WithContext(ctx)); err != nil {
			WriteError(w, r, err)
		}
		return
	}
	WriteError(w, r, NotFound("资源不存在: "+r.Method+" "+r.URL.Path))
}

func match(pat, got []string) (map[string]string, bool) {
	if len(pat) != len(got) {
		return nil, false
	}
	params := map[string]string{}
	for i, p := range pat {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			params[p[1:len(p)-1]] = got[i]
			continue
		}
		if p != got[i] {
			return nil, false
		}
	}
	return params, true
}
