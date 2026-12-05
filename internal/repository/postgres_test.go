package repository_test

import (
	"os"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/testpostgres"
)

func TestMain(m *testing.M) {
	os.Exit(testpostgres.Run(m))
}
