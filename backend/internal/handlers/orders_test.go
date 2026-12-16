package handlers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/handlers"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/meloser815/commission-site/internal/testutil"
	"github.com/shopspring/decimal"
)

func TestOrderListFiltersAndPagination(t *testing.T) {
	db := testutil.OpenTestDB(t)
	testutil.SeedRules(db)
	m1 := models.Merchant{Name: "商户A", CommissionMode: models.ModeAgent, Status: 1}
	m2 := models.Merchant{Name: "商户B", CommissionMode: models.ModeLevel, Status: 1}
	db.Create(&m1)
	db.Create(&m2)
	a := models.Agent{Name: "代理X", Level: 1, Grade: 2, Status: 1}
	db.Create(&a)
	now := time.Now()
	for i := 0; i < 5; i++ {
		mode := models.ModeAgent
		mid := m1.ID
		if i%2 == 0 { mode = models.ModeLevel; mid = m2.ID }
		st := "paid"
		var paid *time.Time
		if i == 4 { st = "pending"; paid = nil } else { paid = &now }
		db.Create(&models.Order{
			OrderNo: fmt.Sprintf("LIST-%d", i), MerchantID: mid, AgentID: &a.ID,
			CommissionMode: mode, Amount: decimal.NewFromInt(100), Status: st, PaidAt: paid,
		})
	}
	r := gin.New()
	h := &handlers.OrderHandler{DB: db}
	r.GET("/api/orders", h.List)
	r.GET("/api/orders/:id", h.Detail)

	req := httptest.NewRequest(http.MethodGet, "/api/orders?page=1&page_size=2&commission_mode=level&status=paid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 { t.Fatalf("%d %s", w.Code, w.Body.String()) }
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]interface{})
	list := data["list"].([]interface{})
	total := data["total"].(float64)
	if total < 1 { t.Fatalf("total %v", total) }
	if len(list) == 0 || len(list) > 2 { t.Fatalf("page size got %d", len(list)) }
	for _, it := range list {
		row := it.(map[string]interface{})
		if row["commission_mode"] != models.ModeLevel {
			t.Fatalf("filter mode failed: %v", row["commission_mode"])
		}
		if row["merchant_name"] == nil || row["merchant_name"] == "" {
			t.Fatalf("missing merchant_name")
		}
	}
}

