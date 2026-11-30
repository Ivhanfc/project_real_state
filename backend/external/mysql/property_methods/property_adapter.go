package propertymethods

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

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
