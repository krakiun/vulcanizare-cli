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
	"golang.org/x/term"
)

var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Creeaza cont sau autentifica-te cu numarul de telefon",
	RunE:  runRegister,
}

func runRegister(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)
	bold := color.New(color.Bold)

	bold.Println("=== Autentificare Vulcanizare Mobila ===")
	fmt.Println()

	// Phone number
	fmt.Print("Numar telefon (ex: 0712345678): ")
	phone, _ := reader.ReadString('\n')
	phone = strings.TrimSpace(phone)
	phone = normalizePhone(phone)

	// First / last name (optional)
	fmt.Print("Prenume (optional, Enter pentru skip): ")
	firstName, _ := reader.ReadString('\n')
	firstName = strings.TrimSpace(firstName)

	fmt.Print("Nume (optional, Enter pentru skip): ")
	lastName, _ := reader.ReadString('\n')
	lastName = strings.TrimSpace(lastName)

	client := api.New(cfg.APIBaseURL, "")

	// Step 1: send verification SMS
	fmt.Print("\nTrimet codul SMS... ")
	_, err := client.Post("/auth/init", map[string]interface{}{
		"phone":             phone,
		"notification_type": "sms",
	})
	if err != nil {
		color.Red("EROARE")
		return fmt.Errorf("nu pot trimite SMS: %w", err)
	}
	color.Green("OK")
	fmt.Println("Un cod de 4 cifre a fost trimis pe numarul tau.")

	// Step 2: enter SMS code
	fmt.Print("Introdu codul SMS: ")
	codeBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		// Fallback to plain reader if terminal not available
		code, _ := reader.ReadString('\n')
		codeBytes = []byte(strings.TrimSpace(code))
	}
	code := strings.TrimSpace(string(codeBytes))

	// Step 3: register (creates user if not exists)
	if firstName != "" || lastName != "" {
		_, _ = client.Post("/auth/register", map[string]interface{}{
			"phone":             phone,
			"first_name":        firstName,
			"last_name":         lastName,
			"notification_type": "sms",
		})
	}

	// Step 4: verify code → get tokens
	fmt.Print("Verific codul... ")
	result, err := client.Post("/auth/verify", map[string]interface{}{
		"phone": phone,
		"code":  code,
	})
	if err != nil {
		color.Red("EROARE")
		return fmt.Errorf("cod incorect sau expirat: %w", err)
	}
	color.Green("OK")

	accessToken, _ := result["access_token"].(string)
	refreshToken, _ := result["refresh_token"].(string)

	if accessToken == "" {
		return fmt.Errorf("nu am primit token de la server")
	}

	if err := cfg.SetTokens(accessToken, refreshToken); err != nil {
		return fmt.Errorf("eroare salvare token: %w", err)
	}

	fmt.Println()
	name := strings.TrimSpace(firstName + " " + lastName)
	if name == "" {
		name = phone
	}
	color.Green("✓ Autentificat ca %s", name)
	fmt.Println("Urmatorul pas: vulcanizare solicitare --adresa \"Adresa ta\"")
	return nil
}

// normalizePhone converts various Romanian phone formats to +40XXXXXXXXX
func normalizePhone(phone string) string {
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	if strings.HasPrefix(phone, "+40") {
		return phone
	}
	if strings.HasPrefix(phone, "40") && len(phone) == 11 {
		return "+" + phone
	}
	if strings.HasPrefix(phone, "0") && len(phone) == 10 {
		return "+4" + phone
	}
	if len(phone) == 9 {
		return "+40" + phone
	}
	return phone
}
