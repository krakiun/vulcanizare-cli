package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/api"
)

var flagWatch bool

var oferteCmd = &cobra.Command{
	Use:   "oferte",
	Short: "Afiseaza ofertele primite pentru solicitarea curenta",
	Example: `  vulcanizare oferte
  vulcanizare oferte --watch`,
	RunE: runOferte,
}

func init() {
	oferteCmd.Flags().BoolVar(&flagWatch, "watch", false, "Monitorizeaza ofertele la fiecare 60s (max 10 min)")
}

func runOferte(cmd *cobra.Command, args []string) error {
	if cfg.AccessToken == "" {
		return fmt.Errorf("nu esti autentificat — ruleaza: vulcanizare register")
	}
	if cfg.CodSolicitare == "" {
		return fmt.Errorf("nicio solicitare activa — ruleaza mai intai: vulcanizare solicitare")
	}

	client := api.New(cfg.APIBaseURL, cfg.AccessToken)

	if !flagWatch {
		return fetchAndPrintOferte(client, cfg.CodSolicitare)
	}

	// Watch mode: poll every 60s for up to 10 minutes
	color.Cyan("Urmaresc ofertele pentru %s (max 10 minute)...\n", cfg.CodSolicitare)
	for i := 1; i <= 10; i++ {
		fmt.Printf("[%d/10] Verific oferte... ", i)
		result, err := getOferte(client, cfg.CodSolicitare)
		if err != nil {
			color.Red("eroare: %v", err)
		} else {
			oferte := extractOferte(result)
			if len(oferte) > 0 {
				fmt.Println()
				color.Green("✓ %d oferte primite!", len(oferte))
				printOferteTable(oferte)
				fmt.Println("\nRuleaza: vulcanizare accepta --oferta <ID>")
				return nil
			}
			color.Yellow("nicio oferta inca")
		}
		if i < 10 {
			fmt.Printf("  Urmatoarea verificare in 60s... (Ctrl+C pentru stop)\n")
			time.Sleep(60 * time.Second)
		}
	}

	fmt.Println()
	color.Yellow("Nicio oferta primita in 10 minute.")
	fmt.Println("Incearca sa retrimiti solicitarea sau contacteaza suportul.")
	return nil
}

func fetchAndPrintOferte(client *api.Client, cod string) error {
	result, err := getOferte(client, cod)
	if err != nil {
		return err
	}
	oferte := extractOferte(result)
	status, _ := result["solicitare_status"].(string)

	fmt.Printf("Solicitare: %s  |  Status: %s\n\n",
		color.CyanString(cod), color.YellowString(status))

	if len(oferte) == 0 {
		color.Yellow("Nicio oferta disponibila inca.")
		fmt.Println("Incearca: vulcanizare oferte --watch")
		return nil
	}
	printOferteTable(oferte)
	fmt.Println("\nAccepta o oferta: vulcanizare accepta --oferta <ID>")
	return nil
}

func getOferte(client *api.Client, cod string) (map[string]interface{}, error) {
	return client.Get("/vulcanizare/" + cod + "/oferte")
}

func extractOferte(result map[string]interface{}) []map[string]interface{} {
	raw, ok := result["oferte"]
	if !ok {
		return nil
	}
	// Re-marshal to get []map
	b, _ := json.Marshal(raw)
	var oferte []map[string]interface{}
	_ = json.Unmarshal(b, &oferte)
	return oferte
}

func printOferteTable(oferte []map[string]interface{}) {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "Furnizor", "Pret (RON)", "ETA (min)", "Status")

	for _, o := range oferte {
		id := fmt.Sprintf("%.0f", toFloat(o["id"]))
		furnizor, _ := o["furnizor"].(string)
		pret := fmt.Sprintf("%.2f", toFloat(o["pret"]))
		eta := fmt.Sprintf("%.0f", toFloat(o["eta_minute"]))
		status, _ := o["status"].(string)
		_ = table.Append([]string{id, furnizor, pret, eta, status})
	}
	_ = table.Render()
}

func toFloat(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	}
	return 0
}
