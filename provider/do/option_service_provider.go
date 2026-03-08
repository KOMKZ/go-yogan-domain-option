package do

import (
	"github.com/KOMKZ/go-yogan-domain-option/repository"
	"github.com/KOMKZ/go-yogan-domain-option/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

// ---- Repository Providers ----

func ProvideOptionRepository(i do.Injector) (repository.OptionRepository, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}
	return repository.NewOptionMySQLRepository(db), nil
}

// ---- Service Providers ----

func ProvideOptionService(i do.Injector) (*service.OptionService, error) {
	repo, err := do.Invoke[repository.OptionRepository](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "option")
	return service.NewOptionService(repo, log), nil
}
