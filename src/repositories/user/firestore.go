package user

import (
	"cloud.google.com/go/firestore"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils/firebase"
)

//* Implementation

type firestoreUserRepo struct {
	firebase.FirestoreRepo[domain.User]
}

//* Constructor

func NewFirestoreUserRepository(
	client *firestore.Client,
	collName string,
) domain.UserRepository {
	return &firestoreUserRepo{
		firebase.FirestoreRepo[domain.User]{
			Client:    client,
			CollName:  collName,
			ModelName: "user",
		},
	}
}
