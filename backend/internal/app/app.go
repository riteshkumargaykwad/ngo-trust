// Package app wires repositories, services, controllers and routes together. Both cmd/api
// and the tests build the application through here, so tests exercise the real wiring.
package app

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/controllers"
	"github.com/trust-ngo/backend/internal/database"
	"github.com/trust-ngo/backend/internal/providers/storage"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/routes"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/utils"
	"gorm.io/gorm"
)

// App is the built application.
type App struct {
	Router   *gin.Engine
	Auth     *services.AuthService
	Users    *services.UserService
	NGOs     *services.NGOService
	Campaign *services.CampaignService
	Category *services.CategoryService
	Audit    *services.AuditService
	JWT      *utils.JWT
}

// New builds the application. It also applies the configured bcrypt cost.
func New(cfg *config.Config, db *gorm.DB, log *slog.Logger) (*App, error) {
	utils.BcryptCost = cfg.BcryptCost

	var store storage.Provider
	switch cfg.StorageDriver {
	case "cloudinary":
		store = storage.NewCloudinary(cfg.CloudinaryName, cfg.CloudinaryKey, cfg.CloudinarySecret, "")
	default:
		local, err := storage.NewLocal(cfg.UploadDir)
		if err != nil {
			return nil, fmt.Errorf("storage: %w", err)
		}
		store = local
	}

	jwt := utils.NewJWT(cfg.JWTSecret, cfg.AccessTokenTTL)
	tx := repositories.NewTransactor(db)

	userRepo := repositories.NewUserRepository(db)
	tokenRepo := repositories.NewRefreshTokenRepository(db)
	resetRepo := repositories.NewPasswordResetRepository(db)
	outboxRepo := repositories.NewOutboxRepository(db)
	ngoRepo := repositories.NewNGORepository(db)
	campaignRepo := repositories.NewCampaignRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	auditRepo := repositories.NewAuditLogRepository(db)

	audit := services.NewAuditService(auditRepo)
	files := services.NewFileService(store, cfg.MaxUploadBytes)
	authSvc := services.NewAuthService(userRepo, tokenRepo, resetRepo, outboxRepo, audit, tx, jwt,
		services.AuthConfig{RefreshTTL: cfg.RefreshTokenTTL, FrontendURL: cfg.FrontendURL})
	userSvc := services.NewUserService(userRepo, audit, tx)
	ngoSvc := services.NewNGOService(ngoRepo, userRepo, outboxRepo, audit, tx, files)
	campaignSvc := services.NewCampaignService(campaignRepo, ngoRepo, categoryRepo, audit, tx, files)
	categorySvc := services.NewCategoryService(categoryRepo, audit, tx)

	router := routes.New(routes.Dependencies{
		Config:   cfg,
		Logger:   log,
		JWT:      jwt,
		Health:   controllers.NewHealthController(database.Pinger{DB: db}, cfg.Version),
		Auth:     controllers.NewAuthController(authSvc),
		User:     controllers.NewUserController(userSvc),
		NGO:      controllers.NewNGOController(ngoSvc, files.MaxBytes()),
		AdminNGO: controllers.NewAdminNGOController(ngoSvc),
		Category: controllers.NewCategoryController(categorySvc),
		Campaign: controllers.NewCampaignController(campaignSvc, files.MaxBytes()),
		File:     controllers.NewFileController(files),
	})
	return &App{Router: router, Auth: authSvc, Users: userSvc, NGOs: ngoSvc, Campaign: campaignSvc,
		Category: categorySvc, Audit: audit, JWT: jwt}, nil
}
