package do

import (
	"context"
	"testing"

	"github.com/KOMKZ/go-yogan-domain-option/model"
	"github.com/KOMKZ/go-yogan-domain-option/repository"
	"github.com/KOMKZ/go-yogan-domain-option/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
)

type stubOptionRepo struct{}

var _ repository.OptionRepository = (*stubOptionRepo)(nil)

func (s *stubOptionRepo) FindAll(ctx context.Context) ([]model.Option, error)                    { return nil, nil }
func (s *stubOptionRepo) FindByID(ctx context.Context, id uint) (*model.Option, error)           { return nil, nil }
func (s *stubOptionRepo) FindByKey(ctx context.Context, key string) (*model.Option, error)       { return nil, nil }
func (s *stubOptionRepo) FindByGroupType(ctx context.Context, groupType string) ([]model.Option, error) { return nil, nil }
func (s *stubOptionRepo) ExistsByKey(ctx context.Context, key string) (bool, error)              { return false, nil }
func (s *stubOptionRepo) Create(ctx context.Context, option *model.Option) error                 { return nil }
func (s *stubOptionRepo) Update(ctx context.Context, option *model.Option) error                 { return nil }
func (s *stubOptionRepo) DeleteByID(ctx context.Context, id uint) error                          { return nil }
func (s *stubOptionRepo) DeleteByKey(ctx context.Context, key string) error                      { return nil }

func TestProvideOptionService_Success(t *testing.T) {
	injector := do.New()
	do.ProvideNamedValue(injector, "option", logger.GetLogger("option_test"))
	do.Provide(injector, func(i do.Injector) (repository.OptionRepository, error) {
		return &stubOptionRepo{}, nil
	})
	do.Provide(injector, ProvideOptionService)

	svc, err := do.Invoke[*service.OptionService](injector)
	if err != nil {
		t.Fatalf("ProvideOptionService err = %v", err)
	}
	if svc == nil {
		t.Fatal("service should not be nil")
	}
}

func TestProvideOptionService_MissingRepo(t *testing.T) {
	injector := do.New()
	do.Provide(injector, ProvideOptionService)

	_, err := do.Invoke[*service.OptionService](injector)
	if err == nil {
		t.Fatal("expected error for missing repo dependency")
	}
}
