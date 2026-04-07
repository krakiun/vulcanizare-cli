package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/api"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Configureaza CLI (API URL, Google Maps key)",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)
	bold := color.New(color.Bold)

	bold.Println("=== Configurare Vulcanizare CLI ===")
	fmt.Println()

	// API Base URL
	defaultURL := cfg.APIBaseURL
	if defaultURL == "" {
		defaultURL = "https://api.vulcanizaremobila.com"
	}
	fmt.Printf("API Base URL [%s]: ", defaultURL)
	apiURL, _ := reader.ReadString('\n')
	apiURL = strings.TrimSpace(apiURL)
	if apiURL == "" {
		apiURL = defaultURL
	}

	// Google Maps API Key
	fmt.Printf("Google Maps API Key [%s]: ", maskKey(cfg.MapsAPIKey))
	mapsKey, _ := reader.ReadString('\n')
	mapsKey = strings.TrimSpace(mapsKey)
	if mapsKey == "" {
		mapsKey = cfg.MapsAPIKey
	}

	// Test API connection
	fmt.Print("\nTestez conexiunea la API... ")
	client := api.New(apiURL, "")
	_, err := client.Get("/docs")
	// Any response (even 404/403) means the server is up
	if err != nil && isConnectionError(err) {
		color.Red("EROARE")
		fmt.Printf("Nu pot conecta la %s\n", apiURL)
		fmt.Println("Continui oricum cu salvarea configuratiei.")
	} else {
		color.Green("OK")
	}

	cfg.APIBaseURL = apiURL
	cfg.MapsAPIKey = mapsKey
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("eroare salvare config: %w", err)
	}

	fmt.Println()
	color.Green("✓ CLI configurat cu succes!")
	fmt.Println("Urmatorul pas: vulcanizare register")
	return nil
}

func maskKey(key string) string {
	if len(key) <= 8 {
		return strings.Repeat("*", len(key))
	}
	return key[:4] + strings.Repeat("*", len(key)-8) + key[len(key)-4:]
}

func isConnectionError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "eroare conexiune") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host")
}
