package settings

import (
	"github.com/tupi-fintech/yby-go-pkg/crud"
)

type Parameter struct {
	crud.BaseModel
	ParameterData
}

type ParameterData struct {
	Key         string `json:"key" validate:"required" example:"enabled" gorm:"type:varchar(100);unique;not null"`
	Value       string `json:"value" validate:"required" example:"true" gorm:"not null"`
	Description string `json:"description" example:"Enable or disable the feature" gorm:"type:varchar(255)"`
}

func (p *ParameterData) ToModel() *Parameter {
	return &Parameter{
		ParameterData: *p,
	}
}
