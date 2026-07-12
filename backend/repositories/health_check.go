package repositories

import "product-search-benchmark/database"

func CheckPostgres() bool {
	if database.DB == nil {
		return false
	}
	return database.DB.Ping() == nil
}
