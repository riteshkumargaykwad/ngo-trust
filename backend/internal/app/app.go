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
	"github.com/trust-ngo/backend/internal/providers/mailer"
	"github.com/trust-ngo/backend/internal/providers/payment"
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

	// Phase 4
	Donations     *services.DonationService
	Subscriptions *services.SubscriptionService
	Emails        *services.EmailService // nil when SMTP_HOST is not set
	Payments      payment.Provider
	Dashboard     *services.DashboardService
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

	// Phase 4: payments, donations, monthly gifts, email delivery
	var provider payment.Provider
	switch cfg.PaymentProvider {
	case "razorpay":
		provider = payment.NewRazorpay(cfg.RazorpayKeyID, cfg.RazorpayKeySecret, cfg.RazorpayWebhookKey, "")
	default:
		provider = payment.NewMock(cfg.MockPaymentSecret)
		if cfg.IsProduction() {
			log.Warn("the MOCK payment provider is active in production")
		}
	}
	checkoutKey := ""
	if cfg.PaymentProvider == "razorpay" {
		checkoutKey = cfg.RazorpayKeyID // the key id is public by design; the secret never leaves the server
	}
	donationRepo := repositories.NewDonationRepository(db)
	allocationRepo := repositories.NewAllocationRepository(db)
	milestoneRepo := repositories.NewMilestoneRepository(db)
	subscriptionRepo := repositories.NewSubscriptionRepository(db)
	donationSvc := services.NewDonationService(donationRepo, allocationRepo, campaignRepo, milestoneRepo, outboxRepo,
		audit, tx, provider, services.DonationConfig{FrontendURL: cfg.FrontendURL, CheckoutKey: checkoutKey})
	subscriptionSvc := services.NewSubscriptionService(subscriptionRepo, userRepo, campaignRepo, outboxRepo,
		donationSvc, audit, tx, cfg.FrontendURL, log)
	dashboardRepo := repositories.NewDashboardRepository(db)
	dashboardSvc := services.NewDashboardService(dashboardRepo, donationRepo, subscriptionRepo, ngoRepo, auditRepo)
	var emailSvc *services.EmailService
	if cfg.SMTPHost != "" {
		smtp, err := mailer.NewSMTP(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
		if err != nil {
			return nil, fmt.Errorf("smtp: %w", err)
		}
		emailSvc = services.NewEmailService(outboxRepo, smtp, cfg.FrontendURL, log)
	}

	router := routes.New(routes.Dependencies{
		Config:    cfg,
		Logger:    log,
		JWT:       jwt,
		Health:    controllers.NewHealthController(database.Pinger{DB: db}, cfg.Version),
		Auth:      controllers.NewAuthController(authSvc),
		User:      controllers.NewUserController(userSvc),
		NGO:       controllers.NewNGOController(ngoSvc, files.MaxBytes()),
		AdminNGO:  controllers.NewAdminNGOController(ngoSvc),
		Category:  controllers.NewCategoryController(categorySvc),
		Campaign:  controllers.NewCampaignController(campaignSvc, files.MaxBytes()),
		File:      controllers.NewFileController(files),
		Donation:  controllers.NewDonationController(donationSvc, subscriptionSvc, cfg.FrontendURL),
		Payment:   controllers.NewPaymentController(donationSvc),
		Dashboard: controllers.NewDashboardController(dashboardSvc, campaignSvc),
	})
	return &App{Router: router, Auth: authSvc, Users: userSvc, NGOs: ngoSvc, Campaign: campaignSvc,
		Category: categorySvc, Audit: audit, JWT: jwt, Donations: donationSvc, Subscriptions: subscriptionSvc,
		Emails: emailSvc, Payments: provider, Dashboard: dashboardSvc}, nil
}
