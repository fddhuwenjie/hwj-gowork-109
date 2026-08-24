// Package webui 托管内置操作页面（天窗编排、封锁状态、缺陷复测、送电风险查询）。
package webui

import (
	"embed"
	"net/http"

	"hwj-gowork-109/internal/httpx"
)

//go:embed static
var staticFS embed.FS

// Register 将静态页面挂到路由：页面 /，资源 /static/*。
func Register(r *httpx.Router) {
	r.GET("/", serve("static/index.html", "text/html; charset=utf-8"))
	r.GET("/static/app.css", serve("static/app.css", "text/css; charset=utf-8"))
	r.GET("/static/app.js", serve("static/app.js", "application/javascript; charset=utf-8"))
}

func serve(path, contentType string) httpx.Handler {
	return func(w http.ResponseWriter, req *http.Request) error {
		buf, err := staticFS.ReadFile(path)
		if err != nil {
			return httpx.NotFound("页面资源不存在: " + path)
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf)
		return nil
	}
}
