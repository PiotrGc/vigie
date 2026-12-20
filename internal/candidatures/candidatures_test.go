// Tests du client des relances contre une fausse app Candidatures (httptest). Le jeton est factice.
package candidatures

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const jetonDeTest = "0123456789abcdef-jeton-factice-pour-les-tests"

// fausseApp répond comme GET /api/relances de l'app : le corps donné, et seulement avec le bon jeton.
func fausseApp(t *testing.T, code int, corps string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/relances" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+jetonDeTest {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(code)
		fmt.Fprint(w, corps) // nosemgrep: go.lang.security.audit.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter -- faux serveur httptest, corps constant
	}))
	t.Cleanup(s.Close)
	return s
}

func lire(s *httptest.Server, jeton string) ([]string, error) {
	rs, err := Lire(context.Background(), &http.Client{Timeout: 300 * time.Millisecond}, s.URL+"/api/relances", jeton)
	var lignes []string
	for _, r := range rs {
		lignes = append(lignes, r.Entreprise+"|"+r.Date.Format("2006-01-02"))
	}
	return lignes, err
}

func TestLire(t *testing.T) {
	s := fausseApp(t, 200, `[{"entreprise":"Kestrel","date":"2026-11-30"},{"entreprise":"Atelier \u001b[2JNord","date":"2026-12-07"}]`)
	lignes, err := lire(s, jetonDeTest)
	if err != nil {
		t.Fatal(err)
	}
	// Dans l'ordre de l'app (la plus ancienne d'abord), et le caractère ESC retiré.
	if got := strings.Join(lignes, ","); got != "Kestrel|2026-11-30,Atelier [2JNord|2026-12-07" {
		t.Errorf("relances %q", got)
	}
}

func TestLireUneListeVide(t *testing.T) {
	if lignes, err := lire(fausseApp(t, 200, "[]\n"), jetonDeTest); err != nil || len(lignes) != 0 {
		t.Errorf("liste vide : %v, %v", lignes, err)
	}
}

// Chaque cas d'erreur rend une erreur claire, et le jeton n'apparaît dans aucun message.
func TestLesErreurs(t *testing.T) {
	cas := map[string]struct {
		code         int
		corps, jeton string
		lent         bool
		attendu      string
	}{
		"mauvais jeton": {200, "[]", "mauvais", false, "401"},
		"pas d'API":     {404, "", jetonDeTest, false, "-jeton-vigie"}, // l'explication, pas seulement le code
		"500":           {500, "", jetonDeTest, false, "répondu 500"},
		"json":          {200, "pas du json", jetonDeTest, false, "illisible"},
		"date":          {200, `[{"entreprise":"X","date":"demain"}]`, jetonDeTest, false, "date"},
		"énorme":        {200, "[" + strings.Repeat(" ", 1<<20) + "]", jetonDeTest, false, "trop grosse"},
		"trop lent":     {200, "[]", jetonDeTest, true, "injoignable"},
	}
	for nom, c := range cas {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c.lent {
				time.Sleep(time.Second)
			}
			switch {
			case c.code == 404:
				w.WriteHeader(404)
			case r.Header.Get("Authorization") != "Bearer "+jetonDeTest:
				w.WriteHeader(401)
			default:
				w.WriteHeader(c.code)
				fmt.Fprint(w, c.corps) // nosemgrep: go.lang.security.audit.xss.no-fprintf-to-responsewriter.no-fprintf-to-responsewriter -- faux serveur httptest, corps constant
			}
		}))
		_, err := lire(s, c.jeton)
		s.Close()
		switch {
		case err == nil || !strings.Contains(err.Error(), c.attendu):
			t.Errorf("%s : erreur %v, attendu %q", nom, err, c.attendu)
		case strings.Contains(err.Error(), jetonDeTest) || strings.Contains(err.Error(), "mauvais"):
			t.Errorf("%s : le jeton apparaît dans l'erreur", nom)
		}
	}
}
