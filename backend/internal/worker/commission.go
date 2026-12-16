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

// Calc 同步计算佣金（幂等）
func (w *CommissionWorker) Calc(orderID uint64) error {
	var order models.Order
	if err := w.DB.First(&order, orderID).Error; err != nil {
		return err
	}
	if order.Status != "paid" || order.AgentID == nil {
		return nil
	}

	var chain []models.Agent
	curID := order.AgentID
	for curID != nil {
		var a models.Agent
		if err := w.DB.First(&a, *curID).Error; err != nil {
			break
		}
		chain = append(chain, a)
		curID = a.ParentID
	}

	var rules []models.CommissionRule
	if err := w.DB.Where("status = 1").Order("level asc").Find(&rules).Error; err != nil {
		return err
	}
	ruleMap := map[int]models.CommissionRule{}
	for _, r := range rules {
		ruleMap[r.Level] = r
	}

	return w.DB.Transaction(func(tx *gorm.DB) error {
		for _, agent := range chain {
			rule, ok := ruleMap[agent.Level]
			if !ok {
				continue
			}
			key := fmt.Sprintf("order:%d:agent:%d:level:%d", order.ID, agent.ID, agent.Level)
			amount := order.Amount.Mul(rule.Rate).Round(2)
			ledger := models.CommissionLedger{
				OrderID:          order.ID,
				OrderNo:          order.OrderNo,
				AgentID:          agent.ID,
				MerchantID:       order.MerchantID,
				Level:            agent.Level,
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
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).FirstOrCreate(&bal, models.AgentBalance{AgentID: agent.ID}).Error; err != nil {
				return err
			}
			bal.Available = bal.Available.Add(amount)
			bal.TotalEarned = bal.TotalEarned.Add(amount)
			if err := tx.Save(&bal).Error; err != nil {
				return err
			}
			logRow := models.BalanceLog{
				AgentID:      agent.ID,
				ChangeAmount: amount,
				BalanceAfter: bal.Available,
				BizType:      "commission",
				BizID:        key,
				Remark:       fmt.Sprintf("订单 %s 第%d级佣金", order.OrderNo, agent.Level),
			}
			if err := tx.Create(&logRow).Error; err != nil {
				return err
			}
		}
		return nil
	})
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
