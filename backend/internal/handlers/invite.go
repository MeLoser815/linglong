package handlers

import (
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

var inviteCodePattern = regexp.MustCompile(`^[A-Z0-9]{4,20}$`)

func normalizeInviteCode(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func validInviteCode(s string) bool {
	return inviteCodePattern.MatchString(s)
}

func defaultRateForGrade(grade int) decimal.Decimal {
	switch grade {
	case 2:
		return decimal.RequireFromString("0.080000")
	case 3:
		return decimal.RequireFromString("0.120000")
	default:
		return decimal.RequireFromString("0.050000")
	}
}

func rateEqual(a, b decimal.Decimal) bool {
	return a.Equal(b)
}

func formatRatePercent(r decimal.Decimal) string {
	s := r.StringFixed(6)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-" {
		return "0"
	}
	return s
}
