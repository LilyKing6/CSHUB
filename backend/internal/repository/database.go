package repository

import (
	"cshub/internal/config"
	"cshub/internal/model"
	"fmt"
	"net"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	host := normalizeDBHost(cfg.Host)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		host,
		cfg.Port,
		cfg.DBName,
		cfg.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func normalizeDBHost(host string) string {
	// Many local MySQL installs listen on 127.0.0.1 but not ::1.
	if strings.EqualFold(host, "localhost") {
		return net.IPv4(127, 0, 0, 1).String()
	}

	return host
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Tag{},
		&model.Article{},
		&model.ArticleTag{},
		&model.Comment{},
		&model.GuestCommentCaptcha{},
		&model.GuestCommentEmailVerification{},
		&model.GuestCommentRateLimit{},
		&model.Setting{},
		&model.PasswordReset{},
		&model.EmailVerification{},
	); err != nil {
		return err
	}

	if err := migrateHighlightCommentSchema(db); err != nil {
		return err
	}

	if err := db.AutoMigrate(&model.HighlightComment{}); err != nil {
		return err
	}

	if err := migrateNullableUserID(db, &model.Comment{}, "comments"); err != nil {
		return err
	}

	return migrateNullableUserID(db, &model.HighlightComment{}, "highlight_comments")
}

func migrateHighlightCommentSchema(db *gorm.DB) error {
	if !db.Migrator().HasTable(&model.HighlightComment{}) {
		return nil
	}

	columnType, err := getColumnDatabaseType(db, &model.HighlightComment{}, "article_id")
	if err != nil {
		return err
	}
	if columnType == "" || isNumericColumnType(columnType) {
		return nil
	}
	if !isTextColumnType(columnType) {
		return fmt.Errorf("highlight_comments.article_id 当前类型 %s 不支持自动迁移", columnType)
	}

	var invalidCount int64
	if err := db.Table("highlight_comments").
		Where("article_id IS NULL OR article_id = '' OR article_id NOT REGEXP '^[0-9]+$'").
		Count(&invalidCount).Error; err != nil {
		return fmt.Errorf("检查 highlight_comments.article_id 数据失败: %w", err)
	}
	if invalidCount > 0 {
		return fmt.Errorf("highlight_comments.article_id 存在 %d 条非数字数据，无法自动迁移为整型外键", invalidCount)
	}

	if err := db.Exec("ALTER TABLE highlight_comments MODIFY COLUMN article_id BIGINT UNSIGNED NOT NULL").Error; err != nil {
		return fmt.Errorf("转换 highlight_comments.article_id 为整型失败: %w", err)
	}

	return nil
}

func getColumnDatabaseType(db *gorm.DB, value interface{}, column string) (string, error) {
	columnTypes, err := db.Migrator().ColumnTypes(value)
	if err != nil {
		return "", err
	}

	for _, columnType := range columnTypes {
		if strings.EqualFold(columnType.Name(), column) {
			return strings.ToUpper(columnType.DatabaseTypeName()), nil
		}
	}

	return "", nil
}

func isColumnNullable(db *gorm.DB, value interface{}, column string) (bool, bool, error) {
	columnTypes, err := db.Migrator().ColumnTypes(value)
	if err != nil {
		return false, false, err
	}

	for _, columnType := range columnTypes {
		if strings.EqualFold(columnType.Name(), column) {
			nullable, ok := columnType.Nullable()
			return nullable, ok, nil
		}
	}

	return false, false, nil
}

func migrateNullableUserID(db *gorm.DB, value interface{}, table string) error {
	if !db.Migrator().HasTable(value) {
		return nil
	}

	columnType, err := getColumnDatabaseType(db, value, "user_id")
	if err != nil {
		return err
	}
	if columnType == "" {
		return nil
	}
	if !isNumericColumnType(columnType) {
		return fmt.Errorf("%s.user_id 当前类型 %s 不支持自动迁移", table, columnType)
	}

	nullable, ok, err := isColumnNullable(db, value, "user_id")
	if err != nil {
		return err
	}
	if ok && nullable {
		return nil
	}

	if err := db.Exec("ALTER TABLE " + table + " MODIFY COLUMN user_id BIGINT UNSIGNED NULL").Error; err != nil {
		return fmt.Errorf("转换 %s.user_id 为可空字段失败: %w", table, err)
	}

	return nil
}

func isNumericColumnType(columnType string) bool {
	switch strings.ToUpper(columnType) {
	case "BIGINT", "INT", "INTEGER", "MEDIUMINT", "SMALLINT", "TINYINT":
		return true
	default:
		return false
	}
}

func isTextColumnType(columnType string) bool {
	upper := strings.ToUpper(columnType)
	return strings.Contains(upper, "CHAR") || strings.Contains(upper, "TEXT")
}
