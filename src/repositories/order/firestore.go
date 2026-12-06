package order

import (
	"cloud.google.com/go/firestore"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils/firebase"
)

//* Implementation

type firestoreOrderRepo struct {
	firebase.FirestoreRepo[domain.Order]
}

//* Constructor

func NewFirestoreOrderRepository(
	client *firestore.Client,
	collName string,
) domain.OrderRepository {
	return &firestoreOrderRepo{
		firebase.FirestoreRepo[domain.Order]{
			Client:    client,
			CollName:  collName,
			ModelName: "order",
		},
	}
}
