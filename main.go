package main

import "github.com/okta/okta-cli-client/okta"

// Version information injected at build time
var (
	version   = "dev"      // Injected via -ldflags at build time
	buildDate = "unknown"  // Injected via -ldflags at build time
	buildTime = "unknown"  // Injected via -ldflags at build time
)

func main() {
	// Pass version info to the CLI
	okta.SetVersionInfo(version, buildDate, buildTime)
	okta.Execute()
}
