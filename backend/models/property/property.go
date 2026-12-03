package models


type PropertyListFilter struct {
	Page int
	Limit int
	Search string
	Zone string
	PropertyType string
	MaxPriceCents int64
}

type PaginatedProperties struct {
	Items []Property `json:"items"`
	Total int 	  `json:"total"`
	Page  int 	  `json:"page"`
	Limit int 	  `json:"limit"`
	TotalPages int 	  `json:"total_pages"` 
}

// Property represents the core domain model for a real estate listing.
type Property struct {
	ID                uint            `json:"id"`
	AgentID           uint            `json:"agent_id"`
	Name              string          `json:"name"`
	Description       string          `json:"description"`
	PropertyImages    []PropertyImage `json:"property_images"`
	Address           string          `json:"address"`
	Zone              string          `json:"zone"`
	PriceCents        int64           `json:"price_cents"`
	Currency          string          `json:"currency"`
	IsAvailable       bool            `json:"is_available"`
	SizeM2            float64         `json:"size_m2"`
	PropertyType      string          `json:"property_type"`
	Levels            int32           `json:"levels,omitempty"`
	Bedrooms          int32           `json:"bedrooms,omitempty"`
	Bathrooms         int32           `json:"bathrooms,omitempty"`
	Floor             int32           `json:"floor,omitempty"`
	Rooms             int32           `json:"rooms,omitempty"`
	QuantityOfParcels int32           `json:"quantity_of_parcels,omitempty"`
}

type House struct {
	Property
	PropertyID uint `json:"property_id"`
	Levels     int  `json:"levels"`
	Bedrooms   int  `json:"bedrooms"`
	Bathrooms  int  `json:"bathrooms"`
}

type Apartment struct {
	Property
	PropertyID uint `json:"property_id"`
	Floor      int  `json:"floor"`
	Rooms      int  `json:"rooms"`
}

type LandForSale struct {
	Property
	PropertyID        uint `json:"property_id"`
	QuantityOfParcels int  `json:"quantity_of_parcels"`
}

// PropertyImage stores metadata for an image attached to a property.
type PropertyImage struct {
	ImageID      string `json:"image_id"`
	PropertyID   uint   `json:"property_id"`
	Url          string `json:"url"`
	IsCover      bool   `json:"is_cover"`
	DisplayOrder int    `json:"display_order"`
}

