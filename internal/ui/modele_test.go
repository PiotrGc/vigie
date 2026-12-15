// Tests du modèle Bubble Tea, sans terminal : on appelle Update et View à la main, comme le ferait
// la boucle de Bubble Tea, et on regarde ce qu'ils rendent.
package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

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
		_, cmd := Nouveau(true).Update(touche)
		if !quitte(cmd) {
			t.Errorf("la touche %s devrait quitter", nom)
		}
	}
}

func TestUneAutreToucheNeQuittePas(t *testing.T) {
	_, cmd := Nouveau(true).Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if quitte(cmd) {
		t.Error("la touche x ne doit pas quitter")
	}
}

func TestLaTailleDuTerminalEstRetenue(t *testing.T) {
	m, _ := Nouveau(true).Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if mm := m.(Modele); mm.largeur != 120 || mm.hauteur != 40 {
		t.Errorf("taille retenue %dx%d, attendu 120x40", mm.largeur, mm.hauteur)
	}
}

func TestLEcranMontreLeTitreEnPleinEcran(t *testing.T) {
	m, _ := Nouveau(true).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	v := m.View()
	if !strings.Contains(v.Content, "vigie") || !strings.Contains(v.Content, "démo") {
		t.Errorf("le titre ou la mention démo manque : %q", v.Content)
	}
	if !v.AltScreen {
		t.Error("vigie doit prendre tout l'écran (AltScreen), pour rendre le terminal propre en sortant")
	}
}
