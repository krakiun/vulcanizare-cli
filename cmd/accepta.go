package cmd

import (
	"fmt"
	"strconv"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/api"
)

var flagOfertaID int

var acceptaCmd = &cobra.Command{
	Use:     "accepta",
	Short:   "Accepta o oferta de vulcanizare",
	Example: `  vulcanizare accepta --oferta 1`,
	RunE:    runAccepta,
}

func init() {
	acceptaCmd.Flags().IntVar(&flagOfertaID, "oferta", 0, "ID-ul ofertei de acceptat (din 'vulcanizare oferte')")
	_ = acceptaCmd.MarkFlagRequired("oferta")
}

func runAccepta(cmd *cobra.Command, args []string) error {
	if cfg.AccessToken == "" {
		return fmt.Errorf("nu esti autentificat — ruleaza: vulcanizare register")
	}
	if cfg.CodSolicitare == "" {
		return fmt.Errorf("nicio solicitare activa — ruleaza mai intai: vulcanizare solicitare")
	}

	client := api.New(cfg.APIBaseURL, cfg.AccessToken)

	path := "/vulcanizare/" + cfg.CodSolicitare + "/accepta/" + strconv.Itoa(flagOfertaID)
	fmt.Printf("Accept oferta %d pentru solicitarea %s... ",
		flagOfertaID, color.CyanString(cfg.CodSolicitare))

	result, err := client.Post(path, nil)
	if err != nil {
		color.Red("EROARE")
		return fmt.Errorf("%w", err)
	}
	color.Green("OK")

	mesaj, _ := result["mesaj"].(string)
	fmt.Println()
	color.Green("✓ " + mesaj)
	fmt.Println("\nVerifica statusul:  vulcanizare contact")
	return nil
}
