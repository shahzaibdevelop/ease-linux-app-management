//go:build !linux || !cgo

package window

import (
	"ease.local/appmanager/internal/manager"
	"fmt"
)

func Show(*manager.Manager, []string) error { return fmt.Errorf("Ease requires Linux and CGO enabled") }

func ShowRemoval(*manager.Manager, string) error {
	return fmt.Errorf("Ease requires Linux and CGO enabled")
}
