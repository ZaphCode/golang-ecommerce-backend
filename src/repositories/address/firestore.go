package address

import (
	"cloud.google.com/go/firestore"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils/firebase"
)

//* Implementation

type firestoreAddressRepo struct {
	firebase.FirestoreRepo[domain.Address]
}

//* Constructor

func NewFirestoreAddressRepository(
	client *firestore.Client,
	collName string,
) domain.AddressRepository {
	return &firestoreAddressRepo{
		firebase.FirestoreRepo[domain.Address]{
			Client:    client,
			CollName:  collName,
			ModelName: "address",
		},
	}
}
