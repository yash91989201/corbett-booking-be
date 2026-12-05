package service

import (
	"sync"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

const testStaffPassword = "correct horse battery staple"

func TestBootstrapSuperAdminSingleton(t *testing.T) {
	database := testutil.NewDatabase(t)
	auth := NewAuthService(nil, repository.NewSessionRepository(database), false, time.Hour)
	accounts := NewAccountService(repository.NewAccountRepository(database), repository.NewUserRepository(database), repository.NewAdminRepository(database), auth)

	var wait sync.WaitGroup
	var mu sync.Mutex
	created := 0
	for index := 0; index < 6; index++ {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			ok, err := accounts.Bootstrap("super"+string(rune('a'+index))+"@example.com", testStaffPassword, false)
			if err != nil {
				t.Errorf("Bootstrap() error = %v", err)
				return
			}
			mu.Lock()
			if ok {
				created++
			}
			mu.Unlock()
		}(index)
	}
	wait.Wait()
	if created != 1 {
		t.Fatalf("created = %d, want exactly 1", created)
	}
	repositoryAccounts := repository.NewAccountRepository(database)
	superAdmins, err := repositoryAccounts.ListByRole(model.RoleSuperAdmin)
	if err != nil || len(superAdmins) != 1 {
		t.Fatalf("super admins = %#v, %v", superAdmins, err)
	}
	first := superAdmins[0]

	repeated, err := accounts.Bootstrap("later@example.com", "another strong passphrase", false)
	if err != nil || repeated {
		t.Fatalf("repeated Bootstrap() = %v, %v; want false, nil", repeated, err)
	}
	unchanged, err := repositoryAccounts.ListByRole(model.RoleSuperAdmin)
	if err != nil || len(unchanged) != 1 || unchanged[0].ID != first.ID || unchanged[0].Email != first.Email {
		t.Fatalf("repeated bootstrap changed singleton: %#v, %v", unchanged, err)
	}

	rotated, err := accounts.Bootstrap("recovered@example.com", "a recovered strong passphrase", true)
	if err != nil || !rotated {
		t.Fatalf("Bootstrap(rotate) = %v, %v", rotated, err)
	}
	recovered, err := repositoryAccounts.ListByRole(model.RoleSuperAdmin)
	if err != nil || len(recovered) != 1 || recovered[0].Email != "recovered@example.com" {
		t.Fatalf("recovered singleton = %#v, %v", recovered, err)
	}
	if auth.ComparePassword("a recovered strong passphrase", *recovered[0].PasswordHash) != nil {
		t.Fatal("rotated password does not match")
	}
}
