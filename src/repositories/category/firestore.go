package category

import (
	"cloud.google.com/go/firestore"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils/firebase"
)

//* Implementation

type firestoreCategoryRepo struct {
	firebase.FirestoreRepo[domain.Category]
}

//* Constructor

func NewFirestoreCategoryRepository(
	client *firestore.Client,
	collName string,
) domain.CategoryRepository {
	return &firestoreCategoryRepo{
		firebase.FirestoreRepo[domain.Category]{
			Client:    client,
			CollName:  collName,
			ModelName: "category",
		},
	}
}
