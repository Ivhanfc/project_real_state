package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectionDB(ctx context.Context) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DB_USER")
	cfg.Passwd = os.Getenv("DB_PASSWORD")
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = "realstate"
	cfg.ParseTime = true

	var err error
	DB, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatalf("Error in create connection with mysql: %v \n", err)
	}

	if err := DB.PingContext(ctx); err != nil {
		log.Fatalf("Error pinging db :%v \n", err)
	}
	fmt.Println("Database connection succesful!!")
	return DB, nil
}

// EnsureSchema creates the users, agents, properties, contact_requests, and leads tables
// if they do not exist and safely migrates existing local tables without inserting demo accounts.
func EnsureSchema(ctx context.Context, db *sql.DB) error {
	createUsersQuery := `
	CREATE TABLE IF NOT EXISTS users (
		user_id INT AUTO_INCREMENT PRIMARY KEY,
		hashed_password VARCHAR(255) NOT NULL,
		first_name VARCHAR(100) NOT NULL,
		last_name VARCHAR(100) NOT NULL,
		phone VARCHAR(30) NOT NULL DEFAULT '',
		email VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		is_active BOOLEAN NOT NULL DEFAULT TRUE
	)`
	if _, err := db.ExecContext(ctx, createUsersQuery); err != nil {
		return fmt.Errorf("failed creating users table: %w", err)
	}

	createAgentsQuery := `
	CREATE TABLE IF NOT EXISTS agents (
		user_id INT PRIMARY KEY,
		license_number VARCHAR(100) NOT NULL UNIQUE,
		type VARCHAR(64) NOT NULL DEFAULT 'independent',
		CONSTRAINT fk_agents_user
			FOREIGN KEY (user_id) REFERENCES users(user_id)
			ON DELETE CASCADE
			ON UPDATE CASCADE
	)`
	if _, err := db.ExecContext(ctx, createAgentsQuery); err != nil {
		return fmt.Errorf("failed creating agents table: %w", err)
	}

	createPropertiesQuery := `
	CREATE TABLE IF NOT EXISTS properties (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price_cents BIGINT NOT NULL,
		address VARCHAR(255) NOT NULL,
		agent_id INT NOT NULL,
		zone VARCHAR(120) NOT NULL DEFAULT '',
		currency VARCHAR(16) NOT NULL DEFAULT 'USD',
		is_available BOOLEAN NOT NULL DEFAULT TRUE,
		size_m2 DOUBLE NOT NULL DEFAULT 0,
		property_type VARCHAR(32) NOT NULL DEFAULT 'house',
		levels INT NOT NULL DEFAULT 0,
		bedrooms INT NOT NULL DEFAULT 0,
		bathrooms INT NOT NULL DEFAULT 0,
		floor INT NOT NULL DEFAULT 0,
		rooms INT NOT NULL DEFAULT 0,
		quantity_of_parcels INT NOT NULL DEFAULT 0,
		images_json LONGTEXT,
		CONSTRAINT fk_properties_agent
			FOREIGN KEY (agent_id) REFERENCES agents(user_id)
			ON DELETE RESTRICT
			ON UPDATE CASCADE
	)`
	if _, err := db.ExecContext(ctx, createPropertiesQuery); err != nil {
		return fmt.Errorf("failed creating properties table: %w", err)
	}

	// Ensure newly added columns exist on databases initialized with the minimal schema.
	alterStatements := []string{
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS zone VARCHAR(120) NOT NULL DEFAULT ''`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS currency VARCHAR(16) NOT NULL DEFAULT 'USD'`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS is_available BOOLEAN NOT NULL DEFAULT TRUE`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS size_m2 DOUBLE NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS property_type VARCHAR(32) NOT NULL DEFAULT 'house'`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS levels INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS bedrooms INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS bathrooms INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS floor INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS rooms INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS quantity_of_parcels INT NOT NULL DEFAULT 0`,
		`ALTER TABLE properties ADD COLUMN IF NOT EXISTS images_json LONGTEXT`,
		`CREATE INDEX IF NOT EXISTS idx_properties_type_zone_price ON properties (property_type, zone, price_cents)`,
		`CREATE INDEX IF NOT EXISTS idx_properties_zone ON properties (zone)`,
	}

	for _, stmt := range alterStatements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("failed migrating properties schema: %w", err)
		}
	}

	createContactRequestsQuery := `
	CREATE TABLE IF NOT EXISTS contact_requests (
		id INT AUTO_INCREMENT PRIMARY KEY,
		property_id INT NOT NULL,
		user_id INT NOT NULL,
		agent_id INT NOT NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT fk_contact_property
			FOREIGN KEY (property_id) REFERENCES properties(id)
			ON DELETE CASCADE,
		CONSTRAINT fk_contact_user
			FOREIGN KEY (user_id) REFERENCES users(user_id)
			ON DELETE CASCADE,
		CONSTRAINT fk_contact_agent
			FOREIGN KEY (agent_id) REFERENCES agents(user_id)
			ON DELETE CASCADE
	)`
	if _, err := db.ExecContext(ctx, createContactRequestsQuery); err != nil {
		return fmt.Errorf("failed creating contact_requests table: %w", err)
	}

	// Leads table tracks user interest levels per property (views/clicks + contact requests)
	// storing user_id, source_lead (requesting user's details/origin), and computed interest_level.
	createLeadsQuery := `
	CREATE TABLE IF NOT EXISTS leads (
		lead_id INT AUTO_INCREMENT PRIMARY KEY,
		user_id INT NOT NULL,
		property_id INT NOT NULL,
		agent_id INT NOT NULL,
		source_lead VARCHAR(255) NOT NULL,
		views_count INT NOT NULL DEFAULT 0,
		contact_count INT NOT NULL DEFAULT 0,
		interest_level FLOAT NOT NULL DEFAULT 0,
		last_message TEXT,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_leads_user_property (user_id, property_id),
		CONSTRAINT fk_leads_user
			FOREIGN KEY (user_id) REFERENCES users(user_id)
			ON DELETE CASCADE,
		CONSTRAINT fk_leads_property
			FOREIGN KEY (property_id) REFERENCES properties(id)
			ON DELETE CASCADE,
		CONSTRAINT fk_leads_agent
			FOREIGN KEY (agent_id) REFERENCES agents(user_id)
			ON DELETE CASCADE
	)`
	if _, err := db.ExecContext(ctx, createLeadsQuery); err != nil {
		return fmt.Errorf("failed creating leads table: %w", err)
	}

	// Attach foreign key on existing properties tables once all rows belong to real agents.
	if err := ensurePropertiesAgentForeignKey(ctx, db); err != nil {
		log.Printf("warning: skipped adding fk_properties_agent on existing properties table: %v", err)
	}

	return nil
}

func ensurePropertiesAgentForeignKey(ctx context.Context, db *sql.DB) error {
	var fkCount int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.TABLE_CONSTRAINTS
		WHERE CONSTRAINT_SCHEMA = DATABASE()
		  AND TABLE_NAME = 'properties'
		  AND CONSTRAINT_NAME = 'fk_properties_agent'
	`).Scan(&fkCount)
	if err != nil || fkCount > 0 {
		return err
	}

	var orphanCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM properties p
		LEFT JOIN agents a ON a.user_id = p.agent_id
		WHERE a.user_id IS NULL
	`).Scan(&orphanCount)
	if err != nil || orphanCount > 0 {
		return err
	}

	_, err = db.ExecContext(ctx, `
		ALTER TABLE properties
		ADD CONSTRAINT fk_properties_agent
		FOREIGN KEY (agent_id) REFERENCES agents(user_id)
		ON DELETE RESTRICT
		ON UPDATE CASCADE
	`)
	return err
}
