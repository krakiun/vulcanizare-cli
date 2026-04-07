package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/config"
)

var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "vulcanizare",
	Short: "Comanda o vulcanizare mobila in Romania",
	Long: `Vulcanizare Mobila CLI — comanda reparare anvelope la fata locului.

Flux complet:
  vulcanizare init                              — configureaza CLI (prima data)
  vulcanizare register                          — creeaza cont sau autentifica-te
  vulcanizare solicitare --adresa "Str. ta"     — trimite solicitare
  vulcanizare oferte --watch                    — urmareste ofertele
  vulcanizare accepta --oferta 1                — accepta oferta
  vulcanizare contact                           — date contact mecanic`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(loadConfig)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(registerCmd)
	rootCmd.AddCommand(solicitareCmd)
	rootCmd.AddCommand(oferteCmd)
	rootCmd.AddCommand(acceptaCmd)
	rootCmd.AddCommand(contactCmd)
}

func loadConfig() {
	var err error
	cfg, err = config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Eroare incarcare config: %v\n", err)
		os.Exit(1)
	}
}
