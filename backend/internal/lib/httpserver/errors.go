package httpserver

import "errors"

var (
	ErrUnknownAccessMark    = errors.New("the contract has an unknown access mark")
	ErrNotOneContractServer = errors.New("the contract must declare exactly one server")
)
