package service

import (
	"context"
	"encoding/json"

	domainerrors "github.com/KOMKZ/go-yogan-domain-option/errors"
	"github.com/KOMKZ/go-yogan-domain-option/model"
	"github.com/KOMKZ/go-yogan-domain-option/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"go.uber.org/zap"
)

type OptionService struct {
	repo   repository.OptionRepository
	logger *logger.CtxZapLogger
}

func NewOptionService(repo repository.OptionRepository, log *logger.CtxZapLogger) *OptionService {
	return &OptionService{repo: repo, logger: log}
}

func (s *OptionService) GetAll(ctx context.Context) ([]model.Option, error) {
	return s.repo.FindAll(ctx)
}

func (s *OptionService) GetByID(ctx context.Context, id uint) (*model.Option, error) {
	opt, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if opt == nil {
		return nil, domainerrors.ErrOptionNotFound
	}
	return opt, nil
}

func (s *OptionService) GetByKey(ctx context.Context, key string) (*model.Option, error) {
	opt, err := s.repo.FindByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	if opt == nil {
		return nil, domainerrors.ErrOptionNotFound
	}
	return opt, nil
}

func (s *OptionService) GetValue(ctx context.Context, key string) (string, error) {
	opt, err := s.GetByKey(ctx, key)
	if err != nil {
		return "", err
	}
	return opt.Value, nil
}

func (s *OptionService) GetByGroupType(ctx context.Context, groupType string) ([]model.Option, error) {
	return s.repo.FindByGroupType(ctx, groupType)
}

type CreateInput struct {
	Key             string
	Value           string
	GroupType       string
	Component       string
	ComponentParams string
}

func (s *OptionService) Create(ctx context.Context, input CreateInput) (*model.Option, error) {
	exists, err := s.repo.ExistsByKey(ctx, input.Key)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domainerrors.ErrKeyExists
	}

	var componentParams model.JSONValue
	if input.ComponentParams != "" {
		_ = json.Unmarshal([]byte(input.ComponentParams), &componentParams)
	}

	groupType := input.GroupType
	if groupType == "" {
		groupType = "system"
	}

	opt := &model.Option{
		Key:             input.Key,
		Value:           input.Value,
		GroupType:       groupType,
		Component:       input.Component,
		ComponentParams: componentParams,
	}

	if err := s.repo.Create(ctx, opt); err != nil {
		s.logger.ErrorCtx(ctx, "create option failed", zap.String("key", input.Key), zap.Error(err))
		return nil, err
	}
	s.logger.InfoCtx(ctx, "option created", zap.Uint("option_id", opt.ID), zap.String("key", opt.Key))
	return opt, nil
}

type UpdateInput struct {
	Value           *string
	GroupType       *string
	Component       *string
	ComponentParams *string
}

func (s *OptionService) Update(ctx context.Context, id uint, input UpdateInput) (*model.Option, error) {
	opt, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Value != nil {
		opt.Value = *input.Value
	}
	if input.GroupType != nil {
		opt.GroupType = *input.GroupType
	}
	if input.Component != nil {
		opt.Component = *input.Component
	}
	if input.ComponentParams != nil {
		var params model.JSONValue
		if *input.ComponentParams != "" {
			_ = json.Unmarshal([]byte(*input.ComponentParams), &params)
		}
		opt.ComponentParams = params
	}

	if err := s.repo.Update(ctx, opt); err != nil {
		return nil, err
	}
	return opt, nil
}

func (s *OptionService) UpdateByKey(ctx context.Context, key string, value string) (*model.Option, error) {
	opt, err := s.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	opt.Value = value
	if err := s.repo.Update(ctx, opt); err != nil {
		return nil, err
	}
	return opt, nil
}

func (s *OptionService) Delete(ctx context.Context, id uint) error {
	_, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return s.repo.DeleteByID(ctx, id)
}

func (s *OptionService) DeleteByKey(ctx context.Context, key string) error {
	_, err := s.GetByKey(ctx, key)
	if err != nil {
		return err
	}
	return s.repo.DeleteByKey(ctx, key)
}
