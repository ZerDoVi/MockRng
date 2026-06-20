package main

import (
	"rng/database"
	"rng/randomchance"
)

func main() {
	db := database.Connect()
	defer db.Close()
	randomchance.DbRng = db
	randomchance.Rng()
}
