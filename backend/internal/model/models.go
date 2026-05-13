package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Username      string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email         string         `gorm:"uniqueIndex;size:100" json:"email"`
	Password      string         `gorm:"size:255;not null" json:"-"`
	Nickname      string         `gorm:"size:50" json:"nickname"`
	Avatar        string         `gorm:"size:255" json:"avatar"`
	Role          string         `gorm:"size:20;default:'user'" json:"role"`
	Status        int            `gorm:"default:1" json:"status"`
	EmailVerified bool           `gorm:"default:true" json:"email_verified"`
}

type Category struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"size:50;not null" json:"name"`
	Slug        string         `gorm:"size:50;uniqueIndex" json:"slug"`
	Description string         `gorm:"size:255" json:"description"`
	ParentID    uint           `json:"parent_id"`
	Sort        int            `gorm:"default:0" json:"sort"`
	Status      int            `gorm:"default:1" json:"status"`
}

type Tag struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Name      string         `gorm:"size:50;not null" json:"name"`
	Slug      string         `gorm:"size:50;uniqueIndex" json:"slug"`
	Status    int            `gorm:"default:1" json:"status"`
}

type Article struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	Title      string         `gorm:"size:255;not null" json:"title"`
	Slug       string         `gorm:"size:255;uniqueIndex" json:"slug"`
	Content    string         `gorm:"type:text" json:"content"`
	Summary    string         `gorm:"size:500" json:"summary"`
	CoverImage string         `gorm:"size:255" json:"cover_image"`
	ViewCount  int            `gorm:"default:0" json:"view_count"`
	AuthorID   uint           `gorm:"not null" json:"author_id"`
	CategoryID uint           `json:"category_id"`
	IsDraft    int            `gorm:"default:0" json:"is_draft"`
	IsFeatured int            `gorm:"default:0" json:"is_featured"`
	Status     int            `gorm:"default:1" json:"status"`
	Author     User           `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Category   Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Tags       []Tag          `gorm:"many2many:article_tags;" json:"tags"`
}

type ArticleTag struct {
	ArticleID uint `gorm:"primaryKey" json:"article_id"`
	TagID     uint `gorm:"primaryKey" json:"tag_id"`
}

type Comment struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	ArticleID          uint           `gorm:"not null" json:"article_id"`
	UserID             *uint          `json:"user_id,omitempty"`
	GuestName          string         `gorm:"size:50" json:"guest_name,omitempty"`
	GuestEmail         string         `gorm:"size:100" json:"-"`
	GuestEmailRequired bool           `gorm:"-" json:"guest_email_required,omitempty"`
	GuestEmailVerified bool           `gorm:"default:false" json:"guest_email_verified,omitempty"`
	ParentID           uint           `json:"parent_id"`
	Content            string         `gorm:"type:text;not null" json:"content"`
	Status             int            `gorm:"default:1" json:"status"`
	ReviewState        string         `gorm:"size:20;default:'approved'" json:"review_state,omitempty"`
	ReviewReason       string         `gorm:"size:255" json:"review_reason,omitempty"`
	Article            Article        `gorm:"foreignKey:ArticleID" json:"article,omitempty"`
	User               *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Replies            []Comment      `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

type HighlightComment struct {
	ID                 uint               `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	DeletedAt          gorm.DeletedAt     `gorm:"index" json:"-"`
	ArticleID          uint               `gorm:"not null;index:idx_highlight_article,priority:1" json:"article_id"`
	UserID             *uint              `json:"user_id,omitempty"`
	GuestName          string             `gorm:"size:50" json:"guest_name,omitempty"`
	GuestEmail         string             `gorm:"size:100" json:"-"`
	GuestEmailRequired bool               `gorm:"-" json:"guest_email_required,omitempty"`
	GuestEmailVerified bool               `gorm:"default:false" json:"guest_email_verified,omitempty"`
	HighlightID        string             `gorm:"size:100;not null;index:idx_highlight_article,priority:2" json:"highlight_id"`
	SelectedText       string             `gorm:"type:text;not null" json:"selected_text"`
	StartOffset        int                `gorm:"default:0" json:"start_offset"`
	EndOffset          int                `gorm:"default:0" json:"end_offset"`
	Content            string             `gorm:"type:text;not null" json:"content"`
	ParentID           uint               `gorm:"index" json:"parent_id"`
	Status             int                `gorm:"default:1" json:"status"`
	ReviewState        string             `gorm:"size:20;default:'approved'" json:"review_state,omitempty"`
	ReviewReason       string             `gorm:"size:255" json:"review_reason,omitempty"`
	Article            Article            `gorm:"foreignKey:ArticleID" json:"article,omitempty"`
	User               *User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Replies            []HighlightComment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

type Setting struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Key       string    `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	Type      string    `gorm:"size:20;default:'string'" json:"type"`
	Category  string    `gorm:"size:50;index" json:"category"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GuestCommentRateLimit struct {
	ID            uint      `gorm:"primarykey"`
	RequestKey    string    `gorm:"size:255;uniqueIndex;not null"`
	NextAllowedAt time.Time `gorm:"index;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type GuestCommentCaptcha struct {
	ID         uint      `gorm:"primarykey"`
	Token      string    `gorm:"size:64;uniqueIndex;not null"`
	Question   string    `gorm:"size:100;not null"`
	AnswerHash string    `gorm:"size:64;not null"`
	ExpiresAt  time.Time `gorm:"index;not null"`
	Used       int       `gorm:"default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GuestCommentEmailVerification struct {
	ID          uint      `gorm:"primarykey"`
	CommentType string    `gorm:"size:20;index;not null"`
	CommentID   uint      `gorm:"index;not null"`
	Email       string    `gorm:"size:100;not null"`
	Token       string    `gorm:"size:255;uniqueIndex;not null"`
	ExpiresAt   time.Time `gorm:"index;not null"`
	Used        int       `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PasswordReset struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Email     string         `gorm:"size:100;not null" json:"email"`
	Token     string         `gorm:"size:255;not null" json:"token"`
	ExpiresAt time.Time      `json:"expires_at"`
	Used      int            `gorm:"default:0" json:"used"`
}

type EmailVerification struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Email     string         `gorm:"size:100;not null" json:"email"`
	Token     string         `gorm:"size:255;uniqueIndex;not null" json:"token"`
	ExpiresAt time.Time      `json:"expires_at"`
	Used      int            `gorm:"default:0" json:"used"`
}
