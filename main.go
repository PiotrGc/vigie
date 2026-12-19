// vigie : un tableau de bord du homelab dans le terminal, en lecture seule.
// Ce fichier lit les options de la ligne de commande, assemble la source des données (la démo ou le vrai homelab)
// et lance la boucle de Bubble Tea ; tout l'écran est dans internal/ui, les couleurs dans internal/theme.
// Mode réel : les conteneurs (docker ps), Prometheus et les alertes (par Grafana), les relances (par l'app
// Candidatures). Aucun port nouveau : tout passe par Caddy, sur 127.0.0.1.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/PiotrGc/vigie/internal/candidatures"
	demodata "github.com/PiotrGc/vigie/internal/demo"
	"github.com/PiotrGc/vigie/internal/docker"
	"github.com/PiotrGc/vigie/internal/donnees"
	"github.com/PiotrGc/vigie/internal/grafana"
	"github.com/PiotrGc/vigie/internal/theme"
	"github.com/PiotrGc/vigie/internal/ui"
)

// adresseRelances : la route de l'app Candidatures, derrière Caddy (le port 8001 est déjà ouvert, sur 127.0.0.1).
const adresseRelances = "http://127.0.0.1:8001/api/relances"

func main() {
	coffre := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "coffre")
	demo := flag.Bool("demo", false, "afficher des données fictives, sans réseau ni Docker")
	base := flag.String("grafana", "http://127.0.0.1:8000/grafana", "l'adresse de Grafana derrière Caddy (sur cette machine seulement)")
	// Le chemin des jetons passe en option, jamais un jeton lui-même : une option se voit dans la liste des processus.
	jetonGrafana := flag.String("jeton-grafana", filepath.Join(coffre, "grafana_vigie_jeton"),
		"le fichier du jeton Grafana, déposé par « coffre deverrouiller »")
	jetonCandidatures := flag.String("jeton-candidatures", filepath.Join(coffre, "candidatures_vigie_jeton"),
		"le fichier du jeton de l'app Candidatures, déposé par « coffre deverrouiller »")
	nomTheme := flag.String("theme", "auto", "sombre, clair, ou auto (selon le fond du terminal)")
	flag.Parse()

	// lipgloss.HasDarkBackground demande au terminal la couleur de son fond (une séquence d'échappement et sa
	// réponse) ; sans réponse, il suppose un fond sombre. Seulement en « auto ».
	palette, err := theme.Choisir(*nomTheme, func() bool { return lipgloss.HasDarkBackground(os.Stdin, os.Stdout) })
	if err != nil {
		fmt.Fprintln(os.Stderr, "vigie :", err)
		os.Exit(2)
	}

	// La démo avance avec le temps écoulé depuis le lancement (la panne de serveur-http arrive au bout de 6 s),
	// et se relit chaque seconde. Le vrai homelab se relit toutes les 15 s, l'intervalle de mesure de Prometheus.
	debut := time.Now()
	source, intervalle := ui.Source(func(t time.Time) donnees.Etat { return demodata.Etat(t, t.Sub(debut)) }), time.Second
	if !*demo {
		if err := grafana.VerifierBase(*base); err != nil {
			fmt.Fprintln(os.Stderr, "vigie :", err)
			os.Exit(2)
		}
		source, intervalle = lireLeHomelab(*base, *jetonGrafana, *jetonCandidatures), 15*time.Second
	}

	// tea.NewProgram prend la main sur le terminal (mode brut, écran à part) et lance la boucle :
	// événement → Update → View, jusqu'à tea.Quit. Run rend la main quand le programme s'arrête.
	if _, err := tea.NewProgram(ui.Nouveau(*demo, palette, source, intervalle)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "vigie :", err)
		os.Exit(1)
	}
}

// lireLeHomelab rend la source du mode réel. Chaque partie lit sa source ; si l'une échoue, son panneau affiche
// l'erreur et les autres continuent. Les jetons sont relus à chaque lecture : après « coffre deverrouiller »,
// vigie les trouve sans être relancé.
func lireLeHomelab(base, cheminJetonGrafana, cheminJetonCandidatures string) ui.Source {
	// Timeout : aucune requête HTTP ne dure plus de 3 s, même si Grafana ou l'app ne répondent plus.
	httpClient := &http.Client{Timeout: 3 * time.Second}
	return func(t time.Time) donnees.Etat {
		// Toute la lecture tient en 10 s, moins que l'intervalle de 15 s : deux lectures ne se chevauchent pas.
		ctx, annuler := context.WithTimeout(context.Background(), 10*time.Second)
		defer annuler()
		e := donnees.Etat{MisAJour: t}
		var err error
		if e.Conteneurs, err = docker.Lire(ctx); err != nil {
			e.ErrConteneurs = err.Error()
		}

		if j, err := grafana.LireJeton(cheminJetonGrafana); err != nil {
			// Sans jeton, ni Prometheus ni les alertes : les deux panneaux disent pourquoi.
			e.ErrPrometheus, e.ErrAlertes = err.Error(), err.Error()
		} else {
			g := grafana.Client{Base: base, Jeton: j, HTTP: httpClient}
			if e.Cibles, e.Chiffres, err = g.Lire(ctx); err != nil {
				e.ErrPrometheus = err.Error()
			}
			if e.Alertes, err = g.LireAlertes(ctx); err != nil {
				e.ErrAlertes = err.Error()
			}
		}

		// LireJeton sert aux deux jetons : un fichier du coffre, une ligne de caractères visibles.
		j, err := grafana.LireJeton(cheminJetonCandidatures)
		if err == nil {
			e.Relances, err = candidatures.Lire(ctx, httpClient, adresseRelances, j)
		}
		if err != nil {
			e.ErrRelances = err.Error()
		}
		return e
	}
}
