package main

import "path/filepath"

func resolveCredentialPath(path string) (string, error) { return filepath.EvalSymlinks(path) }
