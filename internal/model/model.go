package model

import "time"

type Url struct {
	Id int64 `json:"id"`
	LongUrl string `json:"long_url"`
	Identifier string `json:"identifier"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
