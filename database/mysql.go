package database

var connection string

// Package initialization
func init() {
	connection = "MySQL"
}

func GetConnection() string {
	return connection
}