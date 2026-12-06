package core

import (
	"context"
	"fmt"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

type addressService struct {
	addrRepo domain.AddressRepository
	usrRepo  domain.UserRepository
}

func NewAddressService(
	addrRepo domain.AddressRepository,
	usrRepo domain.UserRepository,
) domain.AddressService {
	return &addressService{
		addrRepo: addrRepo,
		usrRepo:  usrRepo,
	}
}

func (s *addressService) Create(ctx context.Context, addr *domain.Address) error {
	ID, err := uuid.NewUUID()

	if err != nil {
		return fmt.Errorf("error generating uuid: %w", err)
	}

	if _, err := s.usrRepo.FindByID(ctx, addr.UserID); err != nil {
		return fmt.Errorf("error getting user: %w", err)
	}

	addr.ID = ID
	addr.CreatedAt = time.Now().Unix()
	addr.UpdatedAt = time.Now().Unix()

	return s.addrRepo.Save(ctx, addr)
}

func (s *addressService) GetAll(ctx context.Context) ([]domain.Address, error) {
	return s.addrRepo.Find(ctx)
}

func (s *addressService) GetByID(ctx context.Context, ID uuid.UUID) (*domain.Address, error) {
	return s.addrRepo.FindByID(ctx, ID)
}

func (s *addressService) Update(ctx context.Context, addrID, usrID uuid.UUID, uf base.UpdateFields) error {
	if err := s.checkOwner(ctx, addrID, usrID); err != nil {
		return err
	}

	delete(uf, "UserID")
	delete(uf, "Model")

	return s.addrRepo.Update(ctx, addrID, uf)
}

func (s *addressService) Delete(ctx context.Context, addrID, usrID uuid.UUID) error {
	if err := s.checkOwner(ctx, addrID, usrID); err != nil {
		return err
	}

	return s.addrRepo.Remove(ctx, addrID)
}

func (s *addressService) GetAllByUserID(ctx context.Context, ID uuid.UUID) ([]domain.Address, error) {
	if _, err := s.usrRepo.FindByID(ctx, ID); err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}

	return s.addrRepo.FindWhere(ctx, "UserID", "==", ID)
}

// checkOwner returns domain.ErrNotFound when the address doesn't exist or
// belongs to another user, so users can't find out other users' address IDs.
func (s *addressService) checkOwner(ctx context.Context, addrID, usrID uuid.UUID) error {
	addr, err := s.addrRepo.FindByID(ctx, addrID)

	if err != nil {
		return err
	}

	if addr.UserID != usrID {
		return fmt.Errorf("address %s: %w", addrID, domain.ErrNotFound)
	}

	return nil
}
