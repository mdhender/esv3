package models

import (
	"time"

	"go.laravel.com/model"
)

type NationAssetTemplate struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Payload     string    `json:"payload"`
	UploadedBy  *int64    `json:"uploaded_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Uploader *User `json:"uploader,omitzero" model:"belongs_to,foreign_key=uploaded_by"`
}
