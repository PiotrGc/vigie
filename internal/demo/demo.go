// Package demo : des données fictives et déterministes pour le mode -demo (le GIF du README et les tests).
// Les noms des services sont ceux du homelab, déjà publics dans son README ; les entreprises sont inventées.
// Utilisé par : main.go (option -demo) et les tests de internal/ui.
// Ne lit rien : même heure et même durée écoulée donnent toujours le même état.
package demo

import (
	"fmt"
	"time"

	"github.com/PiotrGc/vigie/internal/donnees"
)

// PanneApres : le moment où serveur-http « tombe » dans la démo. Le GIF montre ainsi un conteneur qui s'arrête,
// sa cible qui passe au rouge et l'alerte qui arrive, en même temps.
const PanneApres = 6 * time.Second

// Etat rend l'état fictif du homelab à l'heure t, ecoule après le lancement de la démo.
func Etat(t time.Time, ecoule time.Duration) donnees.Etat {
	panne := ecoule >= PanneApres

	serveur := donnees.Conteneur{Nom: "serveur-http", Etat: "running", Sante: "none", Statut: "Up 3 days"}
	requetes := "3,2 /s"
	var alertes []donnees.Alerte
	if panne {
		depuis := ecoule - PanneApres
		serveur.Etat = "exited"
		serveur.Statut = fmt.Sprintf("Exited (2) %d seconds ago", int(depuis.Seconds()))
		requetes = "0,0 /s"
		alertes = []donnees.Alerte{{Nom: "ServiceTombe", Sujet: "serveur-http", Depuis: t.Add(-depuis)}}
	}

	return donnees.Etat{
		MisAJour: t,
		Conteneurs: []donnees.Conteneur{
			{Nom: "alertmanager", Etat: "running", Sante: "none", Statut: "Up 3 days"},
			{Nom: "caddy", Etat: "running", Sante: "healthy", Statut: "Up 3 days (healthy)"},
			{Nom: "candidatures", Etat: "running", Sante: "healthy", Statut: "Up 3 days (healthy)"},
			{Nom: "grafana", Etat: "running", Sante: "none", Statut: "Up 3 days"},
			{Nom: "kv-go", Etat: "running", Sante: "none", Statut: "Up 3 days"},
			{Nom: "node-exporter", Etat: "running", Sante: "none", Statut: "Up 3 days"},
			{Nom: "ntfy", Etat: "running", Sante: "starting", Statut: "Up 8 seconds (health: starting)"},
			{Nom: "prometheus", Etat: "running", Sante: "none", Statut: "Up 3 days"},
			serveur,
		},
		Cibles: []donnees.Cible{
			{Nom: "alertmanager", EnMarche: true},
			{Nom: "caddy", EnMarche: true},
			{Nom: "candidatures", EnMarche: true},
			{Nom: "kv-go", EnMarche: true},
			{Nom: "node", EnMarche: true},
			{Nom: "prometheus", EnMarche: true},
			{Nom: "serveur-http", EnMarche: !panne},
		},
		Chiffres: []donnees.Chiffre{
			{Nom: "CPU", Valeur: "12 %"},
			{Nom: "Mémoire", Valeur: "41 %"},
			{Nom: "Disque /home", Valeur: "63 %"},
			{Nom: "Requêtes HTTP", Valeur: requetes},
		},
		Alertes: alertes,
		Relances: []donnees.Relance{
			{Entreprise: "Atelier Nord", Date: t},
			{Entreprise: "Brume Cloud", Date: t},
			{Entreprise: "Société Exemple", Date: t},
		},
	}
}
