package clusteradoption

import (
	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

type Outcome int

const (
	// OutcomeNotAdopted leaves an identity mismatch as it is: the live cluster runs the current
	// source cluster's major, or the address reaches the saved cluster again.
	OutcomeNotAdopted Outcome = iota
	OutcomeAdopted
	// OutcomeUnsupportedMajor refuses a cluster of another major that physical backups do not support.
	OutcomeUnsupportedMajor
)

type Result struct {
	Outcome     Outcome
	LiveVersion pgshared.Version
	// IsAlreadyAdopted is set when the live cluster is the current source cluster already, because
	// another identity check adopted it after the caller read the saved identity.
	IsAlreadyAdopted bool
}

type adoptionComparison struct {
	Current *catalog.SourceCluster
	Live    pgphysical.ClusterIdentity
}

func decideAdoption(comparison adoptionComparison) Result {
	result := Result{Outcome: OutcomeNotAdopted, LiveVersion: comparison.Live.Version, IsAlreadyAdopted: false}

	currentSystemIdentifier := comparison.Current.SystemIdentifier
	if currentSystemIdentifier != nil && *currentSystemIdentifier == comparison.Live.SystemIdentifier {
		result.Outcome = OutcomeAdopted
		result.IsAlreadyAdopted = true

		return result
	}

	if comparison.Live.Version == comparison.Current.PostgresqlVersion {
		return result
	}

	if !comparison.Live.Version.IsPhysicalBackupSupported() {
		result.Outcome = OutcomeUnsupportedMajor

		return result
	}

	result.Outcome = OutcomeAdopted

	return result
}
