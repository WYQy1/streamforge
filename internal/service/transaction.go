package service

import (
	"context"

	"gorm.io/gorm"
)

type TransactionManager interface {
	Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error
}
