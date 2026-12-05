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
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

type App struct {
	Cfg              *config.Config
	DB               *sqlx.DB
	AuthService      *service.AuthService
	UserService      *service.UserService
	EmailService     *service.EmailService
	FileService      *service.FileService
	AdminService     *service.AdminService
	WorkspaceService *service.WorkspaceService
	APITokenService  *service.APITokenService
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
	var fileStorage storage.Storage
	switch cfg.StorageDriver {
	case "local":
		fileStorage, err = storage.NewLocalStorage(cfg.StorageLocalDir)
	default:
		fileStorage, err = storage.NewS3Storage(storage.S3Config{
			Region: cfg.S3Region, Bucket: cfg.S3Bucket,
			AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, Endpoint: cfg.S3Endpoint,
			PresignExpiryPublic: cfg.S3PresignExpiryPublic, PresignExpiryPrivate: cfg.S3PresignExpiryPrivate,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("initialize storage: %w", err)
	}
	fileService := service.NewFileService(files, fileStorage)
	workspaceService := service.NewWorkspaceService(
		workspaces, members, invitations, workspaceAuditEvents, users,
		email,
	)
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
		EmailService:     email,
		FileService:      fileService,
		AdminService:     service.NewAdminService(adminEvents, users, auth, cfg.AdminEmails),
		WorkspaceService: workspaceService,
		APITokenService:  apiTokenService,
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
