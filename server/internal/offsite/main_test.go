package offsite

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	keyWorkFactor = 10 // fast keys; OpenKey reads the factor from the file
	os.Exit(m.Run())
}
