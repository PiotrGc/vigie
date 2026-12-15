// vigie : un tableau de bord du homelab dans le terminal, en lecture seule.
// Ce fichier lit les options de la ligne de commande et lance la boucle de Bubble Tea ; tout l'écran est dans
// internal/ui, les couleurs dans internal/theme.
// V0.0 : seul le mode démo existe. Le vrai homelab arrive à partir de la V0.2.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/PiotrGc/vigie/internal/ui"
)

func main() {
	demo := flag.Bool("demo", false, "afficher des données fictives, sans réseau ni Docker")
	flag.Parse()

	if !*demo {
		fmt.Fprintln(os.Stderr, "vigie : le mode réel arrive en V0.2. Pour l'instant : vigie -demo")
		os.Exit(2)
	}

	// tea.NewProgram prend la main sur le terminal (mode brut, écran à part) et lance la boucle :
	// événement → Update → View, jusqu'à tea.Quit. Run rend la main quand le programme s'arrête.
	if _, err := tea.NewProgram(ui.Nouveau(*demo)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "vigie :", err)
		os.Exit(1)
	}
}
