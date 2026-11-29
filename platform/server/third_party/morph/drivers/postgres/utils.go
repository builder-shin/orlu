package postgres

import (
	"net/url"

	"github.com/builder-shin/orlu/platform/server/third_party/morph/drivers"
)

func extractDatabaseNameFromURL(URL string) (string, error) {
	uri, err := url.Parse(URL)
	if err != nil {
		return "", err
	}

	return uri.Path[1:], nil
}

func getDefaultConfig() *driverConfig {
	return &driverConfig{
		Config: drivers.Config{
			MigrationsTable:        "db_migrations",
			StatementTimeoutInSecs: 300,
			MigrationMaxSize:       defaultMigrationMaxSize,
		},
	}
}
