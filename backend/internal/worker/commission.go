package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"github.com/meloser815/commission-site/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const TypeCalcCommission = "commission:calc"

type CalcPayload struct {
	OrderID uint64 `json:"order_id"`
}

type CommissionWorker struct {
	DB *gorm.DB
}

func NewClient(redisAddr, password string, db int) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr, Password: password, DB: db})
}

func NewServer(redisAddr, password string, db int) *asynq.Server {
	return asynq.NewServer(asynq.RedisClientOpt{Addr: redisAddr, Password: password, DB: db}, asynq.Config{
		Concurrency: 4,
	})
}

func EnqueueCalc(client *asynq.Client, orderID uint64) error {
	b, _ := json.Marshal(CalcPayload{OrderID: orderID})
	task := asynq.NewTask(TypeCalcCommission, b, asynq.TaskID(fmt.Sprintf("calc-order-%d", orderID)), asynq.MaxRetry(5))
	_, err := client.Enqueue(task, asynq.Unique(24*time.Hour))
	return err
}

func (w *CommissionWorker) HandleCalc(ctx context.Context, t *asynq.Task) error {
	var p CalcPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	return w.Calc(p.OrderID)
}

type calcTarget struct {
	Agent models.Agent
	Tier  int // 规则 level：代理模式=链路距离，等级模式=代理 grade
}

// Calc 同步计算佣金（幂等）。根据订单/商户的 commission_mode 走代理模式或等级模式。
func (w *CommissionWorker) Calc(orderID uint64) error {
	var order models.Order
	if err := w.DB.First(&order, orderID).Error; err != nil {
		return err
	}
	if order.Status != "paid" || order.AgentID == nil {
		return nil
	}

	mode := order.CommissionMode
	if mode == "" {
		var m models.Merchant
		if err := w.DB.First(&m, order.MerchantID).Error; err == nil && m.CommissionMode != "" {
			mode = m.CommissionMode
		} else {
			mode = models.ModeAgent
		}
	}
	if mode != models.ModeAgent && mode != models.ModeLevel {
		mode = models.ModeAgent
	}

	targets, err := w.resolveTargets(order, mode)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil
	}

	var rules []models.CommissionRule
	if err := w.DB.Where("status = 1 AND mode = ?", mode).Order("level asc").Find(&rules).Error; err != nil {
		return err
	}
	ruleMap := map[int]models.CommissionRule{}
	for _, r := range rules {
		ruleMap[r.Level] = r
	}

	return w.DB.Transaction(func(tx *gorm.DB) error {
		for _, t := range targets {
			rule, ok := ruleMap[t.Tier]
			if !ok {
				continue
			}
			key := fmt.Sprintf("order:%d:agent:%d:mode:%s:tier:%d", order.ID, t.Agent.ID, mode, t.Tier)
			amount := order.Amount.Mul(rule.Rate).Round(2)
			ledger := models.CommissionLedger{
				OrderID:          order.ID,
				OrderNo:          order.OrderNo,
				AgentID:          t.Agent.ID,
				MerchantID:       order.MerchantID,
				Mode:             mode,
				Level:            t.Tier,
				Rate:             rule.Rate,
				OrderAmount:      order.Amount,
				CommissionAmount: amount,
				Status:           "pending",
				IdempotencyKey:   key,
			}
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&ledger)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				continue
			}

			var bal models.AgentBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).FirstOrCreate(&bal, models.AgentBalance{AgentID: t.Agent.ID}).Error; err != nil {
				return err
			}
			bal.Available = bal.Available.Add(amount)
			bal.TotalEarned = bal.TotalEarned.Add(amount)
			if err := tx.Save(&bal).Error; err != nil {
				return err
			}
			remark := fmt.Sprintf("订单 %s %s模式 第%d档佣金", order.OrderNo, modeLabel(mode), t.Tier)
			logRow := models.BalanceLog{
				AgentID:      t.Agent.ID,
				ChangeAmount: amount,
				BalanceAfter: bal.Available,
				BizType:      "commission",
				BizID:        key,
				Remark:       remark,
			}
			if err := tx.Create(&logRow).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func modeLabel(mode string) string {
	if mode == models.ModeLevel {
		return "等级"
	}
	return "代理"
}

// resolveTargets 按模式解析应拿佣金的代理与档位。
// 代理模式：直推=1档、上级=2档、再上级=3档（最多三级）。
// 等级模式：仅直推代理按自身 grade 拿一档佣金。
func (w *CommissionWorker) resolveTargets(order models.Order, mode string) ([]calcTarget, error) {
	if order.AgentID == nil {
		return nil, nil
	}
	if mode == models.ModeLevel {
		var a models.Agent
		if err := w.DB.First(&a, *order.AgentID).Error; err != nil {
			return nil, err
		}
		grade := a.Grade
		if grade < 1 {
			grade = 1
		}
		return []calcTarget{{Agent: a, Tier: grade}}, nil
	}

	// 代理模式：沿 parent 向上，距离从 1 开始
	var out []calcTarget
	curID := order.AgentID
	distance := 1
	for curID != nil && distance <= 3 {
		var a models.Agent
		if err := w.DB.First(&a, *curID).Error; err != nil {
			break
		}
		out = append(out, calcTarget{Agent: a, Tier: distance})
		curID = a.ParentID
		distance++
	}
	return out, nil
}

func Start(db *gorm.DB, redisAddr, password string, redisDB int) (*asynq.Server, *asynq.Client) {
	client := NewClient(redisAddr, password, redisDB)
	srv := NewServer(redisAddr, password, redisDB)
	mux := asynq.NewServeMux()
	w := &CommissionWorker{DB: db}
	mux.HandleFunc(TypeCalcCommission, w.HandleCalc)
	go func() {
		if err := srv.Run(mux); err != nil {
			log.Printf("asynq server stopped: %v", err)
		}
	}()
	return srv, client
}
