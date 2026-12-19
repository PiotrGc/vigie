// Tests du modèle Bubble Tea, sans terminal : on appelle Update et View à la main, comme le ferait la boucle de
// Bubble Tea, et on regarde ce qu'ils rendent.
package ui

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PiotrGc/vigie/internal/demo"
	"github.com/PiotrGc/vigie/internal/donnees"
	"github.com/PiotrGc/vigie/internal/theme"
)

// -maj réécrit les fichiers de référence : go test ./internal/ui -maj (puis relire le fichier avant de commiter).
var maj = flag.Bool("maj", false, "réécrire les fichiers de référence de testdata/")

// instant : une heure figée, pour que l'écran de démo soit toujours le même.
var instant = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

// modeleDemo rend un modèle qui a déjà reçu sa taille et une lecture de démo (10 s après le lancement : après
// la panne de serveur-http, pour que l'écran montre les trois couleurs d'état).
func modeleDemo(largeur, hauteur int) Modele {
	source := func(t time.Time) donnees.Etat { return demo.Etat(t, 10*time.Second) }
	var m tea.Model = Nouveau(true, theme.Sombre, source, time.Second)
	m, _ = m.Update(etatMsg(demo.Etat(instant, 10*time.Second)))
	m, _ = m.Update(tea.WindowSizeMsg{Width: largeur, Height: hauteur})
	return m.(Modele)
}

// quitte dit si la commande rendue par Update demande l'arrêt du programme. Une commande Bubble Tea est une
// fonction qui produit un message : tea.Quit produit un tea.QuitMsg.
func quitte(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestQuitterAvecQEtCtrlC(t *testing.T) {
	touches := map[string]tea.KeyPressMsg{
		"q":      {Code: 'q', Text: "q"},
		"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
	}
	for nom, touche := range touches {
		if _, cmd := modeleDemo(80, 24).Update(touche); !quitte(cmd) {
			t.Errorf("la touche %s devrait quitter", nom)
		}
	}
}

func TestUneAutreToucheNeQuittePas(t *testing.T) {
	if _, cmd := modeleDemo(80, 24).Update(tea.KeyPressMsg{Code: 'x', Text: "x"}); quitte(cmd) {
		t.Error("la touche x ne doit pas quitter")
	}
}

func TestRRelitLaSource(t *testing.T) {
	_, cmd := modeleDemo(80, 24).Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if cmd == nil {
		t.Fatal("r devrait lancer une lecture")
	}
	if _, ok := cmd().(etatMsg); !ok {
		t.Error("r devrait rendre un etatMsg")
	}
}

func TestTabFaitLeTourDesPanneaux(t *testing.T) {
	var m tea.Model = modeleDemo(120, 40)
	tab, majTab := tea.KeyPressMsg{Code: tea.KeyTab}, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	for _, attendu := range []int{1, 2, 3, 0} {
		m, _ = m.Update(tab)
		if f := m.(Modele).focus; f != attendu {
			t.Fatalf("après tab : panneau %d, attendu %d", f, attendu)
		}
	}
	for _, attendu := range []int{3, 2, 1, 0} {
		m, _ = m.Update(majTab)
		if f := m.(Modele).focus; f != attendu {
			t.Fatalf("après maj+tab : panneau %d, attendu %d", f, attendu)
		}
	}
}

// touche fabrique l'événement d'une touche spéciale (Entrée, Échap, flèches).
func touche(code rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code} }

func TestEntreeOuvreLeDetailEtEchapRevient(t *testing.T) {
	var m tea.Model = modeleDemo(80, 24)
	avant := m.(Modele).View().Content
	// En 80 × 24, le panneau des conteneurs n'a la place que pour 2 lignes : node-exporter n'y est pas.
	if strings.Contains(avant, "node-exporter") {
		t.Fatal("node-exporter ne devrait pas tenir dans la grille en 80 × 24")
	}
	m, _ = m.Update(touche(tea.KeyEnter))
	if c := m.(Modele).View().Content; !strings.Contains(c, "node-exporter") || !strings.Contains(c, "échap retour") {
		t.Error("le détail devrait montrer tous les conteneurs et la touche Échap")
	}
	m, _ = m.Update(touche(tea.KeyEscape))
	if m.(Modele).View().Content != avant {
		t.Error("Échap devrait ramener exactement à l'écran d'avant")
	}
}

func TestLeDetailDefileSansDepasser(t *testing.T) {
	var m tea.Model = modeleDemo(80, 24)
	e := demo.Etat(instant, 10*time.Second)
	e.Conteneurs = nil
	for i := range 40 {
		e.Conteneurs = append(e.Conteneurs, donnees.Conteneur{Nom: fmt.Sprintf("c%02d", i), Etat: "running", Statut: "Up"})
	}
	m, _ = m.Update(etatMsg(e))
	m, _ = m.Update(touche(tea.KeyEnter))
	for range 100 { // bien plus que nécessaire : le défilement doit s'arrêter sur la dernière ligne
		m, _ = m.Update(touche(tea.KeyDown))
	}
	c := m.(Modele).View().Content
	if !strings.Contains(c, "c39") || strings.Contains(c, "c00") {
		t.Error("en bas : c39 doit être visible, c00 caché")
	}
	if n := len(strings.Split(c, "\n")); n != 24 {
		t.Errorf("en bas : %d lignes, attendu 24", n)
	}
	// Le titre reste en haut : on défile les lignes, pas le panneau.
	if !strings.Contains(c, "Conteneurs · 40/40") {
		t.Error("le titre du panneau doit rester affiché")
	}
	// La dernière ligne visible est c39 : le décalage s'arrête au bon endroit, ni avant ni après.
	if m.(Modele).defile != 40-(24-5) {
		t.Errorf("décalage %d, attendu %d", m.(Modele).defile, 40-(24-5))
	}
	// Tab change de panneau : le décalage repart de zéro (sinon un panneau plus court s'afficherait vide).
	if mt, _ := m.Update(touche(tea.KeyTab)); mt.(Modele).defile != 0 {
		t.Error("tab devrait remettre le défilement à zéro")
	}
	for range 100 {
		m, _ = m.Update(touche(tea.KeyUp))
	}
	if c := m.(Modele).View().Content; !strings.Contains(c, "c00") {
		t.Error("en haut : c00 doit être visible")
	}
}

func TestLaGrilleTientDansLeTerminal(t *testing.T) {
	// 80 × 24 et 99 × 30 : les panneaux l'un sous l'autre ; 100, 120 et 200 : la grille 2 × 2 ; 60 × 20 : le minimum.
	for _, taille := range [][2]int{{60, 20}, {80, 24}, {99, 30}, {100, 30}, {120, 40}, {200, 60}, {101, 21}} {
		l, h := taille[0], taille[1]
		lignes := strings.Split(modeleDemo(l, h).View().Content, "\n")
		if len(lignes) != h {
			t.Errorf("%d × %d : %d lignes, attendu %d", l, h, len(lignes), h)
		}
		for k, ligne := range lignes {
			// ansi.StringWidth compte les cellules affichées, sans les codes de couleur.
			if w := ansi.StringWidth(ligne); w > l {
				t.Errorf("%d × %d : la ligne %d fait %d cellules", l, h, k+1, w)
			}
		}
	}
}

// Une erreur très longue (un message de Docker, par exemple) est coupée par « … » : sans la coupure, elle
// passerait à la ligne et pousserait le panneau plus bas que l'écran.
func TestUneLigneTropLongueEstCoupee(t *testing.T) {
	var m tea.Model = modeleDemo(80, 24)
	e := demo.Etat(instant, 10*time.Second)
	e.ErrConteneurs = strings.Repeat("docker ne répond pas ", 10)
	m, _ = m.Update(etatMsg(e))
	c := m.(Modele).View().Content
	if n := len(strings.Split(c, "\n")); n != 24 {
		t.Errorf("%d lignes, attendu 24", n)
	}
	if !strings.Contains(c, "…") {
		t.Error("la ligne trop longue devrait finir par « … »")
	}
}

func TestTerminalTropPetit(t *testing.T) {
	for _, taille := range [][2]int{{59, 24}, {80, 19}} {
		if c := modeleDemo(taille[0], taille[1]).View().Content; !strings.Contains(c, "trop petit") {
			t.Errorf("%d × %d : le message « trop petit » manque", taille[0], taille[1])
		}
	}
}

func TestAvantLaPremiereLecture(t *testing.T) {
	var m tea.Model = Nouveau(false, theme.Sombre, nil, time.Second)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	c := m.(Modele).View().Content
	if !strings.Contains(c, "lecture…") || strings.Contains(c, "Aucun conteneur") {
		t.Error("avant la première lecture, les panneaux doivent dire « lecture… » et rien d'autre")
	}
}

func TestLEcranEnPleinEcran(t *testing.T) {
	if !modeleDemo(80, 24).View().AltScreen {
		t.Error("vigie doit prendre tout l'écran (AltScreen), pour rendre le terminal propre en sortant")
	}
}

// L'écran de démo en 120 × 40, sans les couleurs, comparé au fichier de référence testdata/demo-120x40.golden.
// Si le dessin change exprès : go test ./internal/ui -maj, puis relire le fichier avant de commiter.
func TestEcranDeDemo(t *testing.T) {
	ecran := ansi.Strip(modeleDemo(120, 40).View().Content)
	const fichier = "testdata/demo-120x40.golden"
	if *maj {
		if err := os.WriteFile(fichier, []byte(ecran), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	attendu, err := os.ReadFile(fichier)
	if err != nil {
		t.Fatalf("%v (lancer une fois avec -maj pour le créer)", err)
	}
	if ecran != string(attendu) {
		t.Errorf("l'écran de démo a changé :\n%s", ecran)
	}
}
