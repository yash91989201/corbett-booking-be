package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/db"
	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

type App struct {
	Cfg            *config.Config
	DB             *sqlx.DB
	AuthService    *service.AuthService
	UserService    *service.UserService
	AccountService *service.AccountService
	BookingService *service.BookingService
	CatalogService *service.CatalogService
	cleanupCancel  context.CancelFunc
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
	if err := db.RunMigrations(database.DB); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	users := repository.NewUserRepository(database)
	sessions := repository.NewSessionRepository(database)
	adminEvents := repository.NewAdminRepository(database)
	accounts := repository.NewAccountRepository(database)
	cipher, err := identitycrypto.New(cfg.BookingIdentityKey, cfg.BookingIdentityKeyID)
	if err != nil {
		return nil, fmt.Errorf("initialize booking identity encryption: %w", err)
	}
	auth := service.NewAuthService(users, sessions, cfg.IsProduction(), cfg.SessionExpiry)
	auth.UseAccounts(accounts)
	store, err := newStorage(cfg)
	if err != nil {
		return nil, err
	}
	bookings := service.NewBookingService(repository.NewBookingRepository(database), cipher)
	bookings.UseDocuments(repository.NewBookingDocumentRepository(database), store)
	bookings.UseChangeHistory(repository.NewBookingChangeRepository(database))
	bookings.UseRunRecords(repository.NewBookingRunRepository(database))
	bookings.UseOTPReuse(cfg.BookingOTPReuseApproved)
	bookings.UseDryRun(cfg.BookingDryRunApproved)
	cleanupContext, cleanupCancel := context.WithCancel(context.Background())
	bookings.StartCleanup(cleanupContext, 10*time.Minute)
	application := &App{
		Cfg:            cfg,
		DB:             database,
		AuthService:    auth,
		UserService:    service.NewUserService(users),
		AccountService: service.NewAccountService(accounts, users, adminEvents, auth),
		BookingService: bookings,
		CatalogService: service.NewCatalogService(repository.NewCatalogRepository(database)),
		cleanupCancel:  cleanupCancel,
	}
	initialized = true
	return application, nil
}

// newStorage selects the private object store from deployment configuration.
func newStorage(cfg *config.Config) (storage.Storage, error) {
	if cfg.StorageDriver == "local" {
		store, err := storage.NewLocalStorage(cfg.StorageLocalDir)
		if err != nil {
			return nil, fmt.Errorf("initialize local storage: %w", err)
		}
		return store, nil
	}
	store, err := storage.NewS3Storage(storage.S3Config{
		Region: cfg.S3Region, Bucket: cfg.S3Bucket,
		AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, Endpoint: cfg.S3Endpoint,
		PresignExpiryPublic: cfg.S3PresignExpiryPublic, PresignExpiryPrivate: cfg.S3PresignExpiryPrivate,
	})
	if err != nil {
		return nil, fmt.Errorf("initialize S3 storage: %w", err)
	}
	return store, nil
}

func (a *App) Close() error {
	if a.cleanupCancel != nil {
		a.cleanupCancel()
	}
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}
