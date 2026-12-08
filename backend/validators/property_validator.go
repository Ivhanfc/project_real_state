package validators

import (
	"errors"
	"math"
	"net/url"
	"strings"
	"unicode/utf8"

	models "project_real_state/models/property"
)

// ValidateProperty checks all property fields and type-specific details
// before inserting or updating a record in the database.
func ValidateProperty(p models.Property) error {
	nameLen := utf8.RuneCountInString(strings.TrimSpace(p.Name))
	if nameLen < 4 || nameLen > 120 {
		return errors.New("el título debe tener entre 4 y 120 caracteres")
	}

	addressLen := utf8.RuneCountInString(strings.TrimSpace(p.Address))
	if addressLen < 5 || addressLen > 180 {
		return errors.New("la dirección debe tener entre 5 y 180 caracteres")
	}

	zoneLen := utf8.RuneCountInString(strings.TrimSpace(p.Zone))
	if zoneLen < 2 || zoneLen > 80 {
		return errors.New("la zona debe tener entre 2 y 80 caracteres")
	}

	descLen := utf8.RuneCountInString(strings.TrimSpace(p.Description))
	if descLen < 10 || descLen > 2000 {
		return errors.New("la descripción debe tener entre 10 y 2000 caracteres")
	}

	// Price is stored in cents; allow values between $0.01 and $100,000,000.00.
	if p.PriceCents <= 0 || p.PriceCents > 10_000_000_000 {
		return errors.New("el precio debe ser mayor a 0 y dentro del límite permitido")
	}

	if math.IsNaN(p.SizeM2) || math.IsInf(p.SizeM2, 0) || p.SizeM2 <= 0 || p.SizeM2 > 1_000_000 {
		return errors.New("el área en m² debe ser un número mayor a 0")
	}

	if len(p.PropertyImages) == 0 {
		return errors.New("se requiere al menos una imagen de portada")
	}

	for _, img := range p.PropertyImages {
		if !isValidHTTPURL(img.Url) {
			return errors.New("la URL de la imagen debe ser un enlace http:// o https:// válido")
		}
	}

	// Validate technical fields based on the selected property type.
	switch p.PropertyType {
	case "house":
		if p.Bedrooms < 1 || p.Bedrooms > 50 {
			return errors.New("las habitaciones deben estar entre 1 y 50")
		}
		if p.Bathrooms < 1 || p.Bathrooms > 50 {
			return errors.New("los baños deben estar entre 1 y 50")
		}
		if p.Levels < 1 || p.Levels > 20 {
			return errors.New("los niveles deben estar entre 1 y 20")
		}
	case "apartment":
		if p.Floor < 1 || p.Floor > 200 {
			return errors.New("el piso debe estar entre 1 y 200")
		}
		if p.Rooms < 1 || p.Rooms > 50 {
			return errors.New("los ambientes deben estar entre 1 y 50")
		}
	case "land":
		if p.QuantityOfParcels < 1 || p.QuantityOfParcels > 1000 {
			return errors.New("la cantidad de parcelas debe estar entre 1 y 1000")
		}
	default:
		return errors.New("el tipo de inmueble debe ser house, apartment o land")
	}

	return nil
}

// isValidHTTPURL verifies that the given string is a valid http or https URL with a host.
func isValidHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
