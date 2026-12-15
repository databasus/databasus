package config

import (
	"os"
	"runtime"
)

const methodVariable = "DATABASUS_INSTALLATION_METHOD"

type installation struct {
	isDesktop    bool
	platform     string
	architecture string
	method       string
}

func getInstallationType(isDesktop bool) string {
	return installation{
		isDesktop:    isDesktop,
		platform:     runtime.GOOS,
		architecture: runtime.GOARCH,
		method:       os.Getenv(methodVariable),
	}.getType()
}

func (i installation) getType() string {
	architecture := i.architecture
	if architecture == "amd64" {
		architecture = "x64"
	}

	if !i.isDesktop {
		method := "docker"
		if i.method == "helm" {
			method = "helm"
		}

		return "server-" + architecture + "-" + method
	}

	method := "dev"
	switch i.platform {
	case "windows":
		if i.method == "windows" {
			method = i.method
		}
	case "linux":
		if i.method == "deb" || i.method == "rpm" || (i.method == "pacman" && i.architecture == "amd64") {
			method = i.method
		}
	}

	return "desktop-" + architecture + "-" + method
}
