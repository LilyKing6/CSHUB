package service

import (
	"crypto/rand"
	"crypto/sha256"
	"cshub/internal/model"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrGuestCommentCaptchaInvalid   = errors.New("验证码无效，请刷新后重试")
	ErrGuestCommentCaptchaExpired   = errors.New("验证码已过期，请刷新后重试")
	ErrGuestCommentCaptchaIncorrect = errors.New("验证码错误，请刷新后重试")
)

type GuestCommentCaptchaService struct {
	db *gorm.DB
}

type GuestCommentCaptchaChallenge struct {
	Token     string    `json:"token"`
	Question  string    `json:"question"`
	ExpiresAt time.Time `json:"expires_at"`
}

func NewGuestCommentCaptchaService(db *gorm.DB) *GuestCommentCaptchaService {
	return &GuestCommentCaptchaService{db: db}
}

func (s *GuestCommentCaptchaService) Create() (*GuestCommentCaptchaChallenge, error) {
	question, answer, err := generateCaptchaQuestion()
	if err != nil {
		return nil, err
	}

	token, err := generateCaptchaToken()
	if err != nil {
		return nil, err
	}

	challenge := &GuestCommentCaptchaChallenge{
		Token:     token,
		Question:  question,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}

	record := &model.GuestCommentCaptcha{
		Token:      challenge.Token,
		Question:   challenge.Question,
		AnswerHash: hashCaptchaAnswer(answer),
		ExpiresAt:  challenge.ExpiresAt,
	}
	if err := s.db.Create(record).Error; err != nil {
		return nil, err
	}

	s.cleanupExpired(time.Now())
	return challenge, nil
}

func (s *GuestCommentCaptchaService) Verify(token, answer string) error {
	token = strings.TrimSpace(token)
	answer = strings.TrimSpace(answer)
	if token == "" {
		return ErrGuestCommentCaptchaInvalid
	}
	if answer == "" {
		return ErrGuestCommentCaptchaIncorrect
	}

	now := time.Now()

	return s.db.Transaction(func(tx *gorm.DB) error {
		var captcha model.GuestCommentCaptcha
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token = ? AND used = 0", token).
			First(&captcha).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrGuestCommentCaptchaInvalid
		}
		if err != nil {
			return err
		}

		if err := tx.Model(&captcha).Update("used", 1).Error; err != nil {
			return err
		}

		if captcha.ExpiresAt.Before(now) {
			return ErrGuestCommentCaptchaExpired
		}
		if captcha.AnswerHash != hashCaptchaAnswer(answer) {
			return ErrGuestCommentCaptchaIncorrect
		}

		return nil
	})
}

func (s *GuestCommentCaptchaService) cleanupExpired(now time.Time) {
	cutoff := now.Add(-24 * time.Hour)
	_ = s.db.Where(
		"expires_at < ? OR (used = ? AND updated_at < ?)",
		now,
		1,
		cutoff,
	).Delete(&model.GuestCommentCaptcha{}).Error
}

func generateCaptchaQuestion() (string, string, error) {
	left, err := randomInt(1, 9)
	if err != nil {
		return "", "", err
	}
	right, err := randomInt(1, 9)
	if err != nil {
		return "", "", err
	}
	operatorIndex, err := randomInt(0, 1)
	if err != nil {
		return "", "", err
	}

	if operatorIndex == 0 {
		return fmt.Sprintf("%d + %d = ?", left, right), strconv.Itoa(left + right), nil
	}

	if left < right {
		left, right = right, left
	}
	return fmt.Sprintf("%d - %d = ?", left, right), strconv.Itoa(left - right), nil
}

func generateCaptchaToken() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

func randomInt(min, max int) (int, error) {
	if max < min {
		return 0, errors.New("invalid random range")
	}

	value, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		return 0, err
	}

	return min + int(value.Int64()), nil
}

func hashCaptchaAnswer(answer string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(answer)))
	return hex.EncodeToString(sum[:])
}

var guestCommentCaptchaService *GuestCommentCaptchaService

func GetGuestCommentCaptchaService(db *gorm.DB) *GuestCommentCaptchaService {
	if guestCommentCaptchaService == nil {
		guestCommentCaptchaService = NewGuestCommentCaptchaService(db)
	}
	return guestCommentCaptchaService
}
