/*
Copyright © 2025 Alex Chan alyxchan87@gmail.com
*/

// Package cmd is the root cmd for the ProxyCache cli tool
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ProxyCache",
	Short: "A high-performance caching proxy for any web service.",
	Long: `ProxyCache is a lightweight, high-performance caching proxy for any web service.
It acts as an intermediary between clients and external web services,
enhancing response times and reducing the load on these services by
leveraging a caching mechanism powered by Redis.

Key Features:
  - Caching Layer: Automatically caches HTTP responses to minimize redundant requests.
  - Redis Integration: Utilizes Redis for fast, in-memory key-value storage.
  - Rate Limiting: Implements a token bucket algorithm to control request rates.
  - Flexible: Can proxy requests to any web API.

Example Usage:
  proxycache --port 8080 --redirectURL http://api.example.com`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ProxyCache.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().IntP("port", "p", 8080, "port on which the caching proxy server will run")
	rootCmd.Flags().StringP("redirectURL", "u", "", "URL of the server to which the requests will be forwarded")
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
