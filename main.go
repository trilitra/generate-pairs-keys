package main

import (
	"cobra/cmd"
	"cobra/keys"
	"cobra/logger"
	"cobra/signatures"
)

func main() {
	rootCmd := cmd.RootCmd()
	keys.Init(rootCmd)
	signatures.Init(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		logger.HaltOnErr(err, "Initial setup failed")
	}

}
