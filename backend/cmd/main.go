package main

import (
	"cshub/internal/config"
	"cshub/internal/handler"
	"cshub/internal/middleware"
	"cshub/internal/repository"
	"cshub/internal/service"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	gin.SetMode(cfg.Server.Mode)

	dbConn, err := repository.NewDB(&cfg.Database)
	if err != nil {
		log.Printf("数据库连接失败: %v, 尝试创建数据库...", err)
		if err := createDatabase(&cfg.Database); err != nil {
			log.Fatalf("创建数据库失败: %v", err)
		}
		dbConn, err = repository.NewDB(&cfg.Database)
		if err != nil {
			log.Fatalf("数据库连接失败: %v", err)
		}
	}

	if err := repository.AutoMigrate(dbConn); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	settingService := service.GetSettingService(dbConn)
	settingService.InitDefaults()
	emailVerificationRetentionDays := settingService.GetInt("email_verification_retention_days", 30)
	if emailVerificationRetentionDays < 0 {
		emailVerificationRetentionDays = 0
	}
	if _, err := service.GetUserService(dbConn).
		CleanupEmailVerificationHistory(emailVerificationRetentionDays); err != nil {
		log.Printf("清理用户邮箱验证记录失败: %v", err)
	}
	if _, err := service.GetGuestCommentEmailVerificationService(dbConn).
		CleanupHistory(settingService.GetInt("guest_comment_email_verification_retention_days", 30)); err != nil {
		log.Printf("清理游客评论邮箱验证记录失败: %v", err)
	}

	userService := service.GetUserService(dbConn)
	userService.InitAdmin("admin", "admin@cshub.com", "admin123")

	uploadSvc := service.GetUploadService(cfg.Upload.Dir)
	if err := uploadSvc.EnsureUploadDir(); err != nil {
		log.Fatalf("创建上传目录失败: %v", err)
	}

	r := gin.Default()

	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api")
	{
		public := api.Group("")
		{
			userHandler := handler.NewUserHandler(cfg, dbConn)
			articleHandler := handler.NewArticleHandler(dbConn)
			categoryHandler := handler.NewCategoryHandler(dbConn)
			tagHandler := handler.NewTagHandler(dbConn)
			searchHandler := handler.NewSearchHandler(dbConn)
			settingHandler := handler.NewSettingHandler(dbConn)
			commentHandler := handler.NewCommentHandler(cfg, dbConn)
			highlightHandler := handler.NewHighlightCommentHandler(cfg, dbConn)
			captchaHandler := handler.NewGuestCommentCaptchaHandler(dbConn)
			guestCommentEmailVerificationHandler := handler.NewGuestCommentEmailVerificationHandler(cfg, dbConn)

			public.POST("/auth/register", userHandler.Register)
			public.POST("/auth/login", userHandler.Login)
			public.POST("/auth/email/verification/resend", userHandler.ResendEmailVerification)
			public.POST("/auth/email/verification/confirm", userHandler.ConfirmEmailVerification)
			public.POST("/auth/password/reset", userHandler.RequestPasswordReset)
			public.POST("/auth/password/reset/confirm", userHandler.ResetPassword)

			public.GET("/articles", articleHandler.List)
			public.GET("/articles/featured", articleHandler.Featured)

			public.GET("/categories", categoryHandler.List)
			public.GET("/categories/:slug", categoryHandler.GetBySlug)

			public.GET("/articles/:slug", articleHandler.Get)
			public.GET("/articles/:slug/comments", commentHandler.GetByArticle)
			public.GET("/articles/:slug/highlight-comments", highlightHandler.GetByArticle)
			public.POST("/comments", middleware.OptionalAuthMiddleware(cfg.JWT.Secret), commentHandler.Create)
			public.POST("/highlight-comments", middleware.OptionalAuthMiddleware(cfg.JWT.Secret), highlightHandler.Create)

			public.GET("/tags", tagHandler.List)
			public.GET("/tags/:slug", tagHandler.GetBySlug)

			public.GET("/search", searchHandler.Search)
			public.GET("/search/suggestions", searchHandler.Suggestions)

			public.GET("/settings/site", settingHandler.GetSiteInfo)
			public.GET("/settings/user", settingHandler.GetUserSettings)
			public.GET("/settings/content", settingHandler.GetContentSettings)
			public.GET("/settings/search", settingHandler.GetSearchSettings)
			public.GET("/guest-comment-captcha", captchaHandler.Get)
			public.POST("/guest-comment/email/verification/resend", guestCommentEmailVerificationHandler.Resend)
			public.POST("/guest-comment/email/verification/confirm", guestCommentEmailVerificationHandler.Confirm)
		}

		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			userHandler := handler.NewUserHandler(cfg, dbConn)
			articleHandler := handler.NewArticleHandler(dbConn)
			commentHandler := handler.NewCommentHandler(cfg, dbConn)
			highlightHandler := handler.NewHighlightCommentHandler(cfg, dbConn)
		uploadHandler := handler.NewUploadHandler(cfg, dbConn)

			auth.GET("/user/profile", userHandler.GetProfile)
			auth.PUT("/user/profile", userHandler.UpdateProfile)
			auth.DELETE("/user/email/pending", userHandler.CancelPendingEmailChange)
			auth.PUT("/user/password", userHandler.ChangePassword)

			auth.POST("/articles", articleHandler.Create)
			auth.PUT("/articles/:id", articleHandler.Update)
			auth.DELETE("/articles/:id", articleHandler.Delete)

			auth.PUT("/comments/:id", commentHandler.Update)
			auth.DELETE("/comments/:id", commentHandler.Delete)

			auth.PUT("/highlight-comments/:id", highlightHandler.Update)
			auth.DELETE("/highlight-comments/:id", highlightHandler.Delete)

			auth.POST("/upload/image", uploadHandler.UploadImage)
		}

		admin := api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		admin.Use(middleware.AdminMiddleware())
		{
			userHandler := handler.NewUserHandler(cfg, dbConn)
			articleHandler := handler.NewArticleHandler(dbConn)
			categoryHandler := handler.NewCategoryHandler(dbConn)
			tagHandler := handler.NewTagHandler(dbConn)
			commentHandler := handler.NewCommentHandler(cfg, dbConn)
			highlightHandler := handler.NewHighlightCommentHandler(cfg, dbConn)
			settingHandler := handler.NewSettingHandler(dbConn)
			guestCommentEmailVerificationHandler := handler.NewGuestCommentEmailVerificationHandler(cfg, dbConn)

			admin.GET("/users", userHandler.GetAllUsers)
			admin.GET("/email-verifications", userHandler.ListEmailVerifications)
			admin.POST("/email-verifications/cleanup", userHandler.CleanupEmailVerifications)
			admin.POST("/email/verification/resend", userHandler.AdminResendEmailVerification)
			admin.POST("/email/verification/invalidate", userHandler.AdminInvalidatePendingEmailChange)
			admin.DELETE("/users/:id", userHandler.DeleteUser)

			admin.GET("/articles", articleHandler.List)
			admin.GET("/articles/:id", articleHandler.GetByID)
			admin.PUT("/articles/:id", articleHandler.Update)
			admin.DELETE("/articles/:id", articleHandler.Delete)

			admin.POST("/categories", categoryHandler.Create)
			admin.PUT("/categories/:id", categoryHandler.Update)
			admin.DELETE("/categories/:id", categoryHandler.Delete)
			admin.GET("/categories", categoryHandler.ListForAdmin)

			admin.POST("/tags", tagHandler.Create)
			admin.PUT("/tags/:id", tagHandler.Update)
			admin.DELETE("/tags/:id", tagHandler.Delete)
			admin.GET("/tags", tagHandler.ListForAdmin)

			admin.GET("/comments", commentHandler.List)
			admin.GET("/articles/by-slug/:slug/comments", commentHandler.GetByArticleForAdmin)
			admin.PUT("/comments/:id", commentHandler.Update)
			admin.DELETE("/comments/:id", commentHandler.Delete)
			admin.GET("/guest-comment/email-verifications", guestCommentEmailVerificationHandler.List)
			admin.POST("/guest-comment/email-verifications/cleanup", guestCommentEmailVerificationHandler.AdminCleanup)
			admin.POST("/guest-comment/email/verification/resend", guestCommentEmailVerificationHandler.AdminResend)
			admin.POST("/guest-comment/email/verification/invalidate", guestCommentEmailVerificationHandler.AdminInvalidate)

			admin.GET("/highlight-comments", highlightHandler.List)
			admin.GET("/articles/by-slug/:slug/highlight-comments", highlightHandler.GetByArticleForAdmin)
			admin.PUT("/highlight-comments/:id", highlightHandler.Update)
			admin.DELETE("/highlight-comments/:id", highlightHandler.Delete)

			admin.GET("/settings", settingHandler.GetAllList)
			admin.GET("/settings/email", settingHandler.GetEmailSettings)
			admin.POST("/settings", settingHandler.Set)
			admin.POST("/settings/batch", settingHandler.SetMultiple)
			admin.DELETE("/settings/:key", settingHandler.Delete)
		}
	}

	r.Static("/uploads", cfg.Upload.Dir)

	r.Run(":" + cfg.Server.Port)
}

func createDatabase(cfg *config.DatabaseConfig) error {
	tempDB, err := repository.NewDB(&config.DatabaseConfig{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		DBName:   "",
		Charset:  cfg.Charset,
	})
	if err != nil {
		return err
	}

	return tempDB.Exec("CREATE DATABASE IF NOT EXISTS " + cfg.DBName + " CHARACTER SET " + cfg.Charset + " COLLATE " + cfg.Charset + "_unicode_ci").Error
}

var _ = os.Stdin
