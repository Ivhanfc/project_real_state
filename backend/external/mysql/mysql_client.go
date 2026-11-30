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

func ConnectionDB(ctx context.Context)(*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DB_USER")
	cfg.Passwd = os.Getenv("DB_PASSWORD")
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = "realstate"

	 var err error
	DB , err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatalf("Error in create connection with mysql: ,%w \n",err)
	}

	if err := DB.PingContext(ctx); err != nil {
		log.Fatalf("Error pinging db :%v \n", err)
	}
	fmt.Println("Database connection succesful!!")
	return DB, nil
}

// EnsureSchema creates the properties table if it does not exist and safely
// adds any missing columns so older local databases stay compatible.
func EnsureSchema(ctx context.Context, db *sql.DB) error {
	createTableQuery := `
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
		images_json LONGTEXT
	)`

	if _, err := db.ExecContext(ctx, createTableQuery); err != nil {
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
	}

	for _, stmt := range alterStatements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("failed migrating properties schema: %w", err)
		}
	}

	return nil
}