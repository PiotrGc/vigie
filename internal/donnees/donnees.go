// Package donnees : les types de ce que vigie affiche (conteneurs, cibles, chiffres clés, alertes, relances),
// sans savoir d'où ils viennent.
// Utilisé par : internal/ui (l'affichage), internal/demo (les données fictives), et les lecteurs du vrai homelab.
// Ne lit rien et n'affiche rien.
package donnees

import (
	"strings"
	"time"
	"unicode"
)

// Niveau : la gravité d'une ligne, qui décide de sa couleur (vert, orange ou rouge désaturés du thème).
type Niveau int

// iota numérote les constantes : OK = 0, Attention = 1, Erreur = 2.
const (
	OK Niveau = iota
	Attention
	Erreur
)

// Conteneur : un conteneur du homelab, tel que Docker le décrit.
type Conteneur struct {
	Nom    string // le nom du service (« caddy »), sans le préfixe du projet Compose
	Etat   string // running, exited, restarting, paused, created, dead
	Sante  string // healthy, unhealthy, starting, ou none s'il n'a pas de healthcheck
	Statut string // le texte de Docker : « Up 3 days », « Exited (2) 5 seconds ago »
}

// Niveau classe un conteneur : en marche et sain = OK ; arrêté ou malade = Erreur ; entre les deux = Attention.
func (c Conteneur) Niveau() Niveau {
	switch {
	case c.Etat == "running" && c.Sante == "unhealthy":
		return Erreur
	case c.Etat == "running" && c.Sante == "starting":
		return Attention
	case c.Etat == "running":
		return OK
	case c.Etat == "exited" || c.Etat == "dead":
		return Erreur
	default: // restarting, paused, created, ou un état inconnu : à surveiller
		return Attention
	}
}

// Cible : une cible de Prometheus (un service qu'il mesure), en marche ou tombée.
type Cible struct {
	Nom      string
	EnMarche bool
}

// Chiffre : un chiffre clé déjà mis en forme (« CPU », « 12 % »).
type Chiffre struct {
	Nom, Valeur string
}

// Alerte : une alerte en cours. Les règles du homelab n'ont pas de gravité : le sujet (le service ou le disque
// concerné) dit davantage.
type Alerte struct {
	Nom, Sujet string    // « ServiceTombe », « serveur-http »
	Depuis     time.Time // zéro si Prometheus ne le donne pas (règle sans « for »)
}

// Relance : une candidature à relancer aujourd'hui (seulement l'entreprise : rien d'autre ne sort de l'app).
type Relance struct {
	Entreprise string
	Date       time.Time
}

// Etat : tout ce que montre l'écran à un instant donné. Chaque panneau a son message d'erreur : si une source
// ne répond pas, son panneau le dit et les autres continuent.
type Etat struct {
	Conteneurs    []Conteneur
	ErrConteneurs string
	Cibles        []Cible
	Chiffres      []Chiffre
	ErrPrometheus string
	Alertes       []Alerte
	ErrAlertes    string
	Relances      []Relance
	ErrRelances   string
	MisAJour      time.Time // l'heure de la lecture
}

// Nettoyer retire les caractères de contrôle d'un texte venu de l'extérieur (Docker, une API) avant de
// l'afficher. Sécurité : un nom de conteneur qui contient « \x1b[2J » effacerait l'écran, ou pire, si on
// l'écrivait tel quel dans le terminal. Sans le caractère ESC, il ne reste que du texte inoffensif.
func Nettoyer(s string) string {
	// strings.Map applique la fonction à chaque caractère ; rendre -1 supprime le caractère.
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) { // C0 (dont ESC et les retours à la ligne), DEL et C1
			return -1
		}
		return r
	}, s)
}
