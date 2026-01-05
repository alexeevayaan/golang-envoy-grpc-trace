package dto

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

type CreateOutput struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	CustomerId string `json:"customer_id"`
}

type CreateInput struct {
	Route    string `validate:"required"`
	Price    int    `validate:"required,numeric"`
	Customer struct {
		IDN string `validate:"required,len=12"`
	}
}

func (input CreateInput) Validate() error {
	err := validate.Struct(input)
	if err != nil {
		return fmt.Errorf("validate.Struct: %w", err)
	}

	return nil
}
