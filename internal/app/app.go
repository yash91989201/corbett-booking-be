package app

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/brand"
	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/db"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/service/mailer"
	"github.com/yash91989201/corbett-booking-be/internal/service/payment"
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

type App struct {
	Cfg                 *config.Config
	DB                  *sqlx.DB
	AuthService         *service.AuthService
	UserService         *service.UserService
	EmailService        *service.EmailService
	FileService         *service.FileService
	SubscriptionService *service.SubscriptionService
	AdminService        *service.AdminService
	PaymentService      payment.Provider
	WorkspaceService    *service.WorkspaceService
	APITokenService     *service.APITokenService
}

func New(cfg *config.Config) (*App, error) {
	database, err := db.Init(cfg.DBConnection)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}
	initialized := false
	defer func() {
		if !initialized {
			_ = database.Close()
		}
	}()
	err = db.RunMigrations(database.DB)
	if err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	users := repository.NewUserRepository(database)
	tokens := repository.NewTokenRepository(database)
	sessions := repository.NewSessionRepository(database)
	files := repository.NewFileRepository(database)
	subscriptions := repository.NewSubscriptionRepository(database)
	adminEvents := repository.NewAdminRepository(database)
	workspaces := repository.NewWorkspaceRepository(database)
	members := repository.NewWorkspaceMemberRepository(database)
	invitations := repository.NewWorkspaceInvitationRepository(database)
	workspaceAuditEvents := repository.NewWorkspaceAuditRepository(database)
	mailProvider, err := mailer.NewProvider(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize mail provider: %w", err)
	}
	email := service.NewEmailService(mailProvider, cfg.AppURL, brand.Name)
	fileStorage, err := storage.NewS3Storage(storage.S3Config{
		Region: cfg.S3Region, Bucket: cfg.S3Bucket,
		AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, Endpoint: cfg.S3Endpoint,
		PresignExpiryPublic: cfg.S3PresignExpiryPublic, PresignExpiryPrivate: cfg.S3PresignExpiryPrivate,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize storage: %w", err)
	}
	fileService := service.NewFileService(files, fileStorage)
	subscriptionService := service.NewSubscriptionService(subscriptions, adminEvents)
	workspaceService := service.NewWorkspaceService(
		workspaces, members, invitations, workspaceAuditEvents, users,
		subscriptionService, email,
	)
	paymentProvider, err := payment.NewProvider(cfg, subscriptionService)
	if err != nil {
		return nil, fmt.Errorf("initialize payment provider: %w", err)
	}
	auth := service.NewAuthService(
		users, tokens, sessions, workspaceService, email,
		cfg.IsProduction(), cfg.SessionExpiry, cfg.TokenEmailVerifyExpiry,
		cfg.TokenPasswordResetExpiry, cfg.TokenEmailChangeExpiry, cfg.TokenMagicLinkExpiry,
	)
	userService := service.NewUserService(users,
		fileService,
		email, workspaceService,
	)
	apiTokenService := service.NewAPITokenService(repository.NewAPITokenRepository(database), workspaceService)
	auth.UseAPITokens(apiTokenService)
	application := &App{
		Cfg: cfg, DB: database, AuthService: auth, UserService: userService,
		EmailService:        email,
		FileService:         fileService,
		SubscriptionService: subscriptionService,
		AdminService:        service.NewAdminService(adminEvents, users, auth, cfg.AdminEmails),
		PaymentService:      paymentProvider,
		WorkspaceService:    workspaceService,
		APITokenService:     apiTokenService,
	}
	initialized = true
	return application, nil
}

func (a *App) Close() error {
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}
