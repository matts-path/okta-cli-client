package okta

import (
	"fmt"
	"runtime"

	"github.com/okta/okta-cli-client/sdk"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long:  "Display version information for the Okta CLI client and SDK",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Okta CLI Client\n")
		fmt.Printf("CLI Version: %s\n", getCLIVersion())
		fmt.Printf("Build Date: %s\n", getBuildDate())
		fmt.Printf("Build Time: %s\n", getBuildTime())
		fmt.Printf("SDK Version: %s\n", sdk.Version)
		fmt.Printf("Go Version: %s\n", runtime.Version())
		fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	},
}

// getCLIVersion returns the CLI version, with fallback
func getCLIVersion() string {
	if cliVersion != "" {
		return cliVersion
	}
	return "dev"
}

// getBuildDate returns the build date, with fallback
func getBuildDate() string {
	if buildDate != "" {
		return buildDate
	}
	return "unknown"
}

// getBuildTime returns the build time, with fallback
func getBuildTime() string {
	if buildTime != "" {
		return buildTime
	}
	return "unknown"
}

func init() {
	rootCmd.AddCommand(versionCmd)
}