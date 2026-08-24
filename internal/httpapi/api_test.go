package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"hwj-gowork-109/internal/clock"
	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpapi"
	"hwj-gowork-109/internal/logx"
	"hwj-gowork-109/internal/service"
	"hwj-gowork-109/internal/sqlite"
)

// httpEnv HTTP 测试环境。
type httpEnv struct {
	server *httptest.Server
	svc    *service.Service
	clk    *clock.Manual
	db     *sqlite.DB
}

var baseTime = time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)

func newHTTPEnv(t *testing.T) *httpEnv {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clk := clock.NewManual(baseTime)
	svc := service.New(db, clk, logx.Default())
	srv := httpapi.NewServer(svc, db, logx.New(bytes.NewBuffer(nil), logx.LevelError))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &httpEnv{server: ts, svc: svc, clk: clk, db: db}
}

func (e *httpEnv) post(t *testing.T, path string, payload any, headers map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	buf, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, e.server.URL+"/api/v1"+path, bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("构造请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer res.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	return res, body
}

func (e *httpEnv) get(t *testing.T, path string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Get(e.server.URL + path)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer res.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(res.Body).Decode(&body)
	return res, body
}

// setupChain 通过 HTTP 完成到计划批准的链路。
func (e *httpEnv) setupChain(t *testing.T) {
	t.Helper()
	steps := []struct {
		path    string
		payload any
	}{
		{"/lines", map[string]any{"code": "L1", "name": "一号线"}},
		{"/sections", map[string]any{"line_id": 1, "code": "S1", "name": "A-B", "start_km": 0, "end_km": 2.4}},
		{"/power-zones", map[string]any{"line_id": 1, "code": "Z1", "name": "一区"}},
		{"/power-zones/1/sections", map[string]any{"section_id": 1}},
		{"/rule-versions", map[string]any{"line_id": 1, "version_no": "v1", "content": map[string]any{
			"grounding_valid_minutes": 240, "permit_valid_minutes": 120,
			"defect_escalate_hours": 24, "blockade_max_hours": 8,
			"window_max_hours": 12, "grounding_warn_minutes": 30,
		}}},
		{"/rule-versions/1/activate", map[string]any{"actor": "x"}},
		{"/plans", map[string]any{"line_id": 1, "title": "年检", "zone_ids": []int{1}, "section_ids": []int{1}}},
		{"/plans/1/approve", map[string]any{"actor": "主任", "version": 1}},
	}
	for _, step := range steps {
		res, body := e.post(t, step.path, step.payload, nil)
		if res.StatusCode >= 300 {
			t.Fatalf("步骤 %s 失败: %d %v", step.path, res.StatusCode, body)
		}
	}
}

// TestHealthz 健康检查。
func TestHealthz(t *testing.T) {
	e := newHTTPEnv(t)
	res, body := e.get(t, "/healthz")
	if res.StatusCode != 200 || body["status"] != "ok" {
		t.Fatalf("健康检查失败: %d %v", res.StatusCode, body)
	}
}

// TestUnifiedError 统一错误结构。
func TestUnifiedError(t *testing.T) {
	e := newHTTPEnv(t)
	res, body := e.get(t, "/api/v1/lines/999")
	if res.StatusCode != 404 {
		t.Fatalf("应为 404，实际 %d", res.StatusCode)
	}
	errObj, ok := body["error"].(map[string]any)
	if !ok || errObj["code"] != "not_found" {
		t.Fatalf("错误结构不统一: %v", body)
	}
}

// TestIdempotency 幂等键：重放返回首次结果；负载不一致返回 409。
func TestIdempotency(t *testing.T) {
	e := newHTTPEnv(t)
	e.setupChain(t)
	start := e.clk.Now().UnixMilli() + 3600_000
	payload := map[string]any{"plan_id": 1, "zone_id": 1, "start_at": start, "end_at": start + 7200_000}

	res1, body1 := e.post(t, "/windows", payload, map[string]string{"Idempotency-Key": "key-001"})
	if res1.StatusCode != 201 {
		t.Fatalf("首次申请失败: %d %v", res1.StatusCode, body1)
	}
	res2, body2 := e.post(t, "/windows", payload, map[string]string{"Idempotency-Key": "key-001"})
	if res2.StatusCode != 201 {
		t.Fatalf("重放应返回首次状态码，实际 %d", res2.StatusCode)
	}
	if res2.Header.Get("X-Idempotent-Replay") != "true" {
		t.Fatal("重放响应应带 X-Idempotent-Replay 头")
	}
	if body1["id"] != body2["id"] {
		t.Fatalf("重放应返回相同窗口 id: %v vs %v", body1["id"], body2["id"])
	}
	// 窗口总数应为 1（副作用未重复执行）。
	_, list := e.get(t, "/api/v1/windows")
	if int(list["items"].([]any)[0].(map[string]any)["id"].(float64)) != 1 || len(list["items"].([]any)) != 1 {
		t.Fatalf("幂等失效，窗口记录数异常: %v", list)
	}
	// 相同键不同负载 → 409。
	other := map[string]any{"plan_id": 1, "zone_id": 1, "start_at": start + 10_800_000, "end_at": start + 14_400_000}
	res3, _ := e.post(t, "/windows", other, map[string]string{"Idempotency-Key": "key-001"})
	if res3.StatusCode != 409 {
		t.Fatalf("相同键不同负载应为 409，实际 %d", res3.StatusCode)
	}
}

// TestStablePagination 稳定分页：25 条记录按 limit=10 翻页不重不漏。
func TestStablePagination(t *testing.T) {
	e := newHTTPEnv(t)
	res, body := e.post(t, "/lines", map[string]any{"code": "L1", "name": "一号线"}, nil)
	if res.StatusCode != 201 {
		t.Fatalf("建线失败: %v", body)
	}
	for i := 0; i < 25; i++ {
		res, body := e.post(t, "/sections", map[string]any{
			"line_id": 1, "code": fmt.Sprintf("S%02d", i), "name": "区间", "start_km": i, "end_km": i + 1,
		}, nil)
		if res.StatusCode != 201 {
			t.Fatalf("建区间失败: %v", body)
		}
	}
	seen := map[int64]bool{}
	cursor := ""
	pages := 0
	for {
		path := "/api/v1/sections?limit=10"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		_, body := e.get(t, path)
		items := body["items"].([]any)
		for _, it := range items {
			id := int64(it.(map[string]any)["id"].(float64))
			if seen[id] {
				t.Fatalf("分页出现重复记录: %d", id)
			}
			seen[id] = true
		}
		pages++
		if body["has_more"].(bool) {
			cursor = body["next_cursor"].(string)
		} else {
			break
		}
		if pages > 10 {
			t.Fatal("分页次数异常")
		}
	}
	if len(seen) != 25 || pages != 3 {
		t.Fatalf("应为 25 条 3 页，实际 %d 条 %d 页", len(seen), pages)
	}
}

// TestOptimisticLockHTTP 乐观锁冲突返回 409 version_conflict。
func TestOptimisticLockHTTP(t *testing.T) {
	e := newHTTPEnv(t)
	e.setupChain(t)
	res, body := e.post(t, "/plans/1/cancel", map[string]any{"actor": "x", "version": 99}, nil)
	if res.StatusCode != 409 {
		t.Fatalf("应为 409，实际 %d", res.StatusCode)
	}
	errObj := body["error"].(map[string]any)
	if errObj["code"] != "version_conflict" {
		t.Fatalf("应为 version_conflict，实际 %v", errObj)
	}
}

// TestFullChainHTTP 通过 HTTP 走通完整业务链（验收级）。
func TestFullChainHTTP(t *testing.T) {
	e := newHTTPEnv(t)
	e.setupChain(t)
	start := e.clk.Now().UnixMilli() + 3600_000

	_, win := e.post(t, "/windows", map[string]any{
		"plan_id": 1, "zone_id": 1, "start_at": start, "end_at": start + 7200_000}, nil)
	winID := int64(win["id"].(float64))
	res, _ := e.post(t, fmt.Sprintf("/windows/%d/grant", winID),
		map[string]any{"actor": "调度", "impact_confirmed": true, "version": 1}, nil)
	if res.StatusCode != 200 {
		t.Fatal("批准窗口失败")
	}
	res, _ = e.post(t, "/blockades", map[string]any{
		"window_id": winID, "command_no": "BLK-HTTP-1", "issued_by": "电调", "section_ids": []int{1}}, nil)
	if res.StatusCode != 201 {
		t.Fatal("封锁失败")
	}
	res, _ = e.post(t, "/groundings", map[string]any{
		"blockade_id": 1, "section_ids": []int{1}, "points": []string{"K0"}, "verifier": "张三"}, nil)
	if res.StatusCode != 201 {
		t.Fatal("接地失败")
	}
	e.post(t, "/workgroups", map[string]any{
		"window_id": winID, "name": "组1", "leader": "李四", "members": []string{"李四"}}, nil)
	e.post(t, "/workgroups/1/checkins", map[string]any{"member": "李四"}, nil)
	res, _ = e.post(t, "/workgroups/1/finish", map[string]any{"actor": "李四", "version": 1}, nil)
	if res.StatusCode != 200 {
		t.Fatal("完工失败")
	}
	res, _ = e.post(t, "/power-requests", map[string]any{"window_id": winID, "applied_by": "李四"}, nil)
	if res.StatusCode != 201 {
		t.Fatal("送电申请失败")
	}
	res, _ = e.post(t, "/power-requests/1/approve", map[string]any{"reviewer": "周八", "version": 1}, nil)
	if res.StatusCode != 200 {
		t.Fatal("复核失败")
	}
	res, permit := e.post(t, "/groundings/1/remove", map[string]any{"actor": "张三", "version": 1}, nil)
	if res.StatusCode != 200 || permit["status"] != domain.PermitStatusIssued {
		t.Fatalf("撤除接地签发许可失败: %d %v", res.StatusCode, permit)
	}
	// 查询开通缺口应为空。
	_, gaps := e.get(t, fmt.Sprintf("/api/v1/queries/permit-gaps?window_id=%d", winID))
	if gaps["ready"] != true {
		t.Fatalf("应可开通: %v", gaps)
	}
}

// TestPageParamValidation 非法分页参数返回 400。
func TestPageParamValidation(t *testing.T) {
	e := newHTTPEnv(t)
	res, _ := e.get(t, "/api/v1/lines?limit=1000")
	if res.StatusCode != 400 {
		t.Fatalf("limit 越界应为 400，实际 %d", res.StatusCode)
	}
	res, _ = e.get(t, "/api/v1/lines?cursor=abc")
	if res.StatusCode != 400 {
		t.Fatalf("cursor 非法应为 400，实际 %d", res.StatusCode)
	}
}
