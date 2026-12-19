// Tests du thème : le calcul du contraste WCAG est juste, et chaque couleur de texte du thème sombre
// reste lisible sur les fonds où elle s'affiche (4,5:1 au moins, le seuil AA pour du texte normal).
package theme

import (
	"math"
	"testing"
)

// proche dit si deux rapports de contraste sont égaux à la précision près (les calculs flottants ne tombent pas juste).
func proche(a, b, precision float64) bool { return math.Abs(a-b) <= precision }

func TestContrasteCasConnus(t *testing.T) {
	cas := []struct {
		a, b      string
		attendu   float64
		precision float64
	}{
		{"#000000", "#FFFFFF", 21, 0.01}, // le maximum possible
		{"#FFFFFF", "#000000", 21, 0.01}, // l'ordre des couleurs ne compte pas
		{"#1E1E1E", "#1E1E1E", 1, 0.001}, // une couleur sur elle-même : le minimum
		{"#9090D5", "#121212", 6.4, 0.1}, // la valeur mesurée dans la DA de Piotr
		{"#ededed", "#121212", 16, 0.5},  // minuscules acceptées ; « texte 16:1 » dans la DA
	}
	for _, c := range cas {
		r, err := Contraste(c.a, c.b)
		if err != nil {
			t.Fatalf("Contraste(%s, %s) : erreur inattendue %v", c.a, c.b, err)
		}
		if !proche(r, c.attendu, c.precision) {
			t.Errorf("Contraste(%s, %s) = %.3f, attendu %.2f", c.a, c.b, r, c.attendu)
		}
	}
}

func TestContrasteRefuseLesCouleursMalEcrites(t *testing.T) {
	for _, mauvaise := range []string{"", "123456", "#12345", "#1234567", "#GGGGGG", "rouge"} {
		if _, err := Contraste(mauvaise, "#000000"); err == nil {
			t.Errorf("Contraste(%q) aurait dû être refusé", mauvaise)
		}
	}
}

func TestLesDeuxThemesSontLisibles(t *testing.T) {
	for nom, p := range map[string]Palette{"sombre": Sombre, "clair": Clair} {
		textes := map[string]string{
			"Texte": p.Texte, "TexteSecondaire": p.TexteSecondaire, "Accent": p.Accent,
			"OK": p.OK, "Attention": p.Attention, "Erreur": p.Erreur,
		}
		fonds := map[string]string{"Fond": p.Fond, "Carte": p.Carte}
		for nt, texte := range textes {
			for nf, fond := range fonds {
				r, err := Contraste(texte, fond)
				if err != nil {
					t.Fatalf("%s, %s sur %s : %v", nom, nt, nf, err)
				}
				if r < SeuilTexte {
					t.Errorf("%s, %s (%s) sur %s (%s) : %.2f:1, il faut %.1f:1", nom, nt, texte, nf, fond, r, SeuilTexte)
				}
			}
		}
	}
}

func TestChoisirLeTheme(t *testing.T) {
	interroge := false
	sombre := func() bool { interroge = true; return true }
	clair := func() bool { return false }
	if p, _ := Choisir("clair", sombre); p != Clair || interroge {
		t.Error("« clair » doit rendre Clair, sans interroger le terminal")
	}
	if p, _ := Choisir("sombre", clair); p != Sombre {
		t.Error("« sombre » doit rendre Sombre, même sur un fond clair")
	}
	if p, _ := Choisir("auto", clair); p != Clair {
		t.Error("« auto » sur un fond clair doit rendre Clair")
	}
	if p, _ := Choisir("auto", sombre); p != Sombre {
		t.Error("« auto » sur un fond sombre doit rendre Sombre")
	}
	if _, err := Choisir("rose", clair); err == nil {
		t.Error("un thème inconnu doit être refusé")
	}
}

// Le seuil lui-même est vérifié : sans ce test, une mutation « SeuilTexte = 3 » passerait inaperçue,
// puisque toutes les couleurs actuelles dépassent largement 4,5.
func TestSeuilTexteEstCeluiDuWCAG(t *testing.T) {
	if SeuilTexte != 4.5 {
		t.Errorf("SeuilTexte = %v, le WCAG AA demande 4.5 pour du texte normal", SeuilTexte)
	}
}
