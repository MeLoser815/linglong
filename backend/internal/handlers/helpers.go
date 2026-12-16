package handlers

import (
	"errors"

	"gorm.io/gorm/clause"
)

var errAlreadyReviewed = errors.New("already reviewed")

func forUpdate() clause.Expression {
	return clause.Locking{Strength: "UPDATE"}
}
