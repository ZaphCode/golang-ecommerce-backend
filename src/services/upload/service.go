package upload

import (
	"context"
	"mime/multipart"
)

//* Service

type UploadService interface {
	Upload(ctx context.Context, file multipart.File) (string, error)
}
