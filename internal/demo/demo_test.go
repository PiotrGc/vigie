// Tests de la démo : elle est déterministe, et la panne de serveur-http arrive pile à PanneApres.
package demo

import (
	"reflect"
	"testing"
	"time"
)

var instant = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

func TestLaDemoEstDeterministe(t *testing.T) {
	// reflect.DeepEqual compare deux valeurs champ par champ, tranches comprises.
	if !reflect.DeepEqual(Etat(instant, 9*time.Second), Etat(instant, 9*time.Second)) {
		t.Error("la même heure et la même durée doivent donner le même état")
	}
}

func TestLaPanneArriveAPanneApres(t *testing.T) {
	avant := Etat(instant, PanneApres-time.Second)
	if len(avant.Alertes) != 0 {
		t.Errorf("avant la panne : %d alerte(s), attendu 0", len(avant.Alertes))
	}
	apres := Etat(instant, PanneApres)
	if len(apres.Alertes) != 1 || apres.Alertes[0].Nom != "ServiceTombe" {
		t.Fatalf("après la panne : alertes %+v, attendu ServiceTombe", apres.Alertes)
	}
	dernier := apres.Conteneurs[len(apres.Conteneurs)-1]
	if dernier.Nom != "serveur-http" || dernier.Etat != "exited" {
		t.Errorf("après la panne, serveur-http devrait être arrêté : %+v", dernier)
	}
	for _, c := range apres.Cibles {
		if c.Nom == "serveur-http" && c.EnMarche {
			t.Error("après la panne, la cible serveur-http devrait être tombée")
		}
	}
}
