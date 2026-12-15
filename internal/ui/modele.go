// Package ui : le modèle Bubble Tea de vigie, c'est-à-dire l'état de l'écran, la réaction aux touches et le rendu.
// Utilisé par : main.go, qui le donne à tea.NewProgram.
// V0.0 : il n'affiche que le titre. Il ne lit encore aucune donnée du homelab, et n'en modifiera jamais aucune.
package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/PiotrGc/vigie/internal/theme"
)

// Modele : tout l'état de l'écran. Bubble Tea suit l'architecture Elm : l'état n'est jamais modifié en place,
// Update rend un nouveau Modele, puis Bubble Tea appelle View pour le redessiner.
type Modele struct {
	demo             bool          // -demo : des données fictives, sans réseau ni Docker
	largeur, hauteur int           // la taille du terminal, en cellules ; 0 tant que Bubble Tea ne l'a pas donnée
	p                theme.Palette // les couleurs, toutes prises dans le thème
}

// Nouveau rend le modèle de départ. demo : vrai pour afficher des données fictives.
func Nouveau(demo bool) Modele {
	return Modele{demo: demo, p: theme.Sombre}
}

// Init : la commande lancée au démarrage. Aucune en V0.0 (plus tard : la première lecture des données).
func (m Modele) Init() tea.Cmd { return nil }

// Update reçoit chaque événement (touche, taille du terminal…) et rend le nouvel état, plus une commande
// éventuelle à exécuter (tea.Quit pour arrêter). Le récepteur est une valeur, pas un pointeur : on modifie
// une copie, ce qui garantit qu'on n'abîme jamais l'état d'avant.
func (m Modele) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// « switch msg := msg.(type) » : un switch sur le type réel du message (un tea.Msg peut être n'importe quoi).
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Envoyé au démarrage puis à chaque redimensionnement du terminal.
		m.largeur, m.hauteur = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// String() rend la touche sous forme lisible : « q », « ctrl+c », « tab »…
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View dessine l'écran à partir de l'état. Elle ne modifie rien : même état, même écran.
func (m Modele) View() tea.View {
	// lipgloss.Color transforme « #9090D5 » en couleur ; Lip Gloss l'adapte ensuite à ce que le terminal sait
	// afficher (16, 256 ou 16 millions de couleurs).
	titre := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(m.p.Accent)).Render("vigie")
	mode := "homelab"
	if m.demo {
		mode = "démo"
	}
	sousTitre := lipgloss.NewStyle().Foreground(lipgloss.Color(m.p.TexteSecondaire)).
		Render("le homelab d'un coup d'œil · " + mode + " · q pour quitter")
	contenu := lipgloss.JoinVertical(lipgloss.Center, titre, "", sousTitre)

	// Place centre le bloc dans tout le terminal, une fois sa taille connue.
	if m.largeur > 0 && m.hauteur > 0 {
		contenu = lipgloss.Place(m.largeur, m.hauteur, lipgloss.Center, lipgloss.Center, contenu)
	}

	v := tea.NewView(contenu)
	// AltScreen : vigie s'affiche sur un écran à part, comme vim ou htop. En quittant, le terminal retrouve
	// exactement ce qu'il montrait avant.
	v.AltScreen = true
	// Le fond de tout le terminal prend la couleur du thème, pas seulement les cellules où il y a du texte.
	v.BackgroundColor = lipgloss.Color(m.p.Fond)
	return v
}
