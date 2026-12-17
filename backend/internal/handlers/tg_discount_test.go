package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/handlers"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/testutil"
)

func postJSON(r *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestApplicationTGDiscount(t *testing.T) {
	db := testutil.OpenTestDB(t)
	ensureAdmin(db)
	r := setupAppRouter(db)
	mh := &handlers.MerchantHandler{DB: db}
	r.POST("/api/merchants", mh.Create)

	base := func(phone string) map[string]interface{} {
		return map[string]interface{}{"name": "TG供货商", "contact_name": "王五", "contact_phone": phone, "commission_mode": "agent"}
	}
	bad := []map[string]interface{}{
		{"tg_account": "", "discount_percent": 50},
		{"tg_account": "ab", "discount_percent": 50},
		{"tg_account": "bad name!", "discount_percent": 50},
		{"tg_account": "@shop_tg01"},
		{"tg_account": "@shop_tg01", "discount_percent": 101},
		{"tg_account": "@shop_tg01", "discount_percent": -1},
		{"tg_account": "@shop_tg01", "discount_percent": "abc"},
	}
	for i, extra := range bad {
		body := base(fmt.Sprintf("1390000%04d", i))
		for k, v := range extra {
			body[k] = v
		}
		if w := postJSON(r, "/api/merchant-applications", body); w.Code != http.StatusBadRequest {
			t.Fatalf("case %d want 400 got %d %s", i, w.Code, w.Body.String())
		}
	}

	body := base("13855550001")
	body["tg_account"] = " @shop_tg01 "
	body["discount_percent"] = "50"
	w := postJSON(r, "/api/merchant-applications", body)
	if w.Code != 200 {
		t.Fatalf("submit %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	id := uint64(resp["data"].(map[string]interface{})["id"].(float64))
	var app models.MerchantApplication
	db.First(&app, id)
	if app.TGAccount == nil || *app.TGAccount != "shop_tg01" {
		t.Fatalf("tg not stored: %+v", app.TGAccount)
	}
	if app.DiscountPercent == nil || app.DiscountPercent.String() != "50" {
		t.Fatalf("discount not stored: %+v", app.DiscountPercent)
	}

	if w := postJSON(r, fmt.Sprintf("/api/merchant-applications/%d/approve", id), nil); w.Code != 200 {
		t.Fatalf("approve %d %s", w.Code, w.Body.String())
	}
	db.First(&app, id)
	var m models.Merchant
	db.First(&m, *app.MerchantID)
	if m.TGAccount == nil || *m.TGAccount != "shop_tg01" || m.DiscountPercent == nil || m.DiscountPercent.String() != "50" {
		t.Fatalf("merchant not copied: %+v %+v", m.TGAccount, m.DiscountPercent)
	}

	// 手动添加：可选
	w = postJSON(r, "/api/merchants", map[string]interface{}{
		"name": "手动TG", "contact_name": "赵六", "contact_phone": "13855550002",
		"tg_account": "@manual_tg", "discount_percent": 30.5,
	})
	if w.Code != 200 {
		t.Fatalf("manual %d %s", w.Code, w.Body.String())
	}
	var mm models.Merchant
	db.Where("name = ?", "手动TG").First(&mm)
	if mm.TGAccount == nil || *mm.TGAccount != "manual_tg" || mm.DiscountPercent == nil || mm.DiscountPercent.String() != "30.5" {
		t.Fatalf("manual fields: %+v %+v", mm.TGAccount, mm.DiscountPercent)
	}
	w = postJSON(r, "/api/merchants", map[string]interface{}{"name": "手动无TG", "contact_name": "赵六", "contact_phone": "13855550003"})
	if w.Code != 200 {
		t.Fatalf("manual optional %d %s", w.Code, w.Body.String())
	}
}
