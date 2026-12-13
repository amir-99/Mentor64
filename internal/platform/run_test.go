package platform

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestConfigurationFailure(t *testing.T) {
	t.Setenv("DB_PASSWORD_FILE", t.TempDir()+"/missing")
	err := connect(t.Context(), nil)
	if !errors.Is(err, os.ErrNotExist) || category(err) != "startup_or_runtime" || category(context.DeadlineExceeded) != "timeout" {
		t.Fatal(err)
	}
}
