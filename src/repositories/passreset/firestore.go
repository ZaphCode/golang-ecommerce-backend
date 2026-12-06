package passreset

import (
	"context"

	"cloud.google.com/go/firestore"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils/firebase"
	"github.com/google/uuid"
)

//* Implementation

// Expired documents are deleted by a Firestore TTL policy on the ExpiresAt
// field (configure it once in the console or with gcloud). The service also
// checks ExpiresAt, because TTL deletion can take up to a day.
type firestorePasswordResetRepo struct {
	firebase.FirestoreRepo[domain.PasswordReset]
}

//* Constructor

func NewFirestorePasswordResetRepository(
	client *firestore.Client,
	collName string,
) domain.PasswordResetRepository {
	return &firestorePasswordResetRepo{
		firebase.FirestoreRepo[domain.PasswordReset]{
			Client:    client,
			CollName:  collName,
			ModelName: "password reset",
		},
	}
}

//* Methods

func (r *firestorePasswordResetRepo) IncrementAttempts(ctx context.Context, ID uuid.UUID) (int, error) {
	var attempts int

	err := r.Modify(ctx, ID, func(m *domain.PasswordReset) error {
		m.Attempts++
		attempts = m.Attempts
		return nil
	})

	return attempts, err
}
