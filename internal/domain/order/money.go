package order

import (
	"fmt"

	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
)

// Money represents a monetary value with currency
// Amounts are stored as integers (cents) to avoid floating-point precision issues
type Money struct {
	AmountCents int64
	Currency    string
}

// NewMoney creates a new Money value object
func NewMoney(amountCents int64, currency string) (Money, error) {
	if amountCents < 0 {
		return Money{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "money amount cannot be negative")
	}
	if len(currency) != 3 {
		return Money{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "currency must be a 3-letter ISO code")
	}
	return Money{AmountCents: amountCents, Currency: currency}, nil
}

// NewMoneyFromFloat creates a Money object from a float64 dollar amount
func NewMoneyFromFloat(amount float64, currency string) (Money, error) {
	return NewMoney(int64(amount*100), currency)
}

// Add adds two Money values (must have the same currency)
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, pkgerrors.New(pkgerrors.ErrInvalidInput,
			fmt.Sprintf("cannot add different currencies: %s and %s", m.Currency, other.Currency))
	}
	return Money{AmountCents: m.AmountCents + other.AmountCents, Currency: m.Currency}, nil
}

// ToFloat converts the money amount to a float64 dollar value
func (m Money) ToFloat() float64 {
	return float64(m.AmountCents) / 100.0
}

// String returns a human-readable string representation
func (m Money) String() string {
	return fmt.Sprintf("%s %.2f", m.Currency, m.ToFloat())
}

// IsZero checks if the money value is zero
func (m Money) IsZero() bool {
	return m.AmountCents == 0
}
