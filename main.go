// vigie : un tableau de bord du homelab dans le terminal, en lecture seule.
// Ce fichier lit les options de la ligne de commande et lance la boucle de Bubble Tea ; tout l'écran est dans
// internal/ui, les couleurs dans internal/theme.
// V0.2 : en mode réel, seuls les conteneurs sont lus ; Prometheus, les alertes et les relances suivent.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	demodata "github.com/PiotrGc/vigie/internal/demo"
	"github.com/PiotrGc/vigie/internal/docker"
	"github.com/PiotrGc/vigie/internal/donnees"
	"github.com/PiotrGc/vigie/internal/ui"
)

func main() {
	demo := flag.Bool("demo", false, "afficher des données fictives, sans réseau ni Docker")
	flag.Parse()

	// La démo avance avec le temps écoulé depuis le lancement (la panne de serveur-http arrive au bout de 6 s),
	// et se relit chaque seconde. Le vrai homelab se relit toutes les 15 s, l'intervalle de mesure de Prometheus.
	debut := time.Now()
	source, intervalle := ui.Source(func(t time.Time) donnees.Etat { return demodata.Etat(t, t.Sub(debut)) }), time.Second
	if !*demo {
		source, intervalle = lireLeHomelab, 15*time.Second
	}

	// tea.NewProgram prend la main sur le terminal (mode brut, écran à part) et lance la boucle :
	// événement → Update → View, jusqu'à tea.Quit. Run rend la main quand le programme s'arrête.
	if _, err := tea.NewProgram(ui.Nouveau(*demo, source, intervalle)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "vigie :", err)
		os.Exit(1)
	}
}

// lireLeHomelab : la source du mode réel. Chaque partie lit sa source ; si l'une échoue, son panneau affiche
// l'erreur et les autres continuent.
func lireLeHomelab(t time.Time) donnees.Etat {
	e := donnees.Etat{
		MisAJour:      t,
		ErrPrometheus: "pas encore branché (V0.3)",
		ErrAlertes:    "pas encore branché (V0.4)",
		ErrRelances:   "pas encore branché (V0.5)",
	}
	var err error
	if e.Conteneurs, err = docker.Lire(context.Background()); err != nil {
		e.ErrConteneurs = err.Error()
	}
	return e
}
