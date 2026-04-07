package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/api"
)

var contactCmd = &cobra.Command{
	Use:   "contact",
	Short: "Afiseaza datele de contact ale mecanicului acceptat",
	RunE:  runContact,
}

func runContact(cmd *cobra.Command, args []string) error {
	if cfg.AccessToken == "" {
		return fmt.Errorf("nu esti autentificat — ruleaza: vulcanizare register")
	}
	if cfg.CodSolicitare == "" {
		return fmt.Errorf("nicio solicitare activa — ruleaza mai intai: vulcanizare solicitare")
	}

	client := api.New(cfg.APIBaseURL, cfg.AccessToken)

	fmt.Printf("Obtin date contact pentru solicitarea %s...\n", color.CyanString(cfg.CodSolicitare))

	result, err := client.Get("/vulcanizare/" + cfg.CodSolicitare + "/contact")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	fmt.Println()
	bold := color.New(color.Bold)
	bold.Println("=== Date Contact Mecanic ===")

	if nume, ok := result["nume"].(string); ok {
		fmt.Printf("Firma:   %s\n", color.GreenString(nume))
	}
	if telefon, ok := result["telefon_vulcanizare"].(string); ok {
		fmt.Printf("Telefon: %s\n", color.CyanString(telefon))
	}
	if zona, ok := result["zona_acoperire"].(string); ok && zona != "" {
		fmt.Printf("Zona:    %s\n", zona)
	}
	if rating, ok := result["rating"].(float64); ok {
		fmt.Printf("Rating:  %.1f ⭐\n", rating)
	}

	fmt.Println()
	fmt.Println("Suna mecanicul pentru confirmare ETA si detalii.")
	return nil
}
