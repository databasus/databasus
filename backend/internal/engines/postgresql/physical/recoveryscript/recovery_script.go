// Package recoveryscript holds the shell script that turns a physical restore bundle into a data
// directory ready to start. Users download it next to their bundle, and the verification agent
// runs the same text inside its restore container, so both restore one way.
package recoveryscript

import _ "embed"

//go:embed recovery_script.sh
var recoveryScript string

func GetRecoveryScript() string { return recoveryScript }
