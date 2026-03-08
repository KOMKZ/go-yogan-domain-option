package service

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"

	domainerrors "github.com/KOMKZ/go-yogan-domain-option/errors"
	"github.com/KOMKZ/go-yogan-domain-option/model"
	"github.com/KOMKZ/go-yogan-domain-option/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

type mockOptionRepo struct {
	mu          sync.RWMutex
	options     map[uint]*model.Option
	byKey       map[string]*model.Option
	nextID      uint
	createErr   error
	updateErr   error
	deleteErr   error
	findByIDErr error
	findByKeyErr error
	findAllErr  error
	findByGroupErr error
	existsByKeyErr error
}

func newMockOptionRepo() *mockOptionRepo {
	return &mockOptionRepo{
		options: make(map[uint]*model.Option),
		byKey:   make(map[string]*model.Option),
		nextID:  1,
	}
}

var _ repository.OptionRepository = (*mockOptionRepo)(nil)

func (m *mockOptionRepo) FindAll(ctx context.Context) ([]model.Option, error) {
	if m.findAllErr != nil {
		return nil, m.findAllErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []model.Option
	for _, o := range m.options {
		result = append(result, *copyOption(o))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Key < result[j].Key })
	return result, nil
}

func (m *mockOptionRepo) FindByID(ctx context.Context, id uint) (*model.Option, error) {
	if m.findByIDErr != nil {
		return nil, m.findByIDErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.options[id]
	if !ok {
		return nil, nil
	}
	return copyOption(o), nil
}

func (m *mockOptionRepo) FindByKey(ctx context.Context, key string) (*model.Option, error) {
	if m.findByKeyErr != nil {
		return nil, m.findByKeyErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.byKey[key]
	if !ok {
		return nil, nil
	}
	return copyOption(o), nil
}

func (m *mockOptionRepo) FindByGroupType(ctx context.Context, groupType string) ([]model.Option, error) {
	if m.findByGroupErr != nil {
		return nil, m.findByGroupErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []model.Option
	for _, o := range m.options {
		if o.GroupType == groupType {
			result = append(result, *copyOption(o))
		}
	}
	return result, nil
}

func (m *mockOptionRepo) ExistsByKey(ctx context.Context, key string) (bool, error) {
	if m.existsByKeyErr != nil {
		return false, m.existsByKeyErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.byKey[key]
	return ok, nil
}

func (m *mockOptionRepo) Create(ctx context.Context, option *model.Option) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if option.ID == 0 {
		option.ID = m.nextID
		m.nextID++
	}
	m.options[option.ID] = copyOption(option)
	m.byKey[option.Key] = m.options[option.ID]
	return nil
}

func (m *mockOptionRepo) Update(ctx context.Context, option *model.Option) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.options[option.ID]
	if old != nil {
		delete(m.byKey, old.Key)
	}
	m.options[option.ID] = copyOption(option)
	m.byKey[option.Key] = m.options[option.ID]
	return nil
}

func (m *mockOptionRepo) DeleteByID(ctx context.Context, id uint) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	o := m.options[id]
	if o != nil {
		delete(m.byKey, o.Key)
		delete(m.options, id)
	}
	return nil
}

func (m *mockOptionRepo) DeleteByKey(ctx context.Context, key string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	o := m.byKey[key]
	if o != nil {
		delete(m.options, o.ID)
		delete(m.byKey, key)
	}
	return nil
}

func copyOption(o *model.Option) *model.Option {
	if o == nil {
		return nil
	}
	cp := *o
	return &cp
}

func strPtr(s string) *string { return &s }

// === Create ===

func TestOptionService_Create_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	opt, err := svc.Create(ctx, CreateInput{
		Key:       "site_name",
		Value:     "My Site",
		GroupType: "system",
		Component: "input",
	})
	if err != nil {
		t.Fatalf("Create() err = %v", err)
	}
	if opt.Key != "site_name" {
		t.Errorf("Key = %q, want site_name", opt.Key)
	}
	if opt.Value != "My Site" {
		t.Errorf("Value = %q, want My Site", opt.Value)
	}
	if opt.GroupType != "system" {
		t.Errorf("GroupType = %q, want system", opt.GroupType)
	}
	if opt.Component != "input" {
		t.Errorf("Component = %q, want input", opt.Component)
	}
}

func TestOptionService_Create_DefaultGroupType(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	opt, err := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if opt.GroupType != "system" {
		t.Errorf("GroupType = %q, want system", opt.GroupType)
	}
}

func TestOptionService_Create_WithComponentParams(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	opt, err := svc.Create(ctx, CreateInput{
		Key:             "theme",
		Value:           "dark",
		ComponentParams: `{"options":["dark","light"]}`,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if opt.ComponentParams == nil {
		t.Fatal("ComponentParams should not be nil")
	}
}

func TestOptionService_Create_InvalidComponentParams(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	opt, err := svc.Create(ctx, CreateInput{
		Key:             "k",
		Value:           "v",
		ComponentParams: `{invalid}`,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if opt.ComponentParams != nil {
		t.Errorf("ComponentParams = %v, want nil for invalid json", opt.ComponentParams)
	}
}

func TestOptionService_Create_KeyExists(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "dup", Value: "a"})
	_, err := svc.Create(ctx, CreateInput{Key: "dup", Value: "b"})
	if err != domainerrors.ErrKeyExists {
		t.Errorf("err = %v, want ErrKeyExists", err)
	}
}

func TestOptionService_Create_ExistsByKeyErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.existsByKeyErr = errors.New("check failed")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.Create(context.Background(), CreateInput{Key: "k", Value: "v"})
	if err == nil || err.Error() != "check failed" {
		t.Errorf("err = %v, want check failed", err)
	}
}

func TestOptionService_Create_RepoCreateErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.createErr = errors.New("db error")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.Create(context.Background(), CreateInput{Key: "k", Value: "v"})
	if err == nil || err.Error() != "db error" {
		t.Errorf("err = %v, want db error", err)
	}
}

// === GetByID ===

func TestOptionService_GetByID_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	got, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("ID = %d, want %d", got.ID, created.ID)
	}
}

func TestOptionService_GetByID_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetByID(context.Background(), 999)
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_GetByID_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByIDErr = errors.New("db error")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetByID(context.Background(), 1)
	if err == nil || err.Error() != "db error" {
		t.Errorf("err = %v, want db error", err)
	}
}

// === GetByKey ===

func TestOptionService_GetByKey_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "mykey", Value: "myval"})
	got, err := svc.GetByKey(ctx, "mykey")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.Value != "myval" {
		t.Errorf("Value = %q, want myval", got.Value)
	}
}

func TestOptionService_GetByKey_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetByKey(context.Background(), "nonexist")
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_GetByKey_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByKeyErr = errors.New("key lookup failed")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetByKey(context.Background(), "k")
	if err == nil || err.Error() != "key lookup failed" {
		t.Errorf("err = %v, want key lookup failed", err)
	}
}

// === GetValue ===

func TestOptionService_GetValue_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "k", Value: "hello"})
	val, err := svc.GetValue(ctx, "k")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if val != "hello" {
		t.Errorf("val = %q, want hello", val)
	}
}

func TestOptionService_GetValue_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetValue(context.Background(), "nope")
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

// === GetAll ===

func TestOptionService_GetAll_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "a", Value: "1"})
	_, _ = svc.Create(ctx, CreateInput{Key: "b", Value: "2"})
	all, err := svc.GetAll(ctx)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(all) != 2 {
		t.Errorf("len = %d, want 2", len(all))
	}
}

func TestOptionService_GetAll_Empty(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	all, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(all) != 0 {
		t.Errorf("len = %d, want 0", len(all))
	}
}

func TestOptionService_GetAll_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findAllErr = errors.New("db error")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetAll(context.Background())
	if err == nil || err.Error() != "db error" {
		t.Errorf("err = %v, want db error", err)
	}
}

// === GetByGroupType ===

func TestOptionService_GetByGroupType_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "a", Value: "1", GroupType: "system"})
	_, _ = svc.Create(ctx, CreateInput{Key: "b", Value: "2", GroupType: "email"})
	_, _ = svc.Create(ctx, CreateInput{Key: "c", Value: "3", GroupType: "system"})

	result, err := svc.GetByGroupType(ctx, "system")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result) != 2 {
		t.Errorf("len = %d, want 2", len(result))
	}
}

func TestOptionService_GetByGroupType_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByGroupErr = errors.New("group error")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.GetByGroupType(context.Background(), "system")
	if err == nil || err.Error() != "group error" {
		t.Errorf("err = %v, want group error", err)
	}
}

// === Update ===

func TestOptionService_Update_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "old", GroupType: "system"})
	newVal := "new"
	updated, err := svc.Update(ctx, created.ID, UpdateInput{Value: &newVal})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Value != "new" {
		t.Errorf("Value = %q, want new", updated.Value)
	}
}

func TestOptionService_Update_AllFields(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	val := "v2"
	grp := "email"
	comp := "textarea"
	params := `{"rows":5}`
	updated, err := svc.Update(ctx, created.ID, UpdateInput{
		Value:           &val,
		GroupType:       &grp,
		Component:       &comp,
		ComponentParams: &params,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Value != "v2" || updated.GroupType != "email" || updated.Component != "textarea" {
		t.Errorf("fields not updated: %+v", updated)
	}
	if updated.ComponentParams == nil {
		t.Error("ComponentParams should not be nil")
	}
}

func TestOptionService_Update_ClearComponentParams(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v", ComponentParams: `{"a":1}`})
	empty := ""
	updated, err := svc.Update(ctx, created.ID, UpdateInput{ComponentParams: &empty})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.ComponentParams != nil {
		t.Errorf("ComponentParams = %v, want nil", updated.ComponentParams)
	}
}

func TestOptionService_Update_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	v := "x"
	_, err := svc.Update(context.Background(), 999, UpdateInput{Value: &v})
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_Update_FindByIDErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByIDErr = errors.New("find failed")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	v := "x"
	_, err := svc.Update(context.Background(), 1, UpdateInput{Value: &v})
	if err == nil || err.Error() != "find failed" {
		t.Errorf("err = %v, want find failed", err)
	}
}

func TestOptionService_Update_RepoUpdateErr(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()
	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	repo.updateErr = errors.New("update failed")
	v := "new"
	_, err := svc.Update(ctx, created.ID, UpdateInput{Value: &v})
	if err == nil || err.Error() != "update failed" {
		t.Errorf("err = %v, want update failed", err)
	}
}

// === UpdateByKey ===

func TestOptionService_UpdateByKey_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "mykey", Value: "old"})
	updated, err := svc.UpdateByKey(ctx, "mykey", "new")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Value != "new" {
		t.Errorf("Value = %q, want new", updated.Value)
	}
}

func TestOptionService_UpdateByKey_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	_, err := svc.UpdateByKey(context.Background(), "nope", "v")
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_UpdateByKey_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()
	_, _ = svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	repo.updateErr = errors.New("update failed")

	_, err := svc.UpdateByKey(ctx, "k", "new")
	if err == nil || err.Error() != "update failed" {
		t.Errorf("err = %v, want update failed", err)
	}
}

// === Delete ===

func TestOptionService_Delete_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() err = %v", err)
	}
	_, err := svc.GetByID(ctx, created.ID)
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("GetByID after delete: err = %v", err)
	}
}

func TestOptionService_Delete_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	err := svc.Delete(context.Background(), 999)
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_Delete_FindByIDErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByIDErr = errors.New("find failed")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	err := svc.Delete(context.Background(), 1)
	if err == nil || err.Error() != "find failed" {
		t.Errorf("err = %v, want find failed", err)
	}
}

func TestOptionService_Delete_RepoDeleteErr(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()
	created, _ := svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	repo.deleteErr = errors.New("delete failed")

	err := svc.Delete(ctx, created.ID)
	if err == nil || err.Error() != "delete failed" {
		t.Errorf("err = %v, want delete failed", err)
	}
}

// === DeleteByKey ===

func TestOptionService_DeleteByKey_Success(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()

	_, _ = svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	if err := svc.DeleteByKey(ctx, "k"); err != nil {
		t.Fatalf("DeleteByKey() err = %v", err)
	}
	_, err := svc.GetByKey(ctx, "k")
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("GetByKey after delete: err = %v", err)
	}
}

func TestOptionService_DeleteByKey_NotFound(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	err := svc.DeleteByKey(context.Background(), "nope")
	if err != domainerrors.ErrOptionNotFound {
		t.Errorf("err = %v, want ErrOptionNotFound", err)
	}
}

func TestOptionService_DeleteByKey_RepoErr(t *testing.T) {
	repo := newMockOptionRepo()
	svc := NewOptionService(repo, logger.GetLogger("option_test"))
	ctx := context.Background()
	_, _ = svc.Create(ctx, CreateInput{Key: "k", Value: "v"})
	repo.deleteErr = errors.New("delete failed")

	err := svc.DeleteByKey(ctx, "k")
	if err == nil || err.Error() != "delete failed" {
		t.Errorf("err = %v, want delete failed", err)
	}
}

func TestOptionService_DeleteByKey_FindByKeyErr(t *testing.T) {
	repo := newMockOptionRepo()
	repo.findByKeyErr = errors.New("key lookup failed")
	svc := NewOptionService(repo, logger.GetLogger("option_test"))

	err := svc.DeleteByKey(context.Background(), "k")
	if err == nil || err.Error() != "key lookup failed" {
		t.Errorf("err = %v, want key lookup failed", err)
	}
}
