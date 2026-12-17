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
	"gorm.io/gorm"
)

func init() { gin.SetMode(gin.TestMode) }

func setupAppRouter(db *gorm.DB) *gin.Engine {
	r := gin.New()
	h := &handlers.ApplicationHandler{DB: db}
	r.POST("/api/merchant-applications", h.Submit)
	admin := r.Group("/api")
	admin.Use(func(c *gin.Context) {
		c.Set("user_id", uint64(1))
		c.Set("role", "admin")
		c.Next()
	})
	admin.GET("/merchant-applications", h.List)
	admin.GET("/merchant-applications/:id", h.Detail)
	admin.POST("/merchant-applications/:id/approve", h.Approve)
	admin.POST("/merchant-applications/:id/reject", h.Reject)
	return r
}

func ensureAdmin(db *gorm.DB) {
	var n int64
	db.Model(&models.User{}).Where("id = 1").Count(&n)
	if n > 0 { return }
	hash, _ := auth.HashPassword("admin123")
	db.Create(&models.User{ID: 1, Username: "admin", PasswordHash: hash, DisplayName: "管理员", Role: "admin", Status: 1})
}

func TestApplicationSubmitApproveReject(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdmin(db)
	db.Create(&models.Agent{Name: "推荐人", Level: 1, Grade: 1, Status: 1})
	r := setupAppRouter(db)

	body := map[string]interface{}{
		"name": "新商户甲", "contact_name": "张三", "contact_phone": "13812345678",
		"referrer_agent_id": 1, "commission_mode": "level", "tg_account": "@test_tg_a", "discount_percent": 50,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/merchant-applications", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("submit status %d body %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	id := uint64(data["id"].(float64))

	// 重复电话 pending 应冲突
	req2 := httptest.NewRequest(http.MethodPost, "/api/merchant-applications", bytes.NewReader(b))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Fatalf("dup submit want 409 got %d", w2.Code)
	}

	// 审核通过
	req3 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/merchant-applications/%d/approve", id), nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != 200 {
		t.Fatalf("approve %d %s", w3.Code, w3.Body.String())
	}
	var app models.MerchantApplication
	db.First(&app, id)
	if app.Status != "approved" || app.MerchantID == nil {
		t.Fatalf("approved app invalid: %+v", app)
	}
	var m models.Merchant
	db.First(&m, *app.MerchantID)
	if m.CommissionMode != models.ModeLevel {
		t.Fatalf("merchant mode want level got %s", m.CommissionMode)
	}

	// 重复审核
	req4 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/merchant-applications/%d/approve", id), nil)
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusConflict {
		t.Fatalf("re-approve want 409 got %d", w4.Code)
	}
}

func TestApplicationReject(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdmin(db)
	r := setupAppRouter(db)
	body, _ := json.Marshal(map[string]string{
		"name": "拒绝商户", "contact_name": "李四", "contact_phone": "13800008888", "commission_mode": "agent", "tg_account": "test_tg_b", "discount_percent": "20",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/merchant-applications", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	id := uint64(resp["data"].(map[string]interface{})["id"].(float64))

	rej, _ := json.Marshal(map[string]string{"reason": "资质不全"})
	req2 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/merchant-applications/%d/reject", id), bytes.NewReader(rej))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != 200 { t.Fatalf("reject %d %s", w2.Code, w2.Body.String()) }
	var app models.MerchantApplication
	db.First(&app, id)
	if app.Status != "rejected" || app.RejectReason != "资质不全" {
		t.Fatalf("reject state %+v", app)
	}
	// 再拒绝应冲突
	req3 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/merchant-applications/%d/reject", id), bytes.NewReader(rej))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusConflict { t.Fatalf("re-reject want 409 got %d", w3.Code) }
}

