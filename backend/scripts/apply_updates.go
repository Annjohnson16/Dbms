package main

import (
    "fmt"
    "log"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "github.com/joho/godotenv"
    "os"
)

func mustLoadEnv(path string) {
    if err := godotenv.Load(path); err != nil {
        log.Fatalf("failed to load env file %s: %v", path, err)
    }
}

func main() {
    // Load config.env from backend folder
    mustLoadEnv("config.env")

    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")
    user := os.Getenv("DB_USER")
    password := os.Getenv("DB_PASSWORD")
    dbname := os.Getenv("DB_NAME")

    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect to database: %v", err)
    }

    // The SQL updates to run (same as proposed earlier)
    sql := `
BEGIN;

-- 1) Populate routes 'from' and 'to' based on seeded data assumptions
UPDATE routes SET "from" = 'Lagos'  WHERE id = 1;
UPDATE routes SET "to"   = 'Abuja'  WHERE id = 1;

UPDATE routes SET "from" = 'Abuja'  WHERE id = 2;
UPDATE routes SET "to"   = 'Kano'   WHERE id = 2;

UPDATE routes SET "from" = 'Lagos'  WHERE id = 3;
UPDATE routes SET "to"   = 'Kano'   WHERE id = 3;

UPDATE routes SET "from" = 'Port Harcourt' WHERE id = 4;
UPDATE routes SET "to"   = 'Enugu'         WHERE id = 4;

UPDATE routes SET "from" = 'Enugu'  WHERE id = 5;
UPDATE routes SET "to"   = 'Abuja'  WHERE id = 5;

-- 2) Set schedules to a common date we can test against and ensure status is active
UPDATE schedules SET date = '2025-10-20', status = 'active' WHERE route_id IN (1,2,3,4,5);

-- 3) Reset available seats to total seats on buses used by those schedules
UPDATE buses SET available_seats = total_seats WHERE id IN (SELECT DISTINCT bus_id FROM schedules WHERE route_id IN (1,2,3,4,5));

COMMIT;
`;

    if err := db.Exec(sql).Error; err != nil {
        log.Fatalf("failed to execute SQL updates: %v", err)
    }

    fmt.Println("SQL updates applied successfully.")

    // Quick verification: print routes rows
    type Route struct {
        ID   int
        From string `gorm:"column:from"`
        To   string `gorm:"column:to"`
    }
    var routes []Route
    if err := db.Raw("SELECT id, \"from\", \"to\" FROM routes ORDER BY id").Scan(&routes).Error; err != nil {
        log.Fatalf("failed to query routes: %v", err)
    }
    fmt.Println("routes:")
    for _, r := range routes {
        fmt.Printf("%d: from=%q to=%q\n", r.ID, r.From, r.To)
    }
}
