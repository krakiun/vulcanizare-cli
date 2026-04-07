package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/krakiun/vulcanizare-cli/internal/api"
	"github.com/krakiun/vulcanizare-cli/internal/maps"
	"golang.org/x/term"
)

var tipServiciuOptiuni = []struct {
	Cheie      string
	Eticheta   string
	Descriere  string
}{
	{"pana", "Pana (reparare)", "Roata are pana — reparare / petec"},
	{"schimb-sezon", "Schimb sezonier", "Montare/demontare anvelope vara↔iarna"},
	{"echilibrare", "Echilibrare roti", "Echilibrare dupa montaj sau vibratie la volan"},
	{"vulcanizare-completa", "Vulcanizare completa", "Mai multe operatiuni / evaluare completa"},
}

var (
	flagTelefon      string
	flagAdresa       string
	flagDescriere    string
	flagTipServiciu  string
	flagCauciucNou   bool
)

var solicitareCmd = &cobra.Command{
	Use:   "solicitare",
	Short: "Trimite o solicitare de vulcanizare mobila",
	Example: `  vulcanizare solicitare --adresa "Piata Unirii, Bucuresti"
  vulcanizare solicitare --adresa "Str. Victoriei 10" --tip-serviciu pana
  vulcanizare solicitare --adresa "Str. Victoriei 10" --tip-serviciu schimb-sezon --cauciuc-nou`,
	RunE: runSolicitare,
}

func init() {
	solicitareCmd.Flags().StringVar(&flagTelefon, "telefon", "", "Numar de telefon pentru contact")
	solicitareCmd.Flags().StringVar(&flagAdresa, "adresa", "", "Adresa unde se afla masina (obligatoriu)")
	solicitareCmd.Flags().StringVar(&flagDescriere, "descriere", "", "Detalii suplimentare")
	solicitareCmd.Flags().StringVar(&flagTipServiciu, "tip-serviciu", "", "Tipul serviciului: pana | schimb-sezon | echilibrare | vulcanizare-completa")
	solicitareCmd.Flags().BoolVar(&flagCauciucNou, "cauciuc-nou", false, "Ai nevoie si de un cauciuc nou (nu ai de rezerva)")
	_ = solicitareCmd.MarkFlagRequired("adresa")
}

func runSolicitare(cmd *cobra.Command, args []string) error {
	if cfg.AccessToken == "" {
		return fmt.Errorf("nu esti autentificat — ruleaza mai intai: vulcanizare register")
	}

	reader := bufio.NewReader(os.Stdin)
	bold := color.New(color.Bold)

	bold.Println("=== Solicitare Vulcanizare Mobila ===")
	fmt.Println()

	// Geocode address
	var lat, lng float64
	var formattedAddr string

	if cfg.MapsAPIKey != "" {
		fmt.Printf("Caut adresa pe Google Maps: %s\n", flagAdresa)
		geo, err := maps.Geocode(flagAdresa, cfg.MapsAPIKey)
		if err != nil {
			color.Yellow("Avertisment: geocodare esuata (%v)", err)
			fmt.Println("Continui cu adresa furnizata.")
			formattedAddr = flagAdresa
		} else {
			formattedAddr = geo.FormattedAddress
			lat = geo.Lat
			lng = geo.Lng
			fmt.Printf("\nAdresa gasita: %s\n", color.CyanString(formattedAddr))
			fmt.Printf("Coordonate:   %.6f, %.6f\n", lat, lng)
			fmt.Print("\nConfirmi aceasta adresa? [Y/n]: ")
			confirm, _ := reader.ReadString('\n')
			confirm = strings.ToLower(strings.TrimSpace(confirm))
			if confirm == "n" || confirm == "no" || confirm == "nu" {
				return fmt.Errorf("solicitare anulata — reincearca cu o adresa mai precisa")
			}
		}
	} else {
		formattedAddr = flagAdresa
		color.Yellow("Sfat: ruleaza 'vulcanizare init' si adauga un Google Maps API Key pentru geocodare precisa.")
	}

	// Phone number
	telefon := flagTelefon
	if telefon == "" {
		fmt.Print("\nNumar telefon pentru contact (Enter pentru a sari): ")
		t, _ := reader.ReadString('\n')
		telefon = strings.TrimSpace(t)
	}
	if telefon == "" {
		telefon = "0700000000" // placeholder
	} else {
		telefon = normalizePhone(telefon)
	}

	// Tip serviciu — prompt interactiv daca nu e furnizat ca flag
	tipServiciu := flagTipServiciu
	if tipServiciu == "" {
		fmt.Println("\nTipul serviciului necesar:")
		for i, opt := range tipServiciuOptiuni {
			fmt.Printf("  %d. %s — %s\n", i+1, color.CyanString(opt.Eticheta), opt.Descriere)
		}
		fmt.Print("Alege (1-4, Enter pentru 'pana'): ")
		alegere, _ := reader.ReadString('\n')
		alegere = strings.TrimSpace(alegere)
		switch alegere {
		case "2":
			tipServiciu = "schimb-sezon"
		case "3":
			tipServiciu = "echilibrare"
		case "4":
			tipServiciu = "vulcanizare-completa"
		default:
			tipServiciu = "pana"
		}
	}

	// Cauciuc nou
	cauciucNou := flagCauciucNou
	if !cauciucNou && tipServiciu == "pana" {
		fmt.Print("Ai nevoie si de un cauciuc nou? [y/N]: ")
		raspuns, _ := reader.ReadString('\n')
		raspuns = strings.ToLower(strings.TrimSpace(raspuns))
		cauciucNou = raspuns == "y" || raspuns == "da"
	}

	// Description
	descriere := flagDescriere
	if descriere == "" {
		fmt.Print("Detalii suplimentare (optional, Enter skip): ")
		d, _ := reader.ReadString('\n')
		descriere = strings.TrimSpace(d)
	}

	// Build structured description for API
	tipLabel := tipServiciu
	for _, opt := range tipServiciuOptiuni {
		if opt.Cheie == tipServiciu {
			tipLabel = opt.Eticheta
			break
		}
	}
	cauciucStr := "NU"
	if cauciucNou {
		cauciucStr = "DA"
	}
	structuredDesc := fmt.Sprintf("[TIP: %s] [CAUCIUC NOU: %s]", tipLabel, cauciucStr)
	if descriere != "" {
		structuredDesc += " " + descriere
	}

	client := api.New(cfg.APIBaseURL, cfg.AccessToken)

	// Create request
	fmt.Print("\nCreez solicitarea... ")
	body := map[string]interface{}{
		"telefon": telefon,
		"adresa":  formattedAddr,
	}
	if lat != 0 {
		body["lat"] = lat
		body["lng"] = lng
	}
	body["descriere"] = structuredDesc

	result, err := client.Post("/vulcanizare/solicitare", body)
	if err != nil {
		color.Red("EROARE")
		return fmt.Errorf("%w", err)
	}
	color.Green("OK")

	codSolicitare, _ := result["cod_solicitare"].(string)
	debugCod, _ := result["cod_confirmare_debug"].(string)

	fmt.Printf("\nCod solicitare: %s\n", color.CyanString(codSolicitare))
	if debugCod != "" {
		color.Yellow("(dev mode) Cod confirmare: %s", debugCod)
	} else {
		fmt.Println("Un SMS cu codul de confirmare a fost trimis.")
	}

	// SMS confirmation
	fmt.Print("\nIntrodu codul SMS de confirmare (4 cifre): ")
	codeBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		line, _ := reader.ReadString('\n')
		codeBytes = []byte(strings.TrimSpace(line))
	}
	codConfirmare := strings.TrimSpace(string(codeBytes))

	fmt.Print("Confirm solicitarea... ")
	_, err = client.Post("/vulcanizare/confirmare", map[string]interface{}{
		"cod_solicitare": codSolicitare,
		"cod_confirmare": codConfirmare,
	})
	if err != nil {
		color.Red("EROARE")
		return fmt.Errorf("%w", err)
	}
	color.Green("OK")

	if err := cfg.SetCodSolicitare(codSolicitare); err != nil {
		return fmt.Errorf("eroare salvare cod: %w", err)
	}

	fmt.Println()
	color.Green("✓ Solicitare %s confirmata!", codSolicitare)
	fmt.Println("Ofertele vor aparea in curand. Ruleaza:")
	fmt.Println("  vulcanizare oferte --watch")
	return nil
}
