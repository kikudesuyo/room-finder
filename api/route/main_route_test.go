package route

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kikudesuyo/room-finder/api/service"
	"github.com/kikudesuyo/room-finder/api/testutil"
)

func call(h http.Handler, method, path, body string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAuthRoutes(t *testing.T) {
	t.Cleanup(service.ResetLoginLimiter)
	service.ResetLoginLimiter()
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("APP_PASSWORD", "correct-password")
	h := NewRouter()

	if rec := call(h, "GET", "/api/health", "", nil); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	for _, p := range []string{"/api/auth/me", "/api/searches", "/api/searches/1/offers"} {
		if rec := call(h, "GET", p, "", nil); rec.Code != 401 {
			t.Fatalf("%s: %d", p, rec.Code)
		}
	}
	if rec := call(h, "PUT", "/api/offers/1/mark", `{"mark":"none"}`, map[string]string{"Cookie": "room_finder_session=x"}); rec.Code != 401 {
		t.Fatal(rec.Code)
	}
	if rec := call(h, "POST", "/api/auth/login", `{"password":"wrong"}`, nil); rec.Code != 401 || !strings.Contains(rec.Body.String(), "invalid_credentials") {
		t.Fatal(rec.Code, rec.Body)
	}

	rec := call(h, "POST", "/api/auth/login", `{"password":"correct-password"}`, map[string]string{"X-Forwarded-Proto": "https"})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"authenticated":true`) {
		t.Fatal(rec.Code, rec.Body)
	}
	c := rec.Result().Cookies()[0]
	if c.Name != "room_finder_session" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 30*24*3600 {
		t.Fatalf("%+v", c)
	}
	cookie := map[string]string{"Cookie": c.Name + "=" + c.Value}
	if rec := call(h, "GET", "/api/auth/me", "", cookie); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	if rec := call(h, "POST", "/api/auth/logout", "", cookie); rec.Code != 200 || rec.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal(rec.Code)
	}

	for range 10 {
		call(h, "POST", "/api/auth/login", `{"password":"wrong"}`, nil)
	}
	if rec := call(h, "POST", "/api/auth/login", `{"password":"wrong"}`, nil); rec.Code != 429 || !strings.Contains(rec.Body.String(), "too_many_requests") {
		t.Fatal(rec.Code, rec.Body)
	}
}

const listTools = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

func TestMCPAuth(t *testing.T) {
	h := NewRouter()
	token := strings.Repeat("k", 32)
	for _, bad := range []string{"", strings.Repeat("k", 31)} {
		t.Setenv("MCP_TOKEN", bad)
		if rec := call(h, "POST", "/api/mcp", listTools, map[string]string{"Authorization": "Bearer " + bad}); rec.Code != 404 {
			t.Fatalf("未設定か短いトークンなら無効: %d", rec.Code)
		}
	}
	t.Setenv("MCP_TOKEN", token)
	for _, auth := range []string{"", "Bearer wrong", token, "Basic " + token} {
		if rec := call(h, "POST", "/api/mcp", listTools, map[string]string{"Authorization": auth}); rec.Code != 401 {
			t.Fatalf("%q: %d", auth, rec.Code)
		}
	}
}

func TestMCPTools(t *testing.T) {
	testutil.NewDB(t)
	t.Cleanup(service.ResetLoginLimiter)
	service.ResetLoginLimiter()
	token := strings.Repeat("k", 32)
	t.Setenv("MCP_TOKEN", token)
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("APP_PASSWORD", "correct-password")
	h := NewRouter()

	rpc := func(body string) string {
		rec := call(h, "POST", "/api/mcp", body, map[string]string{"Authorization": "Bearer " + token})
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	tool := func(name, args string) string {
		got := rpc(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, name, args))
		if strings.Contains(got, `"isError":true`) || strings.Contains(got, `"error":{`) {
			t.Fatalf("%s: %s", name, got)
		}
		return got
	}
	list := rpc(listTools)
	for _, name := range []string{"list_searches", "create_search", "list_offers", "record_offers", "mark_ended"} {
		if !strings.Contains(list, `"`+name+`"`) {
			t.Fatal(name, list)
		}
	}
	tool("create_search", `{"prompt":"条件"}`)
	tool("list_searches", `{}`)
	// 何も無いときも配列を返す
	if got := tool("list_offers", `{"search_id":1}`); !strings.Contains(got, `"offers":[]`) {
		t.Fatal(got)
	}

	// 画面 API の上限 (16KB) を超える大きさでも記録できる。null と省略も受け付ける
	offers := make([]string, 50)
	for i := range offers {
		offers[i] = fmt.Sprintf(`{"source_url":"https://example.com/%d","name":null,"checks":[{"condition":"c","matched":true,"evidence":%q}]}`, i, strings.Repeat("根拠", 200))
	}
	offers[49] = `{"source_url":"https://example.com/49","checks":[{"condition":"c"}]}`
	got := tool("record_offers", `{"search_id":1,"offers":[`+strings.Join(offers, ",")+`]}`)
	if !strings.Contains(got, `"created":49`) || !strings.Contains(got, `"index":49`) {
		t.Fatal(got)
	}
	if got := tool("mark_ended", `{"offer_ids":[1,999]}`); !strings.Contains(got, `"not_found_ids":[999]`) {
		t.Fatal(got)
	}
	if got := tool("list_offers", `{"search_id":1}`); !strings.Contains(got, `"status":"ended"`) || !strings.Contains(got, `"mark":"none"`) {
		t.Fatal(got)
	}
	if got := rpc(`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"list_offers","arguments":{"search_id":99}}}`); !strings.Contains(got, "not_found") {
		t.Fatal(got)
	}

	// 画面 API で同じデータが読めて、印を変えられる
	cookie := map[string]string{"Cookie": call(h, "POST", "/api/auth/login", `{"password":"correct-password"}`, nil).Result().Cookies()[0].String()}
	for path, want := range map[string]string{
		"/api/searches":          `"total_count":49`,
		"/api/searches/1/offers": `"data_type":"list"`,
	} {
		if rec := call(h, "GET", path, "", cookie); rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatal(path, rec.Code, rec.Body)
		}
	}
	if rec := call(h, "PUT", "/api/offers/1/mark", `{"mark":"interested"}`, cookie); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"mark":"interested"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	for path, code := range map[string]int{"/api/offers/1/mark": 400, "/api/offers/x/mark": 400, "/api/offers/999/mark": 400} {
		if rec := call(h, "PUT", path, `{"mark":"bad"}`, cookie); rec.Code != code {
			t.Fatal(path, rec.Code)
		}
	}
	if rec := call(h, "PUT", "/api/offers/999/mark", `{"mark":"none"}`, cookie); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
	if rec := call(h, "GET", "/api/searches/99/offers", "", cookie); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
}
