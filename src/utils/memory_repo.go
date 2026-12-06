package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"sort"
	"sync"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

// MemoryRepo is a generic, concurrency-safe in-memory repository.
// It can optionally be persisted to a JSON file (see NewMemoryRepo).
type MemoryRepo[T base.Modelable] struct {
	mu       sync.RWMutex
	data     map[uuid.UUID]T
	datafile string
}

//* Constructor

// NewMemoryRepo creates an empty MemoryRepo.
//
// filename is optional: when omitted, the data lives only in memory.
// When given, data is loaded from that JSON file on creation and written
// back to it after every change. Only the first value is used.
func NewMemoryRepo[T base.Modelable](filename ...string) *MemoryRepo[T] {
	r := &MemoryRepo[T]{data: map[uuid.UUID]T{}}

	if len(filename) > 0 {
		r.datafile = filename[0]
		r.load()
	}

	return r
}

//* Repository

func (r *MemoryRepo[T]) Save(_ context.Context, m *T) error {
	if m == nil {
		return fmt.Errorf("you cant insert nil value: %w", domain.ErrInvalidInput)
	}

	id, err := uuid.Parse((*m).GetStringID())

	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[id]; ok {
		return fmt.Errorf("%s: %w", id, domain.ErrAlreadyExists)
	}

	r.data[id] = *m
	r.persist()

	return nil
}

func (r *MemoryRepo[T]) Find(_ context.Context) ([]T, error) {
	return r.all(), nil
}

// FindByID returns domain.ErrNotFound when the model doesn't exist.
func (r *MemoryRepo[T]) FindByID(_ context.Context, ID uuid.UUID) (*T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	m, ok := r.data[ID]

	if !ok {
		return nil, fmt.Errorf("%s: %w", ID, domain.ErrNotFound)
	}

	return &m, nil
}

// FindByField returns the first model whose field fld equals val,
// or domain.ErrNotFound when there is none.
func (r *MemoryRepo[T]) FindByField(_ context.Context, fld string, val any) (*T, error) {
	mdls := r.all()

	var model *T

	for _, mdl := range mdls {
		fv, err := GetStructField(mdl, fld)

		if err != nil {
			return nil, err
		}

		if !IsSameType(fv, val) {
			return nil, fmt.Errorf("the value of the field %q is %T and you send a %T: %w", fld, fv, val, domain.ErrInvalidInput)
		}

		if fv == val {
			model = &mdl
			break
		}
	}

	if model == nil {
		return nil, fmt.Errorf("%s == %v: %w", fld, val, domain.ErrNotFound)
	}

	return model, nil
}

func (r *MemoryRepo[T]) FindWhere(_ context.Context, fld, cond string, val any) ([]T, error) {
	mdls := r.all()

	ms := []T{}

	for _, mdl := range mdls {
		fv, err := GetStructField(mdl, fld)

		if err != nil {
			return nil, err
		}

		var statement bool

		switch cond {
		case "==":
			statement = reflect.DeepEqual(fv, val)
		case "!=":
			statement = !reflect.DeepEqual(fv, val)
		default:
			return nil, fmt.Errorf("invalid condition %q: %w", cond, domain.ErrInvalidInput)
		}

		if statement {
			ms = append(ms, mdl)
		}
	}

	return ms, nil
}

func (r *MemoryRepo[T]) FindOrderBy(_ context.Context, field string, ord string) ([]T, error) {
	ps := r.all()

	switch ord {
	case "ASC":
		sort.Slice(ps, func(i, j int) bool {
			return ps[i].GetCreatedDate() < ps[j].GetCreatedDate()
		})
	case "DESC":
		sort.Slice(ps, func(i, j int) bool {
			return ps[i].GetCreatedDate() > ps[j].GetCreatedDate()
		})
	default:
		return nil, fmt.Errorf("invalid order method. use 'ASC' or 'DESC': %w", domain.ErrInvalidInput)
	}

	return ps, nil
}

func (r *MemoryRepo[T]) Update(ctx context.Context, ID uuid.UUID, uf base.UpdateFields) error {
	if uf == nil {
		return fmt.Errorf("you cant insert nil: %w", domain.ErrInvalidInput)
	}

	return r.Modify(ctx, ID, func(m *T) error {
		return UpdateStructFields(m, uf)
	})
}

func (r *MemoryRepo[T]) UpdateField(ctx context.Context, ID uuid.UUID, fld string, val any) error {
	return r.Modify(ctx, ID, func(m *T) error {
		return SetStructField(m, fld, val)
	})
}

// RemoveWhere deletes every model for which fn returns true and returns how
// many were deleted.
func (r *MemoryRepo[T]) RemoveWhere(fn func(m T) bool) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	removed := 0

	for id, m := range r.data {
		if fn(m) {
			delete(r.data, id)
			removed++
		}
	}

	if removed > 0 {
		r.persist()
	}

	return removed
}

func (r *MemoryRepo[T]) Remove(_ context.Context, ID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[ID]; !ok {
		return fmt.Errorf("%s: %w", ID, domain.ErrNotFound)
	}

	delete(r.data, ID)
	r.persist()

	return nil
}

// Modify reads the model ID, applies fn to it and saves the result, all under
// the lock, so concurrent calls never overwrite each other's changes.
// If fn returns an error nothing is saved.
func (r *MemoryRepo[T]) Modify(_ context.Context, ID uuid.UUID, fn func(m *T) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	m, ok := r.data[ID]

	if !ok {
		return fmt.Errorf("%s: %w", ID, domain.ErrNotFound)
	}

	if err := fn(&m); err != nil {
		return err
	}

	r.data[ID] = m
	r.persist()

	return nil
}

//* Local

func (r *MemoryRepo[T]) load() {
	raw, err := os.ReadFile(r.datafile)

	if err != nil {
		if os.IsNotExist(err) {
			if err := os.WriteFile(r.datafile, []byte("{}"), 0644); err != nil {
				log.Fatal("error creating file: ", err)
			}
			return
		}
		log.Fatal("error reading file: ", err)
	}

	if len(raw) == 0 {
		return
	}

	if err := json.Unmarshal(raw, &r.data); err != nil {
		log.Fatal("error unmarshalling JSON: ", err)
	}
}

func (r *MemoryRepo[T]) persist() {
	if r.datafile == "" {
		return
	}

	raw, err := json.MarshalIndent(r.data, "", "  ")
	if err != nil {
		fmt.Println("Error marshalling JSON:", err)
		return
	}

	if err := os.WriteFile(r.datafile, raw, 0644); err != nil {
		fmt.Println("Error writing file:", err)
	}
}

func (r *MemoryRepo[T]) all() []T {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var ms []T

	for _, m := range r.data {
		ms = append(ms, m)
	}

	return ms
}

func (r *MemoryRepo[T]) clear() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id := range r.data {
		delete(r.data, id)
	}

	r.persist()

	return nil
}
