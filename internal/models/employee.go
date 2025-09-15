package models

type Employee struct {
	Id       string  `json:"id" gorm:"primaryKey"`
	Name     string  `json:"name"`
	Language string  `json:"language"`
	Bio      string  `json:"bio"`
	Version  float64 `json:"version"`
}
