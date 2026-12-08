package app

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/db"
	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

type App struct {
	Cfg            *config.Config
	DB             *sqlx.DB
	AuthService    *service.AuthService
	UserService    *service.UserService
	AccountService *service.AccountService
	BookingService *service.BookingService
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
	application := &App{
		Cfg:            cfg,
		DB:             database,
		AuthService:    auth,
		UserService:    service.NewUserService(users),
		AccountService: service.NewAccountService(accounts, users, adminEvents, auth),
		BookingService: service.NewBookingService(repository.NewBookingRepository(database), cipher),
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
