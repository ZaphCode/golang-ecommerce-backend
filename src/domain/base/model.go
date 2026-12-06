package base

import "github.com/google/uuid"

// Modelable is the constraint satisfied by every model that embeds Model.
type Modelable interface {
	GetStringID() string
	GetCreatedDate() int64
}

// Model holds the fields shared by every domain model. Embed it.
type Model struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt int64     `json:"created_at"`
	UpdatedAt int64     `json:"updated_at"`
}

func (m Model) GetStringID() string {
	return m.ID.String()
}

func (m Model) GetCreatedDate() int64 {
	return m.CreatedAt
}

// UpdateFields is a partial update: field name -> new value.
type UpdateFields map[string]any
