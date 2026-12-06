package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"
	"sort"
	"sync"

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

//* Persistence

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

// persist writes the data to the JSON file, if any. Callers must hold the lock.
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

// all returns a snapshot of every stored model.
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

//* Repository

func (r *MemoryRepo[T]) Save(m *T) error {
	if m == nil {
		return fmt.Errorf("you cant insert nil value")
	}

	id, err := uuid.Parse((*m).GetStringID())

	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[id]; ok {
		return fmt.Errorf("data already exists")
	}

	r.data[id] = *m
	r.persist()

	return nil
}

func (r *MemoryRepo[T]) Find() ([]T, error) {
	return r.all(), nil
}

// FindByID returns (nil, nil) when the model doesn't exist.
func (r *MemoryRepo[T]) FindByID(ID uuid.UUID) (*T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	m, ok := r.data[ID]

	if !ok {
		return nil, nil
	}

	return &m, nil
}

func (r *MemoryRepo[T]) FindByField(fld string, val any) (*T, error) {
	mdls := r.all()

	var model *T

	for _, mdl := range mdls {
		fv, err := GetStructField(mdl, fld)

		if err != nil {
			return nil, err
		}

		if !IsSameType(fv, val) {
			return nil, fmt.Errorf("the value of the field %q is %T and you send a %T", fld, fv, val)
		}

		if fv == val {
			model = &mdl
			break
		}
	}

	return model, nil
}

func (r *MemoryRepo[T]) FindWhere(fld, cond string, val any) ([]T, error) {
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
			return nil, fmt.Errorf("invalid condition")
		}

		if statement {
			ms = append(ms, mdl)
		}
	}

	return ms, nil
}

func (r *MemoryRepo[T]) FindOrderBy(field string, ord string) ([]T, error) {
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
		return nil, fmt.Errorf("invalid order method. use 'ASC' or 'DESC'")
	}

	return ps, nil
}

func (r *MemoryRepo[T]) Update(ID uuid.UUID, uf base.UpdateFields) error {
	if uf == nil {
		return fmt.Errorf("you cant insert nil")
	}

	return r.modify(ID, func(m *T) error {
		return UpdateStructFields(m, uf)
	})
}

func (r *MemoryRepo[T]) UpdateField(ID uuid.UUID, fld string, val any) error {
	return r.modify(ID, func(m *T) error {
		return SetStructField(m, fld, val)
	})
}

func (r *MemoryRepo[T]) Remove(ID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.data[ID]; !ok {
		return fmt.Errorf("data doesn't exist")
	}

	delete(r.data, ID)
	r.persist()

	return nil
}

// modify applies fn to a copy of the stored model and saves it back on success.
func (r *MemoryRepo[T]) modify(ID uuid.UUID, fn func(m *T) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	m, ok := r.data[ID]

	if !ok {
		return fmt.Errorf("data not found")
	}

	if err := fn(&m); err != nil {
		return err
	}

	r.data[ID] = m
	r.persist()

	return nil
}
