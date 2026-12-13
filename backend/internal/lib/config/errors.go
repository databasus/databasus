package config

import "errors"

var (
	ErrInstallation           = errors.New("invalid DATABASUS_INSTALLATION: set docker or leave unset for Desktop")
	ErrProfileConflict        = errors.New("--desktop-profile conflicts with DATABASUS_INSTALLATION=docker")
	ErrProfileDirectory       = errors.New("cannot determine Desktop profile directory")
	ErrDesktopSettings        = errors.New("invalid Desktop profile settings in desktop.json")
	ErrRequiredVariableNotSet = errors.New("required environment variable is not set")
	ErrInvalidVariable        = errors.New("environment variable has an invalid value")
)
