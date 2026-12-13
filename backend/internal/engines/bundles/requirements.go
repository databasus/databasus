package bundles

import (
	"slices"

	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/engines/mariadb"
	"databasus-backend/internal/engines/mongodb"
	"databasus-backend/internal/engines/mysql"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

func GetRequirements(root string, isDesktop bool) []clienttools.Bundle {
	return slices.Concat(
		pgshared.GetClientToolBundles(root, !isDesktop),
		mysql.GetClientToolBundles(root),
		mariadb.GetClientToolBundles(root),
		mongodb.GetClientToolBundles(root),
	)
}
