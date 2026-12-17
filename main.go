// vigie : un tableau de bord du homelab dans le terminal, en lecture seule.
// Ce fichier lit les options de la ligne de commande et lance la boucle de Bubble Tea ; tout l'écran est dans
// internal/ui, les couleurs dans internal/theme.
// V0.1 : seul le mode démo existe. Le vrai homelab arrive à partir de la V0.2.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	demodata "github.com/PiotrGc/vigie/internal/demo"
	"github.com/PiotrGc/vigie/internal/donnees"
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
	// La démo avance avec le temps écoulé depuis le lancement : la panne de serveur-http arrive au bout de 6 s.
	debut := time.Now()
	source := func(t time.Time) donnees.Etat { return demodata.Etat(t, t.Sub(debut)) }
	if _, err := tea.NewProgram(ui.Nouveau(true, source, time.Second)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "vigie :", err)
		os.Exit(1)
	}
}
