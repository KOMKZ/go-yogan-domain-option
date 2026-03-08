package repository

import (
	"testing"
)

func TestOptionRepository_InterfaceExists(t *testing.T) {
	var _ OptionRepository = nil
	_ = (*OptionRepository)(nil)
}
