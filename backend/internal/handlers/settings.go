package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/meloser815/commission-site/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SettingsHandler struct {
	DB *gorm.DB
}

func getSettingDecimal(db *gorm.DB, key, fallback string) decimal.Decimal {
	var s models.SystemSetting
	if err := db.Where("setting_key = ?", key).First(&s).Error; err != nil {
		return decimal.RequireFromString(fallback)
	}
	v, err := decimal.NewFromString(strings.TrimSpace(s.SettingValue))
	if err != nil {
		return decimal.RequireFromString(fallback)
	}
	return v
}

func upsertSetting(db *gorm.DB, key, value, desc string) error {
	var s models.SystemSetting
	err := db.Where("setting_key = ?", key).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return db.Create(&models.SystemSetting{
			SettingKey: key, SettingValue: value, Description: desc,
		}).Error
	}
	if err != nil {
		return err
	}
	s.SettingValue = value
	if desc != "" {
		s.Description = desc
	}
	return db.Save(&s).Error
}

func GetGlobalMarkupRate(db *gorm.DB) decimal.Decimal {
	return getSettingDecimal(db, models.SettingGlobalMarkupRate, "0.300000")
}

func GetPlatformDefaultAgentRate(db *gorm.DB) decimal.Decimal {
	return getSettingDecimal(db, models.SettingPlatformDefaultAgentRate, "0.200000")
}

// EffectiveMarkup 供货商生效加价：单独加价优先，否则统一加价
func EffectiveMarkup(merchant *models.Merchant, global decimal.Decimal) (decimal.Decimal, string) {
	if merchant != nil && merchant.MarkupRate != nil {
		return *merchant.MarkupRate, "merchant_markup"
	}
	return global, "global_markup"
}

// ComputeSellPrice 售价优先级：指定价格 > 单独加价 > 统一加价
func ComputeSellPrice(cost decimal.Decimal, specified *decimal.Decimal, merchantMarkup *decimal.Decimal, globalMarkup decimal.Decimal) (sell decimal.Decimal, source string, effectiveMarkup decimal.Decimal) {
	if specified != nil {
		return *specified, "specified", decimal.Zero
	}
	effectiveMarkup = globalMarkup
	source = "global_markup"
	if merchantMarkup != nil {
		effectiveMarkup = *merchantMarkup
		source = "merchant_markup"
	}
	sell = cost.Mul(decimal.NewFromInt(1).Add(effectiveMarkup)).Round(2)
	return sell, source, effectiveMarkup
}

type settingsResp struct {
	GlobalMarkupRate         string `json:"global_markup_rate"`
	PlatformDefaultAgentRate string `json:"platform_default_agent_rate"`
}

func (h *SettingsHandler) Get(c *gin.Context) {
	OK(c, settingsResp{
		GlobalMarkupRate:         formatRatePercent(GetGlobalMarkupRate(h.DB)),
		PlatformDefaultAgentRate: formatRatePercent(GetPlatformDefaultAgentRate(h.DB)),
	})
}

type settingsUpdateReq struct {
	GlobalMarkupRate         *string `json:"global_markup_rate"`
	PlatformDefaultAgentRate *string `json:"platform_default_agent_rate"`
}

func parseRateText(text string) (decimal.Decimal, error) {
	text = strings.TrimSpace(text)
	v, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Zero, fmt.Errorf("请填写 0 到 1 之间的小数，如 0.3")
	}
	if v.IsNegative() || v.GreaterThan(decimal.NewFromInt(1)) {
		return decimal.Zero, fmt.Errorf("请填写 0 到 1 之间的小数，如 0.3")
	}
	return v, nil
}

func (h *SettingsHandler) Update(c *gin.Context) {
	var req settingsUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, "参数无效")
		return
	}
	if req.GlobalMarkupRate == nil && req.PlatformDefaultAgentRate == nil {
		Fail(c, http.StatusBadRequest, "请至少提供一项配置")
		return
	}
	details := []string{}
	if req.GlobalMarkupRate != nil {
		v, err := parseRateText(*req.GlobalMarkupRate)
		if err != nil {
			Fail(c, http.StatusBadRequest, "统一加价"+err.Error())
			return
		}
		if err := upsertSetting(h.DB, models.SettingGlobalMarkupRate, v.StringFixed(6), "供货商统一加价率，默认 0.3（即 30%）"); err != nil {
			Fail(c, http.StatusInternalServerError, "保存统一加价失败")
			return
		}
		details = append(details, "统一加价="+formatRatePercent(v))
	}
	if req.PlatformDefaultAgentRate != nil {
		v, err := parseRateText(*req.PlatformDefaultAgentRate)
		if err != nil {
			Fail(c, http.StatusBadRequest, "默认代理费率"+err.Error())
			return
		}
		if err := upsertSetting(h.DB, models.SettingPlatformDefaultAgentRate, v.StringFixed(6), "平台管理员直属下级代理默认费率"); err != nil {
			Fail(c, http.StatusInternalServerError, "保存默认代理费率失败")
			return
		}
		details = append(details, "平台默认代理费率="+formatRatePercent(v))
	}
	WriteOpLog(h.DB, c, "settings", "update", "系统配置", strings.Join(details, "；"))
	h.Get(c)
}
