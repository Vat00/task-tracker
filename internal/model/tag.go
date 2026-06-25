package model

import "github.com/jackc/pgx/v5/pgtype"

type Tag struct {
	ID     pgtype.UUID `json:"id" db:"id"`
	Name   string      `json:"name" db:"name"`
	System bool        `json:"system" db:"system"`
}
