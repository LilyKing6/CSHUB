package service

import (
	"cshub/internal/model"
	"errors"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GuestCommentRateLimitService struct {
	db *gorm.DB
}

func NewGuestCommentRateLimitService(db *gorm.DB) *GuestCommentRateLimitService {
	return &GuestCommentRateLimitService{db: db}
}

func (s *GuestCommentRateLimitService) Allow(key string, cooldownSeconds int) (bool, int, error) {
	key = strings.TrimSpace(key)
	if cooldownSeconds <= 0 || key == "" {
		return true, 0, nil
	}

	for attempt := 0; attempt < 2; attempt++ {
		allowed, remaining, err := s.allowOnce(key, cooldownSeconds)
		if err == nil {
			return allowed, remaining, nil
		}
		if !isDuplicateKeyError(err) {
			return false, 0, err
		}
	}

	return false, 0, errors.New("创建游客评论限流记录失败")
}

func (s *GuestCommentRateLimitService) allowOnce(key string, cooldownSeconds int) (bool, int, error) {
	now := time.Now()
	nextAllowedAt := now.Add(time.Duration(cooldownSeconds) * time.Second)

	allowed := true
	remaining := 0

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var record model.GuestCommentRateLimit
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("request_key = ?", key).
			First(&record).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&model.GuestCommentRateLimit{
				RequestKey:    key,
				NextAllowedAt: nextAllowedAt,
			}).Error
		}
		if err != nil {
			return err
		}

		if record.NextAllowedAt.After(now) {
			allowed = false
			remaining = remainingSeconds(now, record.NextAllowedAt)
			return nil
		}

		return tx.Model(&record).Update("next_allowed_at", nextAllowedAt).Error
	})
	if err != nil {
		return false, 0, err
	}

	return allowed, remaining, nil
}

func remainingSeconds(from, to time.Time) int {
	remaining := to.Sub(from)
	if remaining <= 0 {
		return 0
	}

	seconds := int(remaining.Seconds())
	if remaining%time.Second != 0 {
		seconds++
	}
	return seconds
}

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

var guestCommentRateLimitService *GuestCommentRateLimitService

func GetGuestCommentRateLimitService(db *gorm.DB) *GuestCommentRateLimitService {
	if guestCommentRateLimitService == nil {
		guestCommentRateLimitService = NewGuestCommentRateLimitService(db)
	}
	return guestCommentRateLimitService
}
