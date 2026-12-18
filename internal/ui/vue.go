// Le dessin de l'écran : l'en-tête, la grille de 4 panneaux et la barre des touches.
// Utilisé par : View, dans modele.go.
// Ne fait que transformer l'état en texte coloré : aucune lecture, aucun calcul sur les données.
package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PiotrGc/vigie/internal/donnees"
)

// En dessous de 60 × 20 cellules, les panneaux n'ont plus la place d'afficher une ligne utile.
const (
	largeurMin, hauteurMin = 60, 20
	largeurGrille          = 100 // à partir d'ici, 2 × 2 panneaux ; en dessous, les 4 l'un sous l'autre
)

// rendu dessine tout l'écran à la taille du terminal.
func (m Modele) rendu() string {
	if m.largeur < largeurMin || m.hauteur < hauteurMin {
		msg := m.style(m.p.TexteSecondaire).Render(fmt.Sprintf("Terminal trop petit : %d × %d au minimum", largeurMin, hauteurMin))
		return lipgloss.Place(m.largeur, m.hauteur, lipgloss.Center, lipgloss.Center, msg)
	}

	// Une ligne d'en-tête, une ligne de touches, la grille prend tout le reste.
	h := m.hauteur - 2
	var grille string
	switch {
	case m.detail:
		// Le détail : le panneau actif seul, sur toute la place, à partir de la ligne défilée.
		grille = m.panneau(m.focus, m.largeur, h, m.defile)
	case m.largeur >= largeurGrille:
		l1, h1 := m.largeur/2, h/2
		l2, h2 := m.largeur-l1, h-h1 // le reste des divisions va à droite et en bas : rien ne dépasse
		grille = lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.JoinHorizontal(lipgloss.Top, m.panneau(0, l1, h1, 0), m.panneau(1, l2, h1, 0)),
			lipgloss.JoinHorizontal(lipgloss.Top, m.panneau(2, l1, h2, 0), m.panneau(3, l2, h2, 0)),
		)
	default:
		var p []string
		for i := range nbPanneaux {
			hi := h / nbPanneaux
			if i == nbPanneaux-1 {
				hi = h - hi*(nbPanneaux-1)
			}
			p = append(p, m.panneau(i, m.largeur, hi, 0))
		}
		grille = lipgloss.JoinVertical(lipgloss.Left, p...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, m.entete(), grille, m.pied())
}

// style rend un style Lip Gloss avec la couleur de texte donnée (« #RRGGBB » du thème).
func (m Modele) style(couleur string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(couleur))
}

// entete : « vigie · démo · mis à jour à 10:00:00 ».
func (m Modele) entete() string {
	mode := "homelab"
	if m.demo {
		mode = "démo"
	}
	quand := "lecture…"
	if m.charge {
		quand = "mis à jour à " + m.etat.MisAJour.Format("15:04:05")
	}
	ligne := m.style(m.p.Accent).Bold(true).Render("vigie") + m.style(m.p.TexteSecondaire).Render(" · "+mode+" · "+quand)
	return ansi.Truncate(ligne, m.largeur, "…")
}

// pied : la barre des touches, différente en détail.
func (m Modele) pied() string {
	touches := "tab panneau suivant · entrée détail · r rafraîchir · q quitter"
	if m.detail {
		touches = "↑ ↓ défiler · échap retour · q quitter"
	}
	return ansi.Truncate(m.style(m.p.TexteSecondaire).Render(touches), m.largeur, "…")
}

// panneau dessine le panneau i dans un cadre de largeur × hauteur cellules exactement, à partir de sa ligne debut
// (0 dans la grille ; le défilement en détail). Le cadre du panneau actif prend la couleur d'accent : c'est la
// seule chose qui ressort à l'écran.
func (m Modele) panneau(i, largeur, hauteur, debut int) string {
	titre, lignes := m.contenu(i)
	lignes = lignes[min(debut, len(lignes)):]
	couleurCadre, couleurTitre := m.p.Filet, m.p.Texte
	if i == m.focus {
		couleurCadre, couleurTitre = m.p.Accent, m.p.Accent
	}
	lignes = append([]string{m.style(couleurTitre).Bold(true).Render(titre)}, lignes...)

	// Le cadre prend 2 lignes (haut et bas) et 4 colonnes (2 bords + 1 espace de chaque côté).
	if max := hauteur - 2; len(lignes) > max {
		lignes = lignes[:max]
	}
	for k, l := range lignes {
		// ansi.Truncate coupe à la largeur affichée, en ignorant les codes de couleur : une ligne trop longue
		// finit par « … » au lieu de passer à la ligne et de pousser tout le panneau vers le bas.
		lignes[k] = ansi.Truncate(l, largeur-4, "…")
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(couleurCadre)).
		Padding(0, 1).Width(largeur).Height(hauteur). // en v2, Width et Height comptent le cadre et la marge
		Render(strings.Join(lignes, "\n"))
}

// contenu rend le titre et les lignes du panneau i.
func (m Modele) contenu(i int) (string, []string) {
	e := m.etat
	var titre, erreur string
	var lignes []string
	switch i {
	case 0:
		titre, erreur = fmt.Sprintf("Conteneurs · %d/%d", compter(e.Conteneurs, func(c donnees.Conteneur) bool { return c.Niveau() == donnees.OK }), len(e.Conteneurs)), e.ErrConteneurs
		for _, c := range e.Conteneurs {
			lignes = append(lignes, m.puce(c.Niveau())+" "+m.style(m.p.Texte).Render(fmt.Sprintf("%-14s", c.Nom))+" "+m.style(m.p.TexteSecondaire).Render(c.Statut))
		}
		if len(e.Conteneurs) == 0 && erreur == "" {
			lignes = append(lignes, m.style(m.p.Attention).Render("Aucun conteneur du homelab"))
		}
	case 1:
		titre, erreur = fmt.Sprintf("Cibles et chiffres · %d/%d", compter(e.Cibles, func(c donnees.Cible) bool { return c.EnMarche }), len(e.Cibles)), e.ErrPrometheus
		for _, c := range e.Chiffres {
			lignes = append(lignes, m.style(m.p.TexteSecondaire).Render(fmt.Sprintf("%-14s", c.Nom))+" "+m.style(m.p.Texte).Render(c.Valeur))
		}
		if len(e.Chiffres) > 0 && len(e.Cibles) > 0 {
			lignes = append(lignes, "")
		}
		for _, c := range e.Cibles {
			n, texte := donnees.OK, c.Nom
			if !c.EnMarche {
				n, texte = donnees.Erreur, c.Nom+" · tombée"
			}
			lignes = append(lignes, m.puce(n)+" "+m.style(m.p.Texte).Render(texte))
		}
	case 2:
		titre, erreur = fmt.Sprintf("Alertes · %d", len(e.Alertes)), e.ErrAlertes
		for _, a := range e.Alertes {
			// Toutes en orange : une alerte dit « regarde ça ». Le rouge reste au conteneur ou à la cible tombés.
			details := ""
			if a.Sujet != "" {
				details += " · " + a.Sujet
			}
			if !a.Depuis.IsZero() {
				details += " · depuis " + duree(e.MisAJour.Sub(a.Depuis))
			}
			lignes = append(lignes, m.style(m.p.Attention).Render("▲ "+a.Nom)+m.style(m.p.TexteSecondaire).Render(details))
		}
		if len(e.Alertes) == 0 && erreur == "" {
			lignes = append(lignes, m.style(m.p.OK).Render("Aucune alerte en cours"))
		}
	default:
		titre, erreur = fmt.Sprintf("Relances du jour · %d", len(e.Relances)), e.ErrRelances
		for _, r := range e.Relances {
			lignes = append(lignes, m.style(m.p.TexteSecondaire).Render("◆ ")+m.style(m.p.Texte).Render(r.Entreprise))
		}
		if len(e.Relances) == 0 && erreur == "" {
			lignes = append(lignes, m.style(m.p.TexteSecondaire).Render("Aucune relance aujourd'hui"))
		}
	}
	switch {
	case !m.charge:
		lignes = []string{m.style(m.p.TexteSecondaire).Render("lecture…")}
	case erreur != "":
		lignes = append([]string{m.style(m.p.Attention).Render("⚠ " + erreur)}, lignes...)
	}
	return titre, lignes
}

// couleur rend la couleur du thème qui correspond à un niveau.
func (m Modele) couleur(n donnees.Niveau) string {
	switch n {
	case donnees.OK:
		return m.p.OK
	case donnees.Attention:
		return m.p.Attention
	default:
		return m.p.Erreur
	}
}

// puce : un rond coloré selon le niveau.
func (m Modele) puce(n donnees.Niveau) string { return m.style(m.couleur(n)).Render("●") }

// compter rend le nombre d'éléments de la liste pour lesquels ok est vrai. [T any] : une fonction générique,
// écrite une fois pour les conteneurs et pour les cibles.
func compter[T any](liste []T, ok func(T) bool) int {
	n := 0
	for _, x := range liste {
		if ok(x) {
			n++
		}
	}
	return n
}

// duree écrit une durée courte : « 40 s », « 12 min », « 3 h ».
func duree(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	default:
		return fmt.Sprintf("%d h", int(d.Hours()))
	}
}
