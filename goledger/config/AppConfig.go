package config

type AppConfig struct {
	Server struct {
		Port string
		Host string
	}
	Database struct {
		Engine                  string
		User                    string
		Password                string
		DbName                  string
		SSLMode                 string
		Host                    string
		Port                    string
		SeedPredefinedJsonFiles bool
		StartMigration          bool
		LogMode                 string
	}
	Jwks struct {
		Uri string
		Kid string
	}
}
