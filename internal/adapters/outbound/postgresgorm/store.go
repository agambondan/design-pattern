package postgresgorm

import (
	"context"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type patternResultModel struct {
	ID          uint      `gorm:"primaryKey"`
	PatternName string    `gorm:"size:128;not null"`
	Category    string    `gorm:"size:64;not null"`
	Input       string    `gorm:"type:text;not null"`
	Result      string    `gorm:"type:text;not null"`
	TraceID     string    `gorm:"size:128;not null"`
	StorageUsed string    `gorm:"size:64;not null"`
	CacheUsed   string    `gorm:"size:64;not null"`
	ExecutedAt  time.Time `gorm:"not null"`
}

func (patternResultModel) TableName() string { return "pattern_results" }

type Store struct {
	db *gorm.DB
}

func New(dsn string) (*Store, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&patternResultModel{}); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) SaveResult(ctx context.Context, result port.PatternResult) error {
	model := patternResultModel{
		PatternName: result.PatternName,
		Category:    result.Category,
		Input:       result.Input,
		Result:      result.Result,
		TraceID:     result.TraceID,
		StorageUsed: result.StorageUsed,
		CacheUsed:   result.CacheUsed,
		ExecutedAt:  result.Timestamp,
	}
	return s.db.WithContext(ctx).Create(&model).Error
}

func (s *Store) Ping(ctx context.Context) error {
	db, err := s.db.DB()
	if err != nil {
		return err
	}
	return db.PingContext(ctx)
}

func (s *Store) Close() error {
	db, err := s.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}

func (s *Store) Name() string { return "postgres-gorm" }
func (s *Store) DB() *gorm.DB { return s.db }
