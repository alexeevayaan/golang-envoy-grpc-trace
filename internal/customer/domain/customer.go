package domain

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

//id UUID PRIMARY KEY,
//idn TEXT UNIQUE NOT NULL,    -- ИИН/БИН, 12 цифр
//created_at TIMESTAMP NOT NULL DEFAULT now()

type Customer struct {
	ID        uuid.UUID `json:"id"`
	IDN       string    `json:"idn" validate:"required,len=12"`
	CreatedAt time.Time `json:"created_at"`
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func NewCustomer(idn string) (Customer, error) {
	c := Customer{
		ID:  uuid.New(),
		IDN: idn,
	}

	if err := validate.Struct(c); err != nil {
		return Customer{}, fmt.Errorf("p.Validate: %w", err)
	}

	return c, nil
}

func (c Customer) Validate() error {
	err := validate.Struct(c)
	if err != nil {
		return fmt.Errorf("validate.Struct: %w", err)
	}

	return nil
}
