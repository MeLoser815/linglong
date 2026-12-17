package models

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	ModeAgent = "agent" // 代理模式：按上下级链路距离分佣
	ModeLevel = "level" // 等级模式：按代理自身等级分佣

	SettingGlobalMarkupRate         = "global_markup_rate"
	SettingPlatformDefaultAgentRate = "platform_default_agent_rate"
)

type User struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	DisplayName  string    `gorm:"size:64" json:"display_name"`
	Role         string    `gorm:"size:16" json:"role"`
	Status       int8      `gorm:"default:1" json:"status"`
	InviteCode   *string   `gorm:"size:20;uniqueIndex" json:"invite_code,omitempty"` // nil=未开启；开启后存大写字母数字
	MenuPermissionsCustomized bool `gorm:"default:false" json:"-"` // 菜单权限是否被管理员分配过
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Merchant struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	UserID           *uint64   `json:"user_id"`
	Name             string    `gorm:"size:128" json:"name"`
	ContactName      string    `gorm:"size:64" json:"contact_name"`
	ContactPhone     string    `gorm:"size:32" json:"contact_phone"`
	TGAccount       *string          `gorm:"column:tg_account;size:64" json:"tg_account"`       // 供货商 TG 号（不含 @）
	DiscountPercent *decimal.Decimal `gorm:"type:decimal(5,2)" json:"discount_percent"` // 供货商自填优惠比例 0~100，展示为「优惠50%」
	CommissionMode  string           `gorm:"size:16;default:agent" json:"commission_mode"`
	ReferrerAgentID *uint64          `json:"referrer_agent_id"`
	MarkupRate      *decimal.Decimal `gorm:"type:decimal(10,6)" json:"markup_rate"` // nil=跟随统一加价
	Status          int8             `gorm:"default:1" json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Agent struct {
	ID        uint64          `gorm:"primaryKey" json:"id"`
	UserID    *uint64         `json:"user_id"`
	ParentID  *uint64         `json:"parent_id"`
	Name      string          `gorm:"size:128" json:"name"`
	Level     int             `gorm:"default:1" json:"level"`  // 树深度（展示用）
	Grade     int             `gorm:"default:1" json:"grade"`  // 等级模式底层字段（界面不展示为等级划分）
	Rate      decimal.Decimal `gorm:"type:decimal(10,6)" json:"rate"` // 个人费率 0~1；迁移时上级须 >= 自己
	Path      string          `gorm:"size:512" json:"path"`
	Status    int8            `gorm:"default:1" json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Parent    *Agent          `gorm:"-" json:"parent,omitempty"`
	Children  []Agent         `gorm:"-" json:"children,omitempty"`
}

type CommissionRule struct {
	ID          uint64          `gorm:"primaryKey" json:"id"`
	Name        string          `gorm:"size:128" json:"name"`
	Mode        string          `gorm:"size:16;default:agent" json:"mode"`
	Level       int             `json:"level"` // agent=链路距离；level=代理等级
	Rate        decimal.Decimal `gorm:"type:decimal(10,6)" json:"rate"`
	Description string          `gorm:"size:255" json:"description"`
	Status      int8            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Order struct {
	ID             uint64          `gorm:"primaryKey" json:"id"`
	OrderNo        string          `gorm:"size:64;uniqueIndex" json:"order_no"`
	MerchantID     uint64          `json:"merchant_id"`
	AgentID        *uint64         `json:"agent_id"`
	CommissionMode string          `gorm:"size:16;default:agent" json:"commission_mode"`
	Amount         decimal.Decimal `gorm:"type:decimal(18,2)" json:"amount"`
	Status         string          `gorm:"size:16" json:"status"`
	PaidAt         *time.Time      `json:"paid_at"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Merchant       *Merchant       `gorm:"-" json:"merchant,omitempty"`
	Agent          *Agent          `gorm:"-" json:"agent,omitempty"`
}

type CommissionLedger struct {
	ID               uint64          `gorm:"primaryKey" json:"id"`
	OrderID          uint64          `json:"order_id"`
	OrderNo          string          `gorm:"size:64" json:"order_no"`
	AgentID          uint64          `json:"agent_id"`
	MerchantID       uint64          `json:"merchant_id"`
	Mode             string          `gorm:"size:16;default:agent" json:"mode"`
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

// MerchantApplication 供货商入驻申请
type MerchantApplication struct {
	ID               uint64     `gorm:"primaryKey" json:"id"`
	Name             string     `gorm:"size:128" json:"name"`
	ContactName      string     `gorm:"size:64" json:"contact_name"`
	ContactPhone     string     `gorm:"size:32" json:"contact_phone"`
	TGAccount        *string          `gorm:"column:tg_account;size:64" json:"tg_account"`
	DiscountPercent  *decimal.Decimal `gorm:"type:decimal(5,2)" json:"discount_percent"`
	ReferrerAgentID  *uint64    `json:"referrer_agent_id"`
	CommissionMode   string     `gorm:"size:16;default:agent" json:"commission_mode"`
	Status           string     `gorm:"size:16" json:"status"`
	RejectReason     string     `gorm:"size:255" json:"reject_reason"`
	ReviewerID       *uint64    `json:"reviewer_id"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	MerchantID       *uint64    `json:"merchant_id"`
	Remark           string     `gorm:"size:255" json:"remark"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	ReferrerName     string     `gorm:"-" json:"referrer_name,omitempty"`
	ReviewerName     string     `gorm:"-" json:"reviewer_name,omitempty"`
}

// SystemSetting 系统配置（统一加价、平台默认代理费率等）
type SystemSetting struct {
	SettingKey   string    `gorm:"column:setting_key;size:64;primaryKey" json:"setting_key"`
	SettingValue string    `gorm:"column:setting_value;size:255" json:"setting_value"`
	Description  string    `gorm:"size:255" json:"description"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Product 供货商商品
type Product struct {
	ID             uint64           `gorm:"primaryKey" json:"id"`
	MerchantID     uint64           `json:"merchant_id"`
	Name           string           `gorm:"size:128" json:"name"`
	CostPrice      decimal.Decimal  `gorm:"type:decimal(18,2)" json:"cost_price"`
	SpecifiedPrice *decimal.Decimal `gorm:"type:decimal(18,2)" json:"specified_price"` // nil=按加价计算
	Status         int8             `gorm:"default:1" json:"status"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	SellPrice       decimal.Decimal `gorm:"-" json:"sell_price"`
	PriceSource     string          `gorm:"-" json:"price_source"` // specified | merchant_markup | global_markup
	EffectiveMarkup decimal.Decimal `gorm:"-" json:"effective_markup"`
	MerchantName    string          `gorm:"-" json:"merchant_name,omitempty"`
}

// OperationLog 操作日志
type OperationLog struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	OperatorID   uint64    `json:"operator_id"`
	OperatorName string    `gorm:"size:64" json:"operator_name"`
	Module       string    `gorm:"size:64" json:"module"`
	Action       string    `gorm:"size:64" json:"action"`
	Target       string    `gorm:"size:128" json:"target"`
	Detail       string    `gorm:"size:512" json:"detail"`
	IP           string    `gorm:"size:64" json:"ip"`
	CreatedAt    time.Time `json:"created_at"`
}

// AgentMigration 上级迁移历史
type AgentMigration struct {
	ID                  uint64    `gorm:"primaryKey" json:"id"`
	AgentID             uint64    `json:"agent_id"`
	AgentName           string    `gorm:"size:128" json:"agent_name"`
	OldParentID         *uint64   `json:"old_parent_id"`
	OldParentName       string    `gorm:"size:128" json:"old_parent_name"`
	NewParentID         *uint64   `json:"new_parent_id"`
	NewParentName       string    `gorm:"size:128" json:"new_parent_name"`
	OperatorID          uint64    `json:"operator_id"`
	OperatorName        string    `gorm:"size:64" json:"operator_name"`
	AffectedDescendants int       `json:"affected_descendants"`
	CreatedAt           time.Time `json:"created_at"`
}

// UserMenuPermission 账号可见菜单
type UserMenuPermission struct {
	UserID    uint64    `gorm:"primaryKey" json:"user_id"`
	MenuKey   string    `gorm:"primaryKey;size:32" json:"menu_key"`
	CreatedAt time.Time `json:"created_at"`
}
