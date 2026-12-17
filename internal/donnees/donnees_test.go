// Tests des règles de couleur des conteneurs et du nettoyage des textes venus de l'extérieur.
package donnees

import "testing"

func TestNiveauDesConteneurs(t *testing.T) {
	cas := []struct {
		etat, sante string
		attendu     Niveau
	}{
		{"running", "healthy", OK},
		{"running", "none", OK}, // pas de healthcheck : en marche suffit
		{"running", "starting", Attention},
		{"running", "unhealthy", Erreur},
		{"restarting", "none", Attention},
		{"paused", "none", Attention},
		{"exited", "none", Erreur},
		{"dead", "none", Erreur},
		{"bizarre", "none", Attention}, // un état inconnu n'est jamais affiché en vert
	}
	for _, c := range cas {
		if n := (Conteneur{Etat: c.etat, Sante: c.sante}).Niveau(); n != c.attendu {
			t.Errorf("%s/%s : niveau %d, attendu %d", c.etat, c.sante, n, c.attendu)
		}
	}
}

func TestNettoyerRetireLesSequencesDuTerminal(t *testing.T) {
	cas := map[string]string{
		"caddy":                "caddy",
		"\x1b[2Jefface":        "[2Jefface", // sans ESC, la séquence n'est plus qu'un texte
		"a\nb\tc\x7fd\u009be":  "abcde",     // retour à la ligne, tabulation, DEL et un caractère C1
		"Société Exemple":      "Société Exemple",
		"\x1b]0;titre\x07fini": "]0;titrefini", // la séquence qui change le titre de la fenêtre
	}
	for entree, attendu := range cas {
		if s := Nettoyer(entree); s != attendu {
			t.Errorf("Nettoyer(%q) = %q, attendu %q", entree, s, attendu)
		}
	}
}
