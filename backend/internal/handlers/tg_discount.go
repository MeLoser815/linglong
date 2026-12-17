package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

// flexText 接受 JSON 字符串或数字（前端可能以字符串或数字提交优惠比例）
type flexText string

func (f *flexText) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if string(b) == "null" {
		*f = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexText(s)
		return nil
	}
	*f = flexText(string(b))
	return nil
}

var tgRe = regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)
var discountRe = regexp.MustCompile(`^\d{1,3}(\.\d{1,2})?$`)

// normalizeTG 去掉首尾空格与可选的前导 @；返回规范化后的 TG 号
func normalizeTG(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSpace(strings.TrimPrefix(s, "@"))
	if s == "" {
		return "", errors.New("请填写 TG 号")
	}
	if !tgRe.MatchString(s) {
		return "", errors.New("TG 号格式不正确（5–32 位字母、数字或下划线，可带 @）")
	}
	return s, nil
}

// parseDiscountPercent 解析优惠比例：0~100，最多两位小数
func parseDiscountPercent(raw string) (decimal.Decimal, error) {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	if s == "" {
		return decimal.Zero, errors.New("请填写优惠比例")
	}
	if !discountRe.MatchString(s) {
		return decimal.Zero, errors.New("优惠比例需为 0 到 100 的数字，如 50")
	}
	v, err := decimal.NewFromString(s)
	if err != nil || v.IsNegative() || v.GreaterThan(decimal.NewFromInt(100)) {
		return decimal.Zero, errors.New("优惠比例需在 0 到 100 之间")
	}
	return v, nil
}

// formatDiscount 「优惠50%」展示用文本
func formatDiscount(v decimal.Decimal) string {
	return "优惠" + v.String() + "%"
}
