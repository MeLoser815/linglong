package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/handlers"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/testutil"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func setupPersonalRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	profileH := &handlers.ProfileHandler{DB: db}
	agentH := &handlers.AgentManageHandler{DB: db}
	migH := &handlers.AgentMigrateHandler{DB: db}
	oplogH := &handlers.OperationLogHandler{DB: db}

	authz := r.Group("/api")
	authz.Use(func(c *gin.Context) {
		c.Set("user_id", uint64(1))
		c.Set("username", "admin")
		c.Set("role", "admin")
		c.Next()
	})
	authz.GET("/auth/me", profileH.Me)
	authz.PUT("/profile", profileH.Update)
	authz.PUT("/profile/password", profileH.ChangePassword)
	authz.PUT("/profile/invite-code", profileH.UpdateInviteCode)

	admin := authz.Group("")
	admin.GET("/agents/manage", agentH.List)
	admin.GET("/agents/options", agentH.Options)
	admin.POST("/agents", agentH.Create)
	admin.PUT("/agents/:id", agentH.Update)
	admin.POST("/agents/:id/status", agentH.SetStatus)
	admin.POST("/agent-migrations/preview", migH.Preview)
	admin.POST("/agent-migrations", migH.Execute)
	admin.GET("/agent-migrations", migH.History)
	admin.GET("/operation-logs", oplogH.List)
	return r
}

func ensureAdminUser(db *gorm.DB, password string) models.User {
	hash, _ := auth.HashPassword(password)
	var n int64
	db.Model(&models.User{}).Where("id = 1").Count(&n)
	if n == 0 {
		u := models.User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "平台管理员", Role: "admin", Status: 1}
		db.Create(&u)
		return u
	}
	var u models.User
	db.First(&u, 1)
	db.Model(&u).Updates(map[string]interface{}{"password_hash": hash, "display_name": "平台管理员"})
	db.First(&u, 1)
	return u
}

func jsonBody(v interface{}) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

func TestProfileChangePassword(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)

	// wrong old
	req := httptest.NewRequest(http.MethodPut, "/api/profile/password", jsonBody(map[string]string{
		"old_password": "wrong", "new_password": "newpass1", "confirm_password": "newpass1",
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == 200 {
		t.Fatalf("wrong old password should fail")
	}

	// short new
	req2 := httptest.NewRequest(http.MethodPut, "/api/profile/password", jsonBody(map[string]string{
		"old_password": "admin123", "new_password": "123", "confirm_password": "123",
	}))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code == 200 {
		t.Fatalf("short password should fail")
	}

	// success
	req3 := httptest.NewRequest(http.MethodPut, "/api/profile/password", jsonBody(map[string]string{
		"old_password": "admin123", "new_password": "newpass1", "confirm_password": "newpass1",
	}))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("change password %d %s", w3.Code, w3.Body.String())
	}
	var u models.User
	db.First(&u, 1)
	if !auth.CheckPassword(u.PasswordHash, "newpass1") {
		t.Fatalf("new password not effective")
	}
	if auth.CheckPassword(u.PasswordHash, "admin123") {
		t.Fatalf("old password still works")
	}
	var logs int64
	db.Model(&models.OperationLog{}).Where("module = ? AND action = ?", "profile", "change_password").Count(&logs)
	if logs < 1 {
		t.Fatalf("expected oplog for change_password")
	}

	// update display name
	req4 := httptest.NewRequest(http.MethodPut, "/api/profile", jsonBody(map[string]string{"display_name": "测试管理员"}))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != 200 {
		t.Fatalf("update profile %d %s", w4.Code, w4.Body.String())
	}
	db.First(&u, 1)
	if u.DisplayName != "测试管理员" {
		t.Fatalf("display name not updated: %s", u.DisplayName)
	}
}

func TestAgentCreateUpdateAndStatus(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)

	// create top
	req := httptest.NewRequest(http.MethodPost, "/api/agents", jsonBody(map[string]interface{}{
		"name": "测试总代", "grade": 3, "status": 1,
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("create agent %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	id := uint64(resp["data"].(map[string]interface{})["id"].(float64))
	var a models.Agent
	db.First(&a, id)
	if a.Level != 1 || a.Path != fmt.Sprintf("/%d", id) || a.Grade != 3 {
		t.Fatalf("top agent fields %+v", a)
	}
	if a.UserID == nil || !a.Rate.Equal(decimal.RequireFromString("0.120000")) {
		t.Fatalf("expected account+rate %+v", a)
	}
	var uacc models.User
	db.First(&uacc, *a.UserID)
	if uacc.Username == "" || uacc.Role != "agent" {
		t.Fatalf("agent account %+v", uacc)
	}
	dataRow := resp["data"].(map[string]interface{})
	if dataRow["username"] == nil || dataRow["username"] == "" {
		t.Fatalf("list payload missing username: %+v", dataRow)
	}

	// child
	req2 := httptest.NewRequest(http.MethodPost, "/api/agents", jsonBody(map[string]interface{}{
		"name": "测试区域", "parent_id": id, "grade": 2,
	}))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != 200 {
		t.Fatalf("create child %d %s", w2.Code, w2.Body.String())
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp)
	cid := uint64(resp["data"].(map[string]interface{})["id"].(float64))
	var child models.Agent
	db.First(&child, cid)
	if child.Level != 2 || child.Path != fmt.Sprintf("/%d/%d", id, cid) {
		t.Fatalf("child fields %+v", child)
	}

	// update
	req3 := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/agents/%d", cid), jsonBody(map[string]interface{}{
		"name": "测试区域改名", "grade": 1,
	}))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("update %d %s", w3.Code, w3.Body.String())
	}
	db.First(&child, cid)
	if child.Name != "测试区域改名" || child.Grade != 1 {
		t.Fatalf("update result %+v", child)
	}
	if !child.Rate.Equal(decimal.RequireFromString("0.050000")) {
		t.Fatalf("rate should sync with grade default, got %s", child.Rate)
	}

	// disable
	req4 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/agents/%d/status", id), jsonBody(map[string]int{"status": 0}))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != 200 {
		t.Fatalf("disable %d %s", w4.Code, w4.Body.String())
	}
	db.First(&a, id)
	if a.Status != 0 {
		t.Fatalf("status not disabled")
	}
}

func TestAgentMigrateCycleRejectedAndPathUpdate(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)

	a := mkAgent(t, db, "A总代", nil, 1, "0.120000")
	b := mkAgent(t, db, "B区域", &a.ID, 2, "0.080000")
	c := mkAgent(t, db, "C推广", &b.ID, 3, "0.050000")
	attachAgentUser(t, db, &a, "ta", "AAAA11", "0.120000")
	attachAgentUser(t, db, &b, "tb", "BBBB22", "0.080000")
	attachAgentUser(t, db, &c, "tc", "CCCC33", "0.050000")

	req := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": a.ID, "parent_username": "tc", "parent_invite_code": "CCCC33",
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == 200 {
		t.Fatalf("cycle preview should fail, got %s", w.Body.String())
	}

	reqX := httptest.NewRequest(http.MethodPost, "/api/agent-migrations", jsonBody(map[string]interface{}{
		"agent_id": a.ID, "parent_username": "tc", "parent_invite_code": "cccc33",
	}))
	reqX.Header.Set("Content-Type", "application/json")
	wX := httptest.NewRecorder()
	r.ServeHTTP(wX, reqX)
	if wX.Code == 200 {
		t.Fatalf("cycle execute should fail")
	}

	d := mkAgent(t, db, "D总代", nil, 1, "0.120000")
	attachAgentUser(t, db, &d, "td", "DDDD44", "0.120000")
	req2 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations", jsonBody(map[string]interface{}{
		"agent_id": b.ID, "parent_username": "td", "parent_invite_code": "DDDD44",
	}))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != 200 {
		t.Fatalf("migrate %d %s", w2.Code, w2.Body.String())
	}

	db.First(&b, b.ID)
	db.First(&c, c.ID)
	if b.ParentID == nil || *b.ParentID != d.ID {
		t.Fatalf("B parent want D got %+v", b.ParentID)
	}
	if b.Level != 2 || b.Path != fmt.Sprintf("/%d/%d", d.ID, b.ID) {
		t.Fatalf("B path/level %+v", b)
	}
	if c.Level != 3 || c.Path != fmt.Sprintf("/%d/%d/%d", d.ID, b.ID, c.ID) {
		t.Fatalf("C path/level %+v path=%s", c, c.Path)
	}

	var mig models.AgentMigration
	db.Order("id desc").First(&mig)
	if mig.AgentID != b.ID || mig.AffectedDescendants != 1 {
		t.Fatalf("migration record %+v", mig)
	}
	var logs int64
	db.Model(&models.OperationLog{}).Where("module = ?", "agent_migrate").Count(&logs)
	if logs < 1 {
		t.Fatalf("expected migrate oplog")
	}

	req3 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations", jsonBody(map[string]interface{}{
		"agent_id": c.ID, "migrate_to_top": true,
	}))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("migrate to top %d %s", w3.Code, w3.Body.String())
	}
	db.First(&c, c.ID)
	if c.ParentID != nil || c.Level != 1 || c.Path != fmt.Sprintf("/%d", c.ID) {
		t.Fatalf("C top fields %+v", c)
	}
}

func TestOperationLogList(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)
	db.Create(&models.OperationLog{OperatorID: 1, OperatorName: "平台管理员", Module: "auth", Action: "login", Target: "admin", Detail: "登录成功", IP: "127.0.0.1"})
	req := httptest.NewRequest(http.MethodGet, "/api/operation-logs?module=auth", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("list logs %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	total := resp["data"].(map[string]interface{})["total"].(float64)
	if total < 1 {
		t.Fatalf("expected logs")
	}
}
