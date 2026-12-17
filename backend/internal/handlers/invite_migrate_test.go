package handlers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/auth"
	"github.com/meloser815/commission-site/internal/handlers"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/testutil"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func mkAgent(t *testing.T, db *gorm.DB, name string, parent *uint64, level int, rate string) models.Agent {
	t.Helper()
	a := models.Agent{Name: name, ParentID: parent, Level: level, Grade: 1, Status: 1, Rate: decimal.RequireFromString(rate)}
	if err := db.Create(&a).Error; err != nil {
		t.Fatal(err)
	}
	if parent == nil {
		a.Path = fmt.Sprintf("/%d", a.ID)
	} else {
		var p models.Agent
		db.First(&p, *parent)
		a.Path = fmt.Sprintf("%s/%d", p.Path, a.ID)
	}
	db.Model(&a).Update("path", a.Path)
	db.First(&a, a.ID)
	return a
}

func attachAgentUser(t *testing.T, db *gorm.DB, agent *models.Agent, username, invite, rate string) {
	t.Helper()
	hash, _ := auth.HashPassword("agent123")
	u := models.User{Username: username, PasswordHash: hash, DisplayName: agent.Name, Role: "agent", Status: 1}
	if invite != "" {
		c := strings.ToUpper(invite)
		u.InviteCode = &c
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	agent.UserID = &u.ID
	agent.Rate = decimal.RequireFromString(rate)
	db.Model(agent).Updates(map[string]interface{}{"user_id": u.ID, "rate": agent.Rate})
	db.First(agent, agent.ID)
}

func enableInvite(t *testing.T, db *gorm.DB, userID uint64, code string) {
	t.Helper()
	c := strings.ToUpper(code)
	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("invite_code", c).Error; err != nil {
		t.Fatal(err)
	}
}

func TestInviteCodeEnableChangeUniqueAndDisable(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)

	reqMe := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	wMe := httptest.NewRecorder()
	r.ServeHTTP(wMe, reqMe)
	var me map[string]interface{}
	_ = json.Unmarshal(wMe.Body.Bytes(), &me)
	data := me["data"].(map[string]interface{})
	if data["invite_code_enabled"] != false {
		t.Fatalf("default should be disabled: %+v", data)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/profile/invite-code", jsonBody(map[string]interface{}{
		"enabled": true, "invite_code": "ab12cd",
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("enable %d %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	data = me["data"].(map[string]interface{})
	if data["invite_code_enabled"] != true || data["invite_code"] != "AB12CD" {
		t.Fatalf("enabled payload %+v", data)
	}

	hash, _ := auth.HashPassword("x")
	other := models.User{Username: "other", PasswordHash: hash, DisplayName: "其他", Role: "agent", Status: 1}
	db.Create(&other)
	r2 := gin.New()
	ph := &handlers.ProfileHandler{DB: db}
	g := r2.Group("/api")
	g.Use(func(c *gin.Context) {
		c.Set("user_id", other.ID)
		c.Set("username", other.Username)
		c.Set("role", "agent")
		c.Next()
	})
	g.PUT("/profile/invite-code", ph.UpdateInviteCode)
	req2 := httptest.NewRequest(http.MethodPut, "/api/profile/invite-code", jsonBody(map[string]interface{}{
		"enabled": true, "invite_code": "AB12CD",
	}))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req2)
	if w2.Code == 200 {
		t.Fatalf("duplicate invite should fail")
	}

	req3 := httptest.NewRequest(http.MethodPut, "/api/profile/invite-code", jsonBody(map[string]interface{}{
		"enabled": true, "invite_code": "ZZ99YY",
	}))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("change %d %s", w3.Code, w3.Body.String())
	}

	req4 := httptest.NewRequest(http.MethodPut, "/api/profile/invite-code", jsonBody(map[string]interface{}{
		"enabled": false,
	}))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != 200 {
		t.Fatalf("disable %d %s", w4.Code, w4.Body.String())
	}
	var u models.User
	db.First(&u, 1)
	if u.InviteCode != nil {
		t.Fatalf("invite should be nil after disable")
	}
	var logs int64
	db.Model(&models.OperationLog{}).Where("module = ? AND action LIKE ?", "profile", "invite_%").Count(&logs)
	if logs < 3 {
		t.Fatalf("expected invite oplogs, got %d", logs)
	}
}

func TestMigrateInviteAndRateRules(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdminUser(db, "admin123")
	r := setupPersonalRouter(db)

	parent := mkAgent(t, db, "高费率上级", nil, 1, "0.100000")
	child := mkAgent(t, db, "待迁移", &parent.ID, 2, "0.080000")
	low := mkAgent(t, db, "低费率上级", nil, 1, "0.050000")
	attachAgentUser(t, db, &parent, "phigh", "HIGH01", "0.100000")
	attachAgentUser(t, db, &low, "plow", "", "0.050000")

	req := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "plow", "parent_invite_code": "XXXX01",
	}))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == 200 || !strings.Contains(w.Body.String(), "未开启邀请码") {
		t.Fatalf("expect not enabled, got %d %s", w.Code, w.Body.String())
	}

	enableInvite(t, db, *low.UserID, "LOW001")
	req2 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "plow", "parent_invite_code": "LOW001",
	}))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code == 200 || !strings.Contains(w2.Body.String(), "费率") {
		t.Fatalf("expect rate reject, got %d %s", w2.Code, w2.Body.String())
	}
	req2e := httptest.NewRequest(http.MethodPost, "/api/agent-migrations", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "plow", "parent_invite_code": "LOW001",
	}))
	req2e.Header.Set("Content-Type", "application/json")
	w2e := httptest.NewRecorder()
	r.ServeHTTP(w2e, req2e)
	if w2e.Code == 200 {
		t.Fatalf("execute should also reject low rate")
	}

	eq := mkAgent(t, db, "等费率上级", nil, 1, "0.080000")
	attachAgentUser(t, db, &eq, "peq", "EQ0001", "0.080000")
	req3 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "peq", "parent_invite_code": "eq0001",
	}))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("equal rate should allow preview %d %s", w3.Code, w3.Body.String())
	}
	var prev map[string]interface{}
	_ = json.Unmarshal(w3.Body.Bytes(), &prev)
	pdata := prev["data"].(map[string]interface{})
	if pdata["rate_satisfied"] != true {
		t.Fatalf("rate_satisfied %+v", pdata)
	}

	req4 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "peq", "parent_invite_code": "WRONG1",
	}))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code == 200 || !strings.Contains(w4.Body.String(), "不匹配") {
		t.Fatalf("expect mismatch %d %s", w4.Code, w4.Body.String())
	}

	req5 := httptest.NewRequest(http.MethodPost, "/api/agent-migrations/preview", jsonBody(map[string]interface{}{
		"agent_id": child.ID, "parent_username": "no_such", "parent_invite_code": "EQ0001",
	}))
	req5.Header.Set("Content-Type", "application/json")
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, req5)
	if w5.Code == 200 || !strings.Contains(w5.Body.String(), "不存在") {
		t.Fatalf("expect missing account %d %s", w5.Code, w5.Body.String())
	}
}
