package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
)

type CRUDHandler struct {
	DB *gorm.DB
}

func pageParams(c *gin.Context) (int, int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return page, size, (page - 1) * size
}

func (h *CRUDHandler) Merchants(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Merchant{})
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	var total int64
	q.Count(&total)
	var list []models.Merchant
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	Page(c, list, total, page, size)
}

func (h *CRUDHandler) Agents(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Agent{})
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	var total int64
	q.Count(&total)
	var list []models.Agent
	q.Order("level asc, id asc").Offset(offset).Limit(size).Find(&list)

	// 附带父级名
	parentIDs := map[uint64]struct{}{}
	for _, a := range list {
		if a.ParentID != nil {
			parentIDs[*a.ParentID] = struct{}{}
		}
	}
	ids := make([]uint64, 0, len(parentIDs))
	for id := range parentIDs {
		ids = append(ids, id)
	}
	nameMap := map[uint64]string{}
	if len(ids) > 0 {
		var parents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", ids).Find(&parents)
		for _, p := range parents {
			nameMap[p.ID] = p.Name
		}
	}
	type row struct {
		models.Agent
		ParentName string `json:"parent_name"`
	}
	out := make([]row, 0, len(list))
	for _, a := range list {
		r := row{Agent: a}
		if a.ParentID != nil {
			r.ParentName = nameMap[*a.ParentID]
		}
		out = append(out, r)
	}
	Page(c, out, total, page, size)
}

func (h *CRUDHandler) Orders(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Order{})
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("order_no LIKE ?", "%"+kw+"%")
	}
	var total int64
	q.Count(&total)
	var list []models.Order
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)

	mIDs, aIDs := []uint64{}, []uint64{}
	for _, o := range list {
		mIDs = append(mIDs, o.MerchantID)
		if o.AgentID != nil {
			aIDs = append(aIDs, *o.AgentID)
		}
	}
	mMap, aMap := map[uint64]string{}, map[uint64]string{}
	var merchants []models.Merchant
	var agents []models.Agent
	if len(mIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", mIDs).Find(&merchants)
		for _, m := range merchants {
			mMap[m.ID] = m.Name
		}
	}
	if len(aIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", aIDs).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	type row struct {
		models.Order
		MerchantName string `json:"merchant_name"`
		AgentName    string `json:"agent_name"`
	}
	out := make([]row, 0, len(list))
	for _, o := range list {
		r := row{Order: o, MerchantName: mMap[o.MerchantID]}
		if o.AgentID != nil {
			r.AgentName = aMap[*o.AgentID]
		}
		out = append(out, r)
	}
	Page(c, out, total, page, size)
}

func (h *CRUDHandler) Commissions(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.CommissionLedger{})
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	var total int64
	q.Count(&total)
	var list []models.CommissionLedger
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)

	aIDs, mIDs := []uint64{}, []uint64{}
	for _, l := range list {
		aIDs = append(aIDs, l.AgentID)
		mIDs = append(mIDs, l.MerchantID)
	}
	aMap, mMap := map[uint64]string{}, map[uint64]string{}
	var agents []models.Agent
	var merchants []models.Merchant
	if len(aIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", aIDs).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	if len(mIDs) > 0 {
		h.DB.Select("id, name").Where("id IN ?", mIDs).Find(&merchants)
		for _, m := range merchants {
			mMap[m.ID] = m.Name
		}
	}
	for i := range list {
		list[i].AgentName = aMap[list[i].AgentID]
		list[i].MerchantName = mMap[list[i].MerchantID]
	}
	Page(c, list, total, page, size)
}

func (h *CRUDHandler) Settlements(c *gin.Context) {
	page, size, offset := pageParams(c)
	q := h.DB.Model(&models.Settlement{})
	var total int64
	q.Count(&total)
	var list []models.Settlement
	q.Order("id desc").Offset(offset).Limit(size).Find(&list)
	aIDs := []uint64{}
	for _, s := range list {
		aIDs = append(aIDs, s.AgentID)
	}
	aMap := map[uint64]string{}
	if len(aIDs) > 0 {
		var agents []models.Agent
		h.DB.Select("id, name").Where("id IN ?", aIDs).Find(&agents)
		for _, a := range agents {
			aMap[a.ID] = a.Name
		}
	}
	for i := range list {
		list[i].AgentName = aMap[list[i].AgentID]
	}
	Page(c, list, total, page, size)
}

func (h *CRUDHandler) Rules(c *gin.Context) {
	var list []models.CommissionRule
	h.DB.Order("level asc").Find(&list)
	OK(c, list)
}
