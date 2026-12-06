package core

import (
	"context"
	"fmt"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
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
		return fmt.Errorf("error generating uuid: %s", err)
	}

	usr, err := s.usrRepo.FindByID(ctx, addr.UserID)

	if err != nil || usr == nil {
		return fmt.Errorf("error getting user. %s", err)
	}

	addr.ID = ID
	addr.CreatedAt = time.Now().Unix()
	addr.UpdatedAt = time.Now().Unix()

	s.addrRepo.Save(ctx, addr)

	return nil
}

func (s *addressService) GetAll(ctx context.Context) ([]domain.Address, error) {
	return s.addrRepo.Find(ctx)
}

func (s *addressService) GetByID(ctx context.Context, ID uuid.UUID) (*domain.Address, error) {
	return s.addrRepo.FindByID(ctx, ID)
}

func (s *addressService) Update(ctx context.Context, addrID, usrID uuid.UUID, uf base.UpdateFields) error {
	if !s.CanMutate(ctx, addrID, usrID) {
		return fmt.Errorf("cannot update that address")
	}

	delete(uf, "UserID")
	delete(uf, "Model")

	return s.addrRepo.Update(ctx, addrID, uf)
}

func (s *addressService) Delete(ctx context.Context, addrID, usrID uuid.UUID) error {
	if !s.CanMutate(ctx, addrID, usrID) {
		return fmt.Errorf("cannot delete that address")
	}
	return s.addrRepo.Remove(ctx, addrID)
}

func (s *addressService) GetAllByUserID(ctx context.Context, ID uuid.UUID) ([]domain.Address, error) {
	usr, err := s.usrRepo.FindByID(ctx, ID)

	if err != nil || usr == nil {
		return nil, fmt.Errorf("error getting user")
	}

	return s.addrRepo.FindWhere(ctx, "UserID", "==", ID)
}

func (s *addressService) CanMutate(ctx context.Context, addrID, usrID uuid.UUID) bool {
	addr, err := s.addrRepo.FindByID(ctx, addrID)

	if err != nil || addr == nil {
		return false
	}

	return addr.UserID == usrID
}
