// Package theme rassemble les couleurs de vigie (les « tokens » de la direction artistique) et le calcul du
// contraste WCAG qui prouve qu'elles restent lisibles.
// Utilisé par : internal/ui, dont toutes les vues prennent leurs couleurs ici, jamais en dur.
// Ne dessine rien : il rend des codes couleur et des nombres.
package theme

import (
	"fmt"
	"math"
	"strconv"
)

// SeuilTexte : le contraste minimal d'un texte normal sur son fond, niveau AA du WCAG 2.x (4,5:1).
// Source : https://www.w3.org/TR/WCAG21/#contrast-minimum
const SeuilTexte = 4.5

// Palette : un thème complet, chaque couleur écrite « #RRGGBB ». Changer de thème = changer de Palette.
type Palette struct {
	Fond, Carte, Filet             string // 60 % et 30 % de la règle 60-30-10 ; Filet est décoratif
	Texte, TexteSecondaire, Accent string // Accent : le 10 %, seulement sur ce qui est actif
	OK, Attention, Erreur          string // les états (en marche, à surveiller, tombé), désaturés
}

// Sombre : le thème par défaut, celui de la DA de Piotr. Fonds gris neutres (comme le thème sombre de Material),
// Bleu Nuit éclairci #9090D5 en seul accent (#272757 serait presque invisible sur un fond noir).
// Les trois couleurs d'état sont désaturées : pas de vert ni de rouge vifs.
var Sombre = Palette{
	Fond: "#121212", Carte: "#1E1E1E", Filet: "#2A2A2A",
	Texte: "#EDEDED", TexteSecondaire: "#A0A0A0", Accent: "#9090D5",
	OK: "#8FBF9A", Attention: "#D9B26F", Erreur: "#E08A8A",
}

// Clair : le mode clair de la DA. Fond blanc légèrement froid, Bleu Nuit #272757 en accent (lisible sur fond clair,
// 13:1), textes en gris bleutés. Les couleurs d'état sont plus foncées qu'en sombre, pour garder 4,5:1 sur le clair.
var Clair = Palette{
	Fond: "#F7F8FC", Carte: "#ECEEF5", Filet: "#DCDFEA",
	Texte: "#1A1A2E", TexteSecondaire: "#5A5A6E", Accent: "#272757",
	OK: "#2F6B45", Attention: "#8A5A12", Erreur: "#A8323A",
}

// Choisir rend la palette demandée par l'option -theme : « sombre », « clair », ou « auto », qui suit le fond du
// terminal. fondSombre n'est appelée qu'en « auto » : elle interroge le terminal, ce qui prend un instant.
// Erreur pour tout autre nom.
func Choisir(nom string, fondSombre func() bool) (Palette, error) {
	switch nom {
	case "sombre":
		return Sombre, nil
	case "clair":
		return Clair, nil
	case "auto":
		if fondSombre() {
			return Sombre, nil
		}
		return Clair, nil
	}
	return Palette{}, fmt.Errorf("thème %q inconnu : sombre, clair ou auto", nom)
}

// Contraste rend le rapport de contraste WCAG 2.x entre deux couleurs « #RRGGBB » : de 1 (identiques) à 21
// (noir sur blanc). L'ordre des deux couleurs ne compte pas.
// Erreur si une couleur n'est pas écrite « # » suivi de 6 chiffres hexadécimaux.
func Contraste(a, b string) (float64, error) {
	la, err := luminance(a)
	if err != nil {
		return 0, err
	}
	lb, err := luminance(b)
	if err != nil {
		return 0, err
	}
	// La formule du WCAG : (la plus claire + 0,05) / (la plus sombre + 0,05). Le 0,05 représente la lumière
	// ambiante qui se reflète sur l'écran ; il évite aussi la division par zéro pour le noir.
	clair, sombre := math.Max(la, lb), math.Min(la, lb)
	return (clair + 0.05) / (sombre + 0.05), nil
}

// luminance rend la luminance relative d'une couleur « #RRGGBB », de 0 (noir) à 1 (blanc), selon le WCAG.
func luminance(hex string) (float64, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, fmt.Errorf("couleur %q : attendu #RRGGBB", hex)
	}
	// ParseUint en base 16 lit les 6 chiffres d'un coup (« 9090D5 » → 0x9090D5) et refuse tout ce qui
	// n'est pas hexadécimal (« GGGGGG »). bitSize 32 : la valeur tient sur 24 bits.
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return 0, fmt.Errorf("couleur %q : attendu #RRGGBB", hex)
	}
	// Décalages de bits : rouge = bits 16 à 23, vert = 8 à 15, bleu = 0 à 7.
	r, g, b := float64(v>>16&0xFF), float64(v>>8&0xFF), float64(v&0xFF)
	// Les coefficients viennent de la sensibilité de l'œil : il voit surtout le vert, très peu le bleu.
	return 0.2126*lineaire(r) + 0.7152*lineaire(g) + 0.0722*lineaire(b), nil
}

// lineaire convertit une composante sRGB (0 à 255) en intensité lumineuse réelle (0 à 1). Les écrans codent
// les couleurs avec une « courbe gamma » : 128 n'est pas deux fois moins lumineux que 255. Les seuils 0,04045,
// 12,92 et 2,4 sont ceux de la norme sRGB, repris tels quels par le WCAG.
func lineaire(c float64) float64 {
	c /= 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
