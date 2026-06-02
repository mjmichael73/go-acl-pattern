package order

import (
	"fmt"

	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
)

// Address represents a shipping or billing address
type Address struct {
	Line1       string
	Line2       string
	City        string
	State       string
	PostalCode  string
	CountryCode string
}

// NewAddress creates a validated Address value object
func NewAddress(line1, line2, city, state, postalCode, countryCode string) (Address, error) {
	if line1 == "" {
		return Address{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "address line 1 is required")
	}
	if city == "" {
		return Address{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "city is required")
	}
	if postalCode == "" {
		return Address{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "postal code is required")
	}
	if len(countryCode) != 2 {
		return Address{}, pkgerrors.New(pkgerrors.ErrInvalidInput, "country code must be a 2-letter ISO code")
	}

	return Address{
		Line1:       line1,
		Line2:       line2,
		City:        city,
		State:       state,
		PostalCode:  postalCode,
		CountryCode: countryCode,
	}, nil
}

// IsInternational returns true if the address is outside the US
func (a Address) IsInternational() bool {
	return a.CountryCode != "US"
}

// String returns a formatted address string
func (a Address) String() string {
	addr := a.Line1
	if a.Line2 != "" {
		addr += "\n" + a.Line2
	}
	addr += fmt.Sprintf("\n%s, %s %s", a.City, a.State, a.PostalCode)
	addr += "\n" + a.CountryCode
	return addr
}
