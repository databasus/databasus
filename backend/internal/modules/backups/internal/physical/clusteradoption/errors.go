package clusteradoption

import "errors"

// errAdoptionRaced rolls back an adoption whose source cluster or saved identity changed after the
// decision, so the caller treats the cluster as not adopted and the next identity check decides again.
var errAdoptionRaced = errors.New("the source cluster changed during the adoption")
