// Tests du client Grafana contre un faux Grafana (httptest), de la lecture du jeton et de la vérification de
// l'adresse. Le jeton utilisé ici est factice.
package grafana

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const jetonDeTest = "glsa_jeton-factice-pour-les-tests"

// fauxGrafana répond comme le proxy de Grafana devant Prometheus, mais seulement au bon chemin et au bon jeton.
// reponses : la réponse JSON pour chaque requête PromQL ; une requête absente rend un vecteur vide.
func fauxGrafana(t *testing.T, reponses map[string]string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+jetonDeTest {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/grafana/api/datasources/proxy/uid/prometheus/api/v1/query" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		corps, ok := reponses[r.URL.Query().Get("query")]
		if !ok {
			corps = `{"status":"success","data":{"resultType":"vector","result":[]}}`
		}
		fmt.Fprint(w, corps) // nosemgrep: go.lang.security.audit.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter -- faux serveur httptest, corps constant
	}))
	t.Cleanup(s.Close)
	return s
}

// vecteur fabrique une réponse « vector » de Prometheus à une ligne.
func vecteur(valeur string) string {
	return `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1765792800.0,"` + valeur + `"]}]}}`
}

func client(s *httptest.Server, jeton string) Client {
	return Client{Base: s.URL + "/grafana", Jeton: jeton, HTTP: &http.Client{Timeout: 300 * time.Millisecond}}
}

func TestLire(t *testing.T) {
	s := fauxGrafana(t, map[string]string{
		"up": `{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"job":"serveur-http"},"value":[1,"0"]},
			{"metric":{"job":"caddy"},"value":[1,"1"]},
			{"metric":{"job":"\u001b[2Jkv-go"},"value":[1,"1"]}]}}`,
		chiffres[0].promql: vecteur("12.4"),
		chiffres[3].promql: vecteur("3.24"),
		// Mémoire : deux lignes au lieu d'une, donc « ? » ; disque : absent, donc vecteur vide, donc « ? ».
		chiffres[1].promql: `{"status":"success","data":{"resultType":"vector","result":[{"metric":{"a":"1"},"value":[1,"1"]},{"metric":{"a":"2"},"value":[1,"2"]}]}}`,
	})
	cibles, cs, err := client(s, jetonDeTest).Lire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Triées par nom, nettoyées (plus de caractère ESC devant kv-go), et serveur-http tombée.
	if got := fmt.Sprint(cibles); got != "[{[2Jkv-go true} {caddy true} {serveur-http false}]" {
		t.Errorf("cibles %s", got)
	}
	if got := fmt.Sprint(cs); got != "[{CPU 12 %} {Mémoire ?} {Disque /home ?} {Requêtes HTTP 3,2 /s}]" {
		t.Errorf("chiffres %s", got)
	}
}

func TestLireAlertes(t *testing.T) {
	s := fauxGrafana(t, map[string]string{
		`ALERTS{alertstate="firing"}`: `{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"alertname":"ServiceTombe","alertstate":"firing","job":"serveur-http"},"value":[1,"1"]},
			{"metric":{"alertname":"RelanceCandidature","alertstate":"firing"},"value":[1,"1"]},
			{"metric":{"alertname":"DisquePresquePlein","alertstate":"firing","mountpoint":"/home","instance":"node-exporter:9100"},"value":[1,"1"]},
			{"metric":{"alertname":"ServiceTombe","alertstate":"firing","job":"kv-go\u001b[2J"},"value":[1,"1"]}]}}`,
		// Seules les deux alertes avec « for: » ont une heure de début ; celle de kv-go n'en a pas ici.
		"ALERTS_FOR_STATE": `{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"alertname":"ServiceTombe","job":"serveur-http"},"value":[1,"1765792680"]},
			{"metric":{"alertname":"DisquePresquePlein","mountpoint":"/home","instance":"node-exporter:9100"},"value":[1,"1765792200"]}]}}`,
	})
	as, err := client(s, jetonDeTest).LireAlertes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	attendu := []string{
		"DisquePresquePlein|/home|1765792200",
		"RelanceCandidature||0",
		"ServiceTombe|kv-go[2J|0",
		"ServiceTombe|serveur-http|1765792680",
	}
	if len(as) != len(attendu) {
		t.Fatalf("%d alertes, attendu %d : %+v", len(as), len(attendu), as)
	}
	for i, a := range as {
		debut := int64(0)
		if !a.Depuis.IsZero() {
			debut = a.Depuis.Unix()
		}
		if got := fmt.Sprintf("%s|%s|%d", a.Nom, a.Sujet, debut); got != attendu[i] {
			t.Errorf("alerte %d : %s, attendu %s", i, got, attendu[i])
		}
	}
}

func TestLireAlertesSansHeuresDeDebut(t *testing.T) {
	// ALERTS_FOR_STATE en erreur : les alertes s'affichent quand même, sans « depuis ».
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("query") == "ALERTS_FOR_STATE" {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{"alertname":"ServiceTombe","job":"caddy"},"value":[1,"1"]}]}}`)
	}))
	defer s.Close()
	as, err := client(s, jetonDeTest).LireAlertes(context.Background())
	if err != nil || len(as) != 1 || !as[0].Depuis.IsZero() {
		t.Errorf("alertes %+v, erreur %v", as, err)
	}
}

// Chaque cas d'erreur rend une erreur claire, et le jeton n'apparaît dans aucun message.
func TestLesErreursNeMontrentJamaisLeJeton(t *testing.T) {
	enorme := `{"status":"success","data":{"resultType":"vector","result":[]},"x":"` + strings.Repeat("a", 1<<20) + `"}`
	cas := map[string]struct {
		code    int
		corps   string
		lent    bool
		attendu string
	}{
		"500":       {500, ``, false, "répondu 500"},
		"403":       {403, ``, false, "pas le droit"},
		"json":      {200, `pas du json`, false, "illisible"},
		"erreur":    {200, `{"status":"error","error":"parse error: unexpected \u001b[2J` + strings.Repeat("x", 200) + `"}`, false, "parse error"},
		"matrice":   {200, `{"status":"success","data":{"resultType":"matrix","result":[]}}`, false, "inattendu"},
		"valeur":    {200, `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,2]}]}}`, false, "valeur illisible"},
		"énorme":    {200, enorme, false, "trop grosse"},
		"trop lent": {200, vecteur("1"), true, "injoignable"},
	}
	for nom, c := range cas {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.lent {
				time.Sleep(time.Second)
			}
			w.WriteHeader(c.code)
			fmt.Fprint(w, c.corps) // nosemgrep: go.lang.security.audit.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter -- faux serveur httptest, corps constant
		}))
		_, err := client(s, jetonDeTest).Requete(context.Background(), "up")
		s.Close()
		switch {
		case err == nil || !strings.Contains(err.Error(), c.attendu):
			t.Errorf("%s : erreur %v, attendu %q", nom, err, c.attendu)
		case strings.Contains(err.Error(), jetonDeTest):
			t.Errorf("%s : le jeton apparaît dans l'erreur", nom)
		case strings.ContainsRune(err.Error(), 0x1b) || len([]rune(err.Error())) > 200:
			t.Errorf("%s : erreur non nettoyée ou trop longue : %q", nom, err)
		}
	}
}

func TestUnMauvaisJetonEstRefuse(t *testing.T) {
	s := fauxGrafana(t, nil)
	_, _, err := client(s, "mauvais").Lire(context.Background())
	if err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "mauvais") {
		t.Errorf("erreur %v, attendu « 401 » sans le jeton", err)
	}
}

func TestVerifierBase(t *testing.T) {
	bonnes := []string{"http://127.0.0.1:8000/grafana", "http://localhost:8000/grafana", "http://[::1]:8000/grafana"}
	mauvaises := []string{"https://127.0.0.1:8000", "http://exemple.com/grafana", "http://10.0.0.5:8000",
		"http://127.0.0.1.exemple.com/grafana", "127.0.0.1:8000", "http://localhost@exemple.com/", "http://moi@127.0.0.1:8000"}
	for _, b := range bonnes {
		if err := VerifierBase(b); err != nil {
			t.Errorf("%s refusée : %v", b, err)
		}
	}
	for _, b := range mauvaises {
		if VerifierBase(b) == nil {
			t.Errorf("%s acceptée", b)
		}
	}
}

func TestLireJeton(t *testing.T) {
	dir := t.TempDir()
	ecrire := func(nom, contenu string) string {
		chemin := filepath.Join(dir, nom)
		if err := os.WriteFile(chemin, []byte(contenu), 0o600); err != nil {
			t.Fatal(err)
		}
		return chemin
	}
	if j, err := LireJeton(ecrire("bon", jetonDeTest+"\n")); err != nil || j != jetonDeTest {
		t.Errorf("bon jeton : %q, %v", j, err)
	}
	mauvais := map[string]string{
		"vide":      "  \n",
		"espace":    "glsa_abc def",
		"en-tête":   "glsa_abc\nX-Pirate: 1",
		"trop gros": "glsa_abc" + strings.Repeat("a", tailleJetonMax),
	}
	for nom, contenu := range mauvais {
		_, err := LireJeton(ecrire(nom, contenu))
		if err == nil {
			t.Errorf("%s : accepté", nom)
		} else if strings.Contains(err.Error(), "glsa_abc") {
			t.Errorf("%s : le contenu apparaît dans l'erreur", nom)
		}
	}
	if _, err := LireJeton(filepath.Join(dir, "absent")); err == nil || !strings.Contains(err.Error(), "coffre deverrouiller") {
		t.Errorf("fichier absent : %v", err)
	}
}
