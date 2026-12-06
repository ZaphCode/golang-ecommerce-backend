package payment

import (
	"context"
	"testing"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/utils"

	//"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/suite"
)

type StripeServiceSuite struct {
	suite.Suite
	service PaymentService
}

//* Main

func TestStripeServiceSuite(t *testing.T) {
	suite.Run(t, new(StripeServiceSuite))
}

//* ------- Life Cycle ------------------

func (s *StripeServiceSuite) SetupSuite() {
	s.T().Log("----------- Init setup! -----------")

	config.MustLoadConfig("./../../../config")
	cfg := config.Get()

	userRepo := user.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1)
	s.service = NewStripePaymentService(cfg.Stripe.SecretKey, userRepo)

	utils.PrintBlueTesting(s.T(), "Init")
}

func (s *StripeServiceSuite) TearDownSuite() {
	utils.PrettyPrintTesting(s.T(), "Bye")
}

//* Tests

func (s *StripeServiceSuite) TestCreateAndDeleteCustomerID() {
	cusID, err := s.service.GetOrCreateCustomerID(context.Background(), utils.UserAdmin.ID)

	s.NoError(err, "should not be error")

	s.T().Logf("\n\n Customer ID: %s\n\n", cusID)

	err = s.service.DeleteCustomer(context.Background(), cusID)

	s.NoError(err, "should not be error")
}

func (s *StripeServiceSuite) TestAttachAndDetachCard() {
	pm := utils.NewTestPaymentMethod(s.T(), utils.StripeTokenVisa)

	err := s.service.AttachCardToCustomer(context.Background(),
		pm,
		utils.UserExp1.CustomerID,
	)

	s.NoError(err, "should not be error")

	err = s.service.DetachCardFromCustomer(context.Background(), pm, utils.UserExp1.CustomerID)

	s.Require().NoError(err, "should not be error")
}

func (s *StripeServiceSuite) TestGetCards() {
	cards, err := s.service.GetCustomerCards(context.Background(), "cus_NokAmwAreSjg1Y")

	s.NoError(err, "should not be error")

	utils.PrettyPrintTesting(s.T(), cards)
}

func (s *StripeServiceSuite) TestMakePayment() {
	pm := utils.NewTestPaymentMethod(s.T(), utils.StripeTokenVisa)
	savedPM := utils.NewSavedTestPaymentMethod(s.T(), utils.StripeTokenVisa, utils.UserExp1.CustomerID)

	testCases := []struct {
		desc    string
		wantErr bool
		cusID   string
		pmID    string
	}{
		{
			desc:    "invalid payment method",
			cusID:   utils.UserExp1.CustomerID,
			wantErr: true,
			pmID:    "asd",
		},
		{
			desc:    "invalid customer id",
			cusID:   "asd",
			wantErr: true,
			pmID:    pm,
		},
		{
			desc:    "customer using card attached to other customer",
			cusID:   "cus_NomqrSHuyzac8E",
			wantErr: true,
			pmID:    savedPM,
		},
		{
			desc:    "proper work with new card",
			cusID:   utils.UserExp1.CustomerID,
			wantErr: false,
			pmID:    pm,
		},
		{
			desc:    "proper work with attached card",
			cusID:   utils.UserExp1.CustomerID,
			wantErr: false,
			pmID:    savedPM,
		},
	}
	for i, tC := range testCases {
		s.Run(tC.desc, func() {
			err := s.service.MakePayment(context.Background(), tC.cusID, tC.pmID, 4599+int64(i+1*10))

			s.Equal((err != nil), tC.wantErr, "expect err fail: %v", err)

			utils.PrintBlueTesting(s.T(), err)
		})
	}
}

func (s *StripeServiceSuite) TestDetachCard() {
	err := s.service.DetachCardFromCustomer(context.Background(),
		"pm_1NKPiEG8UXDxPRbaEDuh6BrU",
		utils.UserExp1.CustomerID,
	)

	s.Require().Error(err, "should be error because not exists")
}
