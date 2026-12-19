// Package ui : le modèle Bubble Tea de vigie, c'est-à-dire l'état de l'écran, la réaction aux touches et le
// rafraîchissement. Le dessin de l'écran est dans vue.go.
// Utilisé par : main.go, qui lui donne une Source (la démo ou le vrai homelab) puis le passe à tea.NewProgram.
// Ne lit rien lui-même : il appelle la Source, et ne modifie jamais rien sur le homelab.
package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/PiotrGc/vigie/internal/donnees"
	"github.com/PiotrGc/vigie/internal/theme"
)

// Source : une fonction qui lit tout l'état du homelab à l'heure donnée. Elle peut être lente (réseau, Docker) :
// Bubble Tea l'appelle dans une commande, donc en arrière-plan, et l'écran ne se fige jamais pendant la lecture.
type Source func(maintenant time.Time) donnees.Etat

// Les messages propres à vigie. Un type à part pour chacun : Update les reconnaît par leur type.
type (
	etatMsg donnees.Etat // une lecture vient de se terminer
	tickMsg time.Time    // c'est l'heure de relire
)

// nbPanneaux : conteneurs, cibles et chiffres, alertes, relances.
const nbPanneaux = 4

// Modele : tout l'état de l'écran. Bubble Tea suit l'architecture Elm : l'état n'est jamais modifié en place,
// Update rend un nouveau Modele, puis Bubble Tea appelle View pour le redessiner.
type Modele struct {
	demo             bool          // -demo : des données fictives, sans réseau ni Docker
	source           Source        // d'où viennent les données
	intervalle       time.Duration // le temps entre deux lectures
	etat             donnees.Etat  // la dernière lecture
	charge           bool          // faux tant que la première lecture n'est pas arrivée
	focus            int           // le panneau actif, de 0 à nbPanneaux-1
	detail           bool          // vrai : le panneau actif prend tout l'écran (Entrée), Échap pour revenir
	defile           int           // en détail : le nombre de lignes cachées en haut (↑ ↓ pour défiler)
	largeur, hauteur int           // la taille du terminal, en cellules ; 0 tant que Bubble Tea ne l'a pas donnée
	p                theme.Palette // les couleurs, toutes prises dans le thème
}

// Nouveau rend le modèle de départ : demo pour la mention à l'écran, p pour les couleurs (theme.Choisir), source
// pour les données, intervalle entre deux lectures.
func Nouveau(demo bool, p theme.Palette, source Source, intervalle time.Duration) Modele {
	return Modele{demo: demo, source: source, intervalle: intervalle, p: p}
}

// lire rend la commande qui appelle la Source. Une commande est une fonction que Bubble Tea lance dans une
// goroutine (un fil d'exécution à part) ; ce qu'elle rend revient dans Update comme un message.
func (m Modele) lire() tea.Cmd {
	source := m.source
	return func() tea.Msg { return etatMsg(source(time.Now())) }
}

// tic rend la commande qui envoie un tickMsg dans un intervalle.
func (m Modele) tic() tea.Cmd {
	return tea.Tick(m.intervalle, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Init lance la première lecture tout de suite, et le premier tic. tea.Batch lance plusieurs commandes à la fois.
func (m Modele) Init() tea.Cmd { return tea.Batch(m.lire(), m.tic()) }

// Update reçoit chaque événement et rend le nouvel état, plus une commande éventuelle. Le récepteur est une
// valeur, pas un pointeur : on modifie une copie, ce qui garantit qu'on n'abîme jamais l'état d'avant.
func (m Modele) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// « switch msg := msg.(type) » : un switch sur le type réel du message.
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.largeur, m.hauteur = msg.Width, msg.Height
	case etatMsg:
		m.etat, m.charge = donnees.Etat(msg), true
	case tickMsg:
		// Le prochain tic part d'ici, et seulement d'ici : une seule chaîne de tics, même si on appuie sur r.
		return m, tea.Batch(m.lire(), m.tic())
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.focus, m.defile = (m.focus+1)%nbPanneaux, 0
		case "shift+tab":
			// + nbPanneaux avant le modulo : en Go, -1 % 4 vaut -1, pas 3.
			m.focus, m.defile = (m.focus+nbPanneaux-1)%nbPanneaux, 0
		case "r":
			return m, m.lire()
		case "enter":
			m.detail, m.defile = !m.detail, 0
		case "esc":
			m.detail, m.defile = false, 0
		case "down", "j":
			if m.detail {
				m.defile = min(m.defile+1, m.defileMax())
			}
		case "up", "k":
			if m.detail {
				m.defile = max(m.defile-1, 0)
			}
		}
	}
	return m, nil
}

// defileMax : le plus grand décalage utile en détail, pour que la dernière ligne reste en bas de l'écran.
// Place pour les lignes : la hauteur, moins l'en-tête et la barre des touches (2), le cadre (2) et le titre (1).
func (m Modele) defileMax() int {
	_, lignes := m.contenu(m.focus)
	return max(len(lignes)-(m.hauteur-5), 0)
}

// View rend l'écran dessiné par vue.go, en plein écran et sur le fond du thème.
func (m Modele) View() tea.View {
	v := tea.NewView(m.rendu())
	// AltScreen : vigie s'affiche sur un écran à part, comme vim ou htop. En quittant, le terminal retrouve
	// exactement ce qu'il montrait avant.
	v.AltScreen = true
	// Le fond de tout le terminal prend la couleur du thème, pas seulement les cellules où il y a du texte.
	v.BackgroundColor = lipgloss.Color(m.p.Fond)
	return v
}
