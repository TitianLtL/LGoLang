package main

import (
	"database/sql"
	"fmt"
	"go_tut/tut_1/repository"
	"log"
	"time"

	// The underscore import registers the driver's side effects without exposing its internals
	_ "github.com/lib/pq"
)

func main() {
	// 1. Define your Data Source Name (DSN) connection string
	connStr := "host=localhost port=5432 user=airflow password=airflow dbname=airflow sslmode=disable"

	// 2. Initialize the sql.DB pool abstraction
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error validating sql.Open arguments: %v", err)
	}

	// Keep the pool open for the lifetime of the application.
	// Defer close here is ideal for small scripts or the main function.
	defer db.Close()

	// 3. Set ideal connection pool configurations
	db.SetMaxOpenConns(25)                 // Upper limit of simultaneous connections
	db.SetMaxIdleConns(25)                 // Keep idle connections ready to handle spikes
	db.SetConnMaxLifetime(5 * time.Minute) // Recycle connections before the server drops them
	db.SetConnMaxIdleTime(2 * time.Minute) // Prune connections idle for too long

	// 4. Force a network round-trip to verify the credentials and database availability
	err = db.Ping()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	var roleRepo = repository.NewRoleRepository(db)
	var cid int64
	cid, err = roleRepo.CreateRole(7, "tester7")
	log.Fatalf("roles creating : %v", cid)
	if err != nil {
		log.Fatalf("Error creating role: %v", err)
	}
	//var roles []repository.Role
	//roles, err = roleRepo.GetRoles()

	roles, _ := roleRepo.GetRoles()

	defer db.Close()

	fmt.Println("role s %v", roles)
	fmt.Println("Successfully connected to the database connection pool!")
}
