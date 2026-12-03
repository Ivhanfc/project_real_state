package propertymethods

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	models "project_real_state/models/property"
	"project_real_state/repository"
)

var _ repository.PropertyRepository = (*PropertyAdapter)(nil)

// PropertyAdapter implements PropertyRepository using a MariaDB/MySQL database.
type PropertyAdapter struct {
	database *sql.DB
}

// NewPropertyAdapter creates a new SQL-backed repository adapter.
func NewPropertyAdapter(db *sql.DB) *PropertyAdapter {
	return &PropertyAdapter{database: db}
}

// marshalImages serializes property images into a JSON string for SQL storage.
func marshalImages(images []models.PropertyImage) (string, error) {
	if len(images) == 0 {
		return "[]", nil
	}
	raw, err := json.Marshal(images)
	if err != nil {
		return "", fmt.Errorf("error marshaling property images: %w", err)
	}
	return string(raw), nil
}

// unmarshalImages parses the JSON string stored in images_json back into a slice.
func unmarshalImages(raw sql.NullString) []models.PropertyImage {
	if !raw.Valid || raw.String == "" {
		return []models.PropertyImage{}
	}
	var images []models.PropertyImage
	if err := json.Unmarshal([]byte(raw.String), &images); err != nil {
		return []models.PropertyImage{}
	}
	return images
}

// Add inserts a new property record into MariaDB and returns its generated ID.
func (p *PropertyAdapter) Add(ctx context.Context, prop models.Property) (uint, error) {
	imagesJSON, err := marshalImages(prop.PropertyImages)
	if err != nil {
		return 0, err
	}

	propertyType := prop.PropertyType
	if propertyType == "" {
		propertyType = "house"
	}
	currency := prop.Currency
	if currency == "" {
		currency = "USD"
	}

	query := `
		INSERT INTO properties (
			name, description, price_cents, address, agent_id,
			zone, currency, is_available, size_m2, property_type,
			levels, bedrooms, bathrooms, floor, rooms, quantity_of_parcels, images_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := p.database.ExecContext(
		ctx,
		query,
		prop.Name,
		prop.Description,
		prop.PriceCents,
		prop.Address,
		prop.AgentID,
		prop.Zone,
		currency,
		prop.IsAvailable,
		prop.SizeM2,
		propertyType,
		prop.Levels,
		prop.Bedrooms,
		prop.Bathrooms,
		prop.Floor,
		prop.Rooms,
		prop.QuantityOfParcels,
		imagesJSON,
	)
	if err != nil {
		return 0, fmt.Errorf("error inserting property: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// GetByID retrieves a single property by its primary key.
func (p *PropertyAdapter) GetByID(ctx context.Context, id uint) (*models.Property, error) {
	query := `
		SELECT
			id, name, COALESCE(description, ''), price_cents, address, agent_id,
			COALESCE(zone, ''), COALESCE(currency, 'USD'), is_available, size_m2,
			COALESCE(property_type, 'house'), levels, bedrooms, bathrooms,
			floor, rooms, quantity_of_parcels, images_json
		FROM properties
		WHERE id = ?
	`

	var prop models.Property
	var imagesRaw sql.NullString
	err := p.database.QueryRowContext(ctx, query, id).Scan(
		&prop.ID,
		&prop.Name,
		&prop.Description,
		&prop.PriceCents,
		&prop.Address,
		&prop.AgentID,
		&prop.Zone,
		&prop.Currency,
		&prop.IsAvailable,
		&prop.SizeM2,
		&prop.PropertyType,
		&prop.Levels,
		&prop.Bedrooms,
		&prop.Bathrooms,
		&prop.Floor,
		&prop.Rooms,
		&prop.QuantityOfParcels,
		&imagesRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error querying property: %w", err)
	}

	prop.PropertyImages = unmarshalImages(imagesRaw)
	return &prop, nil
}

// GetAll fetches every property ordered from newest to oldest.
func (p *PropertyAdapter) GetAll(ctx context.Context) ([]models.Property, error) {
	query := `
		SELECT
			id, name, COALESCE(description, ''), price_cents, address, agent_id,
			COALESCE(zone, ''), COALESCE(currency, 'USD'), is_available, size_m2,
			COALESCE(property_type, 'house'), levels, bedrooms, bathrooms,
			floor, rooms, quantity_of_parcels, images_json
		FROM properties
		ORDER BY id DESC
	`
	rows, err := p.database.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	properties := make([]models.Property, 0)
	for rows.Next() {
		var prop models.Property
		var imagesRaw sql.NullString
		if err := rows.Scan(
			&prop.ID,
			&prop.Name,
			&prop.Description,
			&prop.PriceCents,
			&prop.Address,
			&prop.AgentID,
			&prop.Zone,
			&prop.Currency,
			&prop.IsAvailable,
			&prop.SizeM2,
			&prop.PropertyType,
			&prop.Levels,
			&prop.Bedrooms,
			&prop.Bathrooms,
			&prop.Floor,
			&prop.Rooms,
			&prop.QuantityOfParcels,
			&imagesRaw,
		); err != nil {
			return nil, err
		}
		prop.PropertyImages = unmarshalImages(imagesRaw)
		properties = append(properties, prop)
	}
	return properties, rows.Err()
}

func pickCoverImage(images []models.PropertyImage) []models.PropertyImage {
	if len(images) == 0 {
		return []models.PropertyImage{}
	}
	for _, img := range images {
		if img.IsCover {
			return []models.PropertyImage{img}
		}
	}
	return []models.PropertyImage{images[0]}
}


func (p *PropertyAdapter) ListPaginated(ctx context.Context, filter models.PropertyListFilter) (models.PaginatedProperties, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 12
	}
	if limit > 50 {
		limit = 50
	}
	offset := (page - 1) * limit

	conditions := make([]string, 0)
	args := make([]any, 0)

	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + q + "%" // Wrap search term with wildcards for SQL LIKE
		conditions = append(conditions, "(name LIKE ? OR address LIKE ? OR zone LIKE ?)")
		args = append(args, like, like, like)
	}

	if z := strings.TrimSpace(filter.Zone); z != "" && !strings.EqualFold(z, "all") {
		conditions = append(conditions, "LOWER(zone) = LOWER(?)")
		args = append(args, z)
	}

	if pt := strings.TrimSpace(filter.PropertyType); pt != "" && !strings.EqualFold(pt, "all") {
		conditions = append(conditions, "property_type = ?")
		args = append(args, pt)
	}

	if filter.MaxPriceCents > 0 {
		conditions = append(conditions, "price_cents <= ?")
		args = append(args, filter.MaxPriceCents)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM properties" + whereClause
	if err := p.database.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return models.PaginatedProperties{}, fmt.Errorf("error counting properties: %w", err)
	}

	query := `
		SELECT
			id, name, price_cents, address, agent_id,
			COALESCE(zone, ''), COALESCE(currency, 'USD'), is_available, size_m2,
			COALESCE(property_type, 'house'), levels, bedrooms, bathrooms,
			floor, rooms, quantity_of_parcels, images_json
		FROM properties` + whereClause + `
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := p.database.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return models.PaginatedProperties{}, err
	}
	defer rows.Close()

	items := make([]models.Property, 0, limit)
	for rows.Next() {
		var prop models.Property
		var imagesRaw sql.NullString
		if err := rows.Scan(
			&prop.ID,
			&prop.Name,
			&prop.PriceCents,
			&prop.Address,
			&prop.AgentID,
			&prop.Zone,
			&prop.Currency,
			&prop.IsAvailable,
			&prop.SizeM2,
			&prop.PropertyType,
			&prop.Levels,
			&prop.Bedrooms,
			&prop.Bathrooms,
			&prop.Floor,
			&prop.Rooms,
			&prop.QuantityOfParcels,
			&imagesRaw,
		); err != nil {
			return models.PaginatedProperties{}, err
		}
		prop.PropertyImages = pickCoverImage(unmarshalImages(imagesRaw))
		items = append(items, prop)
	}
	if err := rows.Err(); err != nil {
		return models.PaginatedProperties{}, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	return models.PaginatedProperties{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (p *PropertyAdapter) GetZones(ctx context.Context) ([]string, error) {
	rows, err := p.database.QueryContext(ctx, "SELECT DISTINCT zone FROM properties WHERE zone <> '' ORDER BY zone ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	zones := make([]string, 0)
	for rows.Next() {
		var z string
		if err := rows.Scan(&z); err != nil {
			return nil, err
		}
		zones = append(zones, z)
	}
	return zones, rows.Err()
}


// Update modifies all editable fields of an existing property record.
func (p *PropertyAdapter) Update(ctx context.Context, prop models.Property) error {
	imagesJSON, err := marshalImages(prop.PropertyImages)
	if err != nil {
		return err
	}

	propertyType := prop.PropertyType
	if propertyType == "" {
		propertyType = "house"
	}
	currency := prop.Currency
	if currency == "" {
		currency = "USD"
	}

	query := `
		UPDATE properties
		SET
			name = ?, description = ?, price_cents = ?, address = ?,
			zone = ?, currency = ?, is_available = ?, size_m2 = ?,
			property_type = ?, levels = ?, bedrooms = ?, bathrooms = ?,
			floor = ?, rooms = ?, quantity_of_parcels = ?, images_json = ?
		WHERE id = ?
	`
	res, err := p.database.ExecContext(
		ctx,
		query,
		prop.Name,
		prop.Description,
		prop.PriceCents,
		prop.Address,
		prop.Zone,
		currency,
		prop.IsAvailable,
		prop.SizeM2,
		propertyType,
		prop.Levels,
		prop.Bedrooms,
		prop.Bathrooms,
		prop.Floor,
		prop.Rooms,
		prop.QuantityOfParcels,
		imagesJSON,
		prop.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("no property found with id %d", prop.ID)
	}
	return nil
}

// Delete removes a property record by its ID.
func (p *PropertyAdapter) Delete(ctx context.Context, id uint) error {
	query := `DELETE FROM properties WHERE id = ?`
	res, err := p.database.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting property: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("no property found with id %d", id)
	}
	return nil
}
