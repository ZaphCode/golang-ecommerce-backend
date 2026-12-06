package firebase

import (
	"context"
	"fmt"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/ZaphCode/clean-arch/src/utils"

	"cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//* Firestore generic repo

type FirestoreRepo[T base.Modelable] struct {
	Client    *firestore.Client
	CollName  string
	ModelName string
}

//* Constructor

func NewFirestoreRepo[T base.Modelable](
	client *firestore.Client,
	collName string,
	modelName string,
) *FirestoreRepo[T] {
	return &FirestoreRepo[T]{
		Client:    client,
		CollName:  collName,
		ModelName: modelName,
	}
}

func (r *FirestoreRepo[T]) Save(ctx context.Context, m *T) error {
	if m == nil {
		return fmt.Errorf("cannot accept nil value: %w", domain.ErrInvalidInput)
	}

	docRef := r.Client.Collection(r.CollName).Doc((*m).GetStringID())

	_, err := docRef.Create(ctx, m)

	if err != nil {
		return fmt.Errorf("error creating %s: %w", r.ModelName, mapErr(err))
	}

	return nil
}

func (r *FirestoreRepo[T]) Find(ctx context.Context) ([]T, error) {
	ss, err := r.Client.Collection(r.CollName).Documents(ctx).GetAll()

	if err != nil {
		return nil, fmt.Errorf("error fetching %s: %w", r.CollName, err)
	}

	if len(ss) == 0 {
		return []T{}, nil
	}

	ms := make([]T, len(ss))

	for i, s := range ss {
		var m T

		if err := s.DataTo(&m); err != nil {
			return nil, fmt.Errorf("error parsing a %s: %w", r.ModelName, err)
		}

		ms[i] = m
	}

	return ms, nil
}

// FindByID returns domain.ErrNotFound when the document doesn't exist.
func (r *FirestoreRepo[T]) FindByID(ctx context.Context, ID uuid.UUID) (*T, error) {
	ref := r.Client.Collection(r.CollName).Doc(ID.String())

	s, err := ref.Get(ctx)

	if err != nil {
		return nil, fmt.Errorf("error getting %s %s: %w", r.ModelName, ID, mapErr(err))
	}

	var m T

	if err := s.DataTo(&m); err != nil {
		return nil, fmt.Errorf("snapshot.DataTo(): %s", err.Error())
	}

	return &m, nil
}

// FindByField returns the first document whose field fld equals val,
// or domain.ErrNotFound when there is none.
func (r *FirestoreRepo[T]) FindByField(ctx context.Context, fld string, val interface{}) (*T, error) {
	fv, err := utils.GetStructField(new(T), fld)

	if err != nil {
		return nil, err
	}

	if !utils.IsSameType(fv, val) {
		return nil, fmt.Errorf("invalid type. the %s field only acepts %T values: %w", fld, fv, domain.ErrInvalidInput)
	}

	ss, err := r.Client.
		Collection(r.CollName).
		Where(fld, "==", val).
		Limit(1).
		Documents(ctx).
		GetAll()

	if err != nil {
		return nil, fmt.Errorf("error getting %s documents: %s", r.ModelName, err)
	}

	if len(ss) <= 0 {
		return nil, fmt.Errorf("%s with %s == %v: %w", r.ModelName, fld, val, domain.ErrNotFound)
	}

	var m T

	for _, s := range ss {
		if err := s.DataTo(&m); err != nil {
			return nil, fmt.Errorf("snapshot.DataTo(): %w", err)
		} else {
			break
		}
	}

	return &m, nil
}

func (r *FirestoreRepo[T]) FindWhere(ctx context.Context, fld, cond string, val interface{}) ([]T, error) {
	if _, err := utils.GetStructField(new(T), fld); err != nil {
		return nil, err
	}

	ss, err := r.Client.
		Collection(r.CollName).
		Where(fld, cond, val).
		Documents(ctx).
		GetAll()

	if err != nil {
		return nil, fmt.Errorf("documents.GetAll(): %w", err)
	}

	ms := make([]T, len(ss))

	for i, s := range ss {
		var m T

		if err := s.DataTo(&m); err != nil {
			return nil, fmt.Errorf("snapshot.DataTo(): %w", err)
		}

		ms[i] = m
	}

	return ms, nil
}

func (r *FirestoreRepo[T]) Update(ctx context.Context, ID uuid.UUID, uf base.UpdateFields) error {
	if uf == nil {
		return fmt.Errorf("cannot accept nil value: %w", domain.ErrInvalidInput)
	}

	ref := r.Client.Collection(r.CollName).Doc(ID.String())

	updates := []firestore.Update{
		{Path: "UpdatedAt", Value: time.Now().Unix()},
	}

	for fldName, fldVal := range uf {
		updates = append(updates, firestore.Update{
			Path: fldName, Value: fldVal,
		})
	}

	_, err := ref.Update(ctx, updates)

	if err != nil {
		return fmt.Errorf("error updating %s %s: %w", r.ModelName, ID, mapErr(err))
	}

	return nil
}

func (r *FirestoreRepo[T]) UpdateField(ctx context.Context, ID uuid.UUID, fld string, val any) error {
	fv, err := utils.GetStructField(new(T), fld)

	if err != nil {
		return err
	}

	if !utils.IsSameType(fv, val) {
		return fmt.Errorf("invalid type. the %s field only acepts %T values: %w", fld, fv, domain.ErrInvalidInput)
	}

	ref := r.Client.Collection(r.CollName).Doc(ID.String())

	_, err = ref.Update(ctx, []firestore.Update{
		{Path: fld, Value: val},
		{Path: "UpdatedAt", Value: time.Now().Unix()},
	})

	if err != nil {
		return fmt.Errorf("error updating %s %s: %w", r.ModelName, ID, mapErr(err))
	}

	return nil
}

// Modify reads the document ID, applies fn to it and saves the result in a
// transaction: if another request changes the document in the meantime,
// Firestore retries with the new data, so concurrent calls never overwrite
// each other's changes. fn may run more than once. If it returns an error
// nothing is saved.
func (r *FirestoreRepo[T]) Modify(ctx context.Context, ID uuid.UUID, fn func(m *T) error) error {
	ref := r.Client.Collection(r.CollName).Doc(ID.String())

	err := r.Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		s, err := tx.Get(ref)

		if err != nil {
			return err
		}

		var m T

		if err := s.DataTo(&m); err != nil {
			return fmt.Errorf("snapshot.DataTo(): %w", err)
		}

		if err := fn(&m); err != nil {
			return err
		}

		return tx.Set(ref, m)
	})

	if err != nil {
		return fmt.Errorf("error modifying %s %s: %w", r.ModelName, ID, mapErr(err))
	}

	return nil
}

func (r *FirestoreRepo[T]) Remove(ctx context.Context, ID uuid.UUID) error {
	if _, err := r.FindByID(ctx, ID); err != nil {
		return err
	}

	ref := r.Client.Collection(r.CollName).Doc(ID.String())

	if _, err := ref.Delete(ctx); err != nil {
		return fmt.Errorf("error deleting %s %s: %w", r.ModelName, ID, mapErr(err))
	}

	return nil
}

// mapErr wraps the gRPC errors that have a domain meaning with the domain error.
func mapErr(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return fmt.Errorf("%w: %s", domain.ErrNotFound, err)
	case codes.AlreadyExists:
		return fmt.Errorf("%w: %s", domain.ErrAlreadyExists, err)
	case codes.DeadlineExceeded:
		return fmt.Errorf("%w: %s", domain.ErrTimeout, err)
	default:
		return err
	}
}

func (r *FirestoreRepo[T]) clear() error {
	return DeleteFirestoreCollection(r.Client, r.CollName, 5)
}
