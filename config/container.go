package config

// InitDB connects to the database and brings its tables up to date.
func InitDB() {
	connectDB()
	MigrateDB()
}
