package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	DisplayName  string    `gorm:"size:64" json:"display_name"`
	Role         string    `gorm:"size:16" json:"role"`
	Status       int8      `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Merchant struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	UserID       *uint64   `json:"user_id"`
	Name         string    `gorm:"size:128" json:"name"`
	ContactName  string    `gorm:"size:64" json:"contact_name"`
	ContactPhone string    `gorm:"size:32" json:"contact_phone"`
	Status       int8      `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Agent struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	UserID    *uint64   `json:"user_id"`
	ParentID  *uint64   `json:"parent_id"`
	Name      string    `gorm:"size:128" json:"name"`
	Level     int       `gorm:"default:1" json:"level"`
	Path      string    `gorm:"size:512" json:"path"`
	Status    int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Parent    *Agent    `gorm:"-" json:"parent,omitempty"`
	Children  []Agent   `gorm:"-" json:"children,omitempty"`
}

type CommissionRule struct {
	ID          uint64          `gorm:"primaryKey" json:"id"`
	Name        string          `gorm:"size:128" json:"name"`
	Level       int             `json:"level"`
	Rate        decimal.Decimal `gorm:"type:decimal(10,6)" json:"rate"`
	Description string          `gorm:"size:255" json:"description"`
	Status      int8            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Order struct {
	ID         uint64          `gorm:"primaryKey" json:"id"`
	OrderNo    string          `gorm:"size:64;uniqueIndex" json:"order_no"`
	MerchantID uint64          `json:"merchant_id"`
	AgentID    *uint64         `json:"agent_id"`
	Amount     decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Status     string          `gorm:"size:16" json:"status"`
	PaidAt     *time.Time      `json:"paid_at"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	Merchant   *Merchant       `gorm:"-" json:"merchant,omitempty"`
	Agent      *Agent          `gorm:"-" json:"agent,omitempty"`
}

type CommissionLedger struct {
	ID               uint64          `gorm:"primaryKey" json:"id"`
	OrderID          uint64          `json:"order_id"`
	OrderNo          string          `gorm:"size:64" json:"order_no"`
	AgentID          uint64          `json:"agent_id"`
	MerchantID       uint64          `json:"merchant_id"`
	Level            int             `json:"level"`
	Rate             decimal.Decimal `gorm:"type:decimal(10,6)" json:"rate"`
	OrderAmount      decimal.Decimal `gorm:"type:decimal(18,2)" json:"order_amount"`
	CommissionAmount decimal.Decimal `gorm:"type:decimal(18,2)" json:"commission_amount"`
	Status           string          `gorm:"size:16" json:"status"`
	IdempotencyKey   string          `gorm:"size:128;uniqueIndex" json:"idempotency_key"`
	SettledAt        *time.Time      `json:"settled_at"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	AgentName        string          `gorm:"-" json:"agent_name"`
	MerchantName     string          `gorm:"-" json:"merchant_name"`
}

type BalanceLog struct {
	ID           uint64          `gorm:"primaryKey" json:"id"`
	AgentID      uint64          `json:"agent_id"`
	ChangeAmount decimal.Decimal `gorm:"type:decimal(18,2)" json:"change_amount"`
	BalanceAfter decimal.Decimal `gorm:"type:decimal(18,2)" json:"balance_after"`
	BizType      string          `gorm:"size:32" json:"biz_type"`
	BizID        string          `gorm:"size:64" json:"biz_id"`
	Remark       string          `gorm:"size:255" json:"remark"`
	CreatedAt    time.Time       `json:"created_at"`
}

type AgentBalance struct {
	AgentID     uint64          `gorm:"primaryKey" json:"agent_id"`
	Available   decimal.Decimal `gorm:"type:decimal(18,2)" json:"available"`
	Frozen      decimal.Decimal `gorm:"type:decimal(18,2)" json:"frozen"`
	TotalEarned decimal.Decimal `gorm:"type:decimal(18,2)" json:"total_earned"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Settlement struct {
	ID           uint64          `gorm:"primaryKey" json:"id"`
	SettlementNo string          `gorm:"size:64;uniqueIndex" json:"settlement_no"`
	AgentID      uint64          `json:"agent_id"`
	Amount       decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	PeriodStart  time.Time       `gorm:"type:date" json:"period_start"`
	PeriodEnd    time.Time       `gorm:"type:date" json:"period_end"`
	Status       string          `gorm:"size:16" json:"status"`
	PaidAt       *time.Time      `json:"paid_at"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	AgentName    string          `gorm:"-" json:"agent_name"`
}

