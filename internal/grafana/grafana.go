// Package grafana lit Prometheus à travers l'API de Grafana (son proxy de sources de données), avec le jeton d'un
// compte de service « Viewer » : vigie lit Prometheus sans qu'aucun port nouveau ne soit ouvert sur le PC.
// Utilisé par : main.go, dans la source du mode réel.
// Ne fait que des GET, et n'envoie le jeton qu'à une adresse de la machine elle-même (127.0.0.1, localhost, ::1).
package grafana

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PiotrGc/vigie/internal/donnees"
)

const (
	// uidPrometheus : l'identifiant de la source Prometheus, fixé dans la config de Grafana du homelab
	// (grafana/provisioning/datasources/prometheus.yml).
	uidPrometheus = "prometheus"
	// tailleMax : une réponse de plus de 1 Mo est refusée (une requête de vigie en fait quelques Ko).
	tailleMax = 1 << 20
	// tailleJetonMax : un jeton de Grafana fait une cinquantaine de caractères.
	tailleJetonMax = 4096
)

// Client parle à Grafana. Base : l'adresse de Grafana derrière Caddy, par exemple http://127.0.0.1:8000/grafana.
type Client struct {
	Base  string
	Jeton string
	HTTP  *http.Client
}

// Echantillon : une ligne du résultat d'une requête PromQL (ses étiquettes et sa valeur).
type Echantillon struct {
	Etiquettes map[string]string
	Valeur     float64
}

// VerifierBase refuse toute adresse de Grafana qui n'est pas sur la machine elle-même. Sécurité : le jeton part
// en clair (http) ; il ne doit jamais traverser un réseau, même par une faute de frappe dans l'option -grafana.
func VerifierBase(base string) error {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" || u.User != nil {
		return fmt.Errorf("adresse de Grafana %q : attendu http://127.0.0.1:<port>/…", base)
	}
	// Hostname() rend l'hôte sans le port ni les crochets d'IPv6 : « 127.0.0.1.exemple.com » reste entier, et
	// n'est donc pas confondu avec 127.0.0.1.
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return nil
	}
	return fmt.Errorf("adresse de Grafana %q refusée : le jeton ne quitte jamais la machine", base)
}

// LireJeton lit le jeton dans le fichier déposé par « coffre deverrouiller » (dans un tmpfs, en mémoire).
// Erreur si le fichier manque, est vide, trop gros, ou contient autre chose que des caractères visibles.
// Les messages d'erreur citent le chemin, jamais le contenu.
func LireJeton(chemin string) (string, error) {
	f, err := os.Open(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("pas de jeton dans %s (coffre deverrouiller ?)", chemin)
	}
	if err != nil {
		return "", fmt.Errorf("jeton illisible : %s", chemin)
	}
	defer f.Close()
	// LimitReader : on lit au plus tailleJetonMax+1 octets ; s'il y en a plus, le fichier n'est pas un jeton.
	b, err := io.ReadAll(io.LimitReader(f, tailleJetonMax+1))
	if err != nil || len(b) > tailleJetonMax {
		return "", fmt.Errorf("jeton illisible ou trop gros : %s", chemin)
	}
	jeton := strings.TrimSpace(string(b))
	if jeton == "" {
		return "", fmt.Errorf("jeton vide : %s", chemin)
	}
	// Un jeton ne contient que des caractères ASCII visibles. Un retour à la ligne au milieu permettrait
	// d'ajouter un en-tête HTTP de son choix : on refuse.
	for _, r := range jeton {
		if r < 0x21 || r > 0x7e {
			return "", fmt.Errorf("jeton invalide (caractère inattendu) : %s", chemin)
		}
	}
	return jeton, nil
}

// Requete envoie une requête PromQL instantanée à Prometheus, par le proxy de Grafana, et rend ses échantillons.
// Erreur si Grafana est injoignable, refuse le jeton (401) ou l'accès (403), répond autre chose que 200, trop
// gros, ou un JSON qui n'est pas un résultat « vector » réussi.
func (c Client) Requete(ctx context.Context, promql string) ([]Echantillon, error) {
	// url.QueryEscape encode la requête pour l'URL : les espaces, guillemets et accolades de PromQL passent intacts.
	adresse := c.Base + "/api/datasources/proxy/uid/" + uidPrometheus + "/api/v1/query?query=" + url.QueryEscape(promql)
	// NewRequestWithContext : la requête est annulée si le contexte l'est (délai global de la lecture).
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return nil, fmt.Errorf("requête impossible : %w", err)
	}
	// Bearer : la façon standard d'envoyer un jeton d'API (RFC 6750). Il n'apparaît que dans cet en-tête.
	req.Header.Set("Authorization", "Bearer "+c.Jeton)
	rep, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Grafana injoignable : %w", err)
	}
	defer rep.Body.Close()

	corps, err := io.ReadAll(io.LimitReader(rep.Body, tailleMax+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("réponse de Grafana coupée : %w", err)
	case len(corps) > tailleMax:
		return nil, errors.New("réponse de Grafana trop grosse (plus de 1 Mo)")
	case rep.StatusCode == http.StatusUnauthorized:
		return nil, errors.New("jeton refusé par Grafana (401)")
	case rep.StatusCode == http.StatusForbidden:
		return nil, errors.New("le compte de vigie n'a pas le droit de lire Prometheus (403)")
	case rep.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("Grafana a répondu %d", rep.StatusCode)
	}
	return analyser(corps)
}

// analyser lit la réponse JSON de l'API de Prometheus (format décrit sur
// https://prometheus.io/docs/prometheus/latest/querying/api/#instant-queries).
func analyser(corps []byte) ([]Echantillon, error) {
	// Les étiquettes `json:"…"` disent à encoding/json quel champ du JSON va dans quel champ Go.
	var r struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Data   struct {
			ResultType string `json:"resultType"`
			Result     []struct {
				Metric map[string]string `json:"metric"`
				Value  [2]any            `json:"value"` // [horodatage (nombre), valeur (texte)]
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(corps, &r); err != nil {
		return nil, errors.New("réponse de Prometheus illisible")
	}
	if r.Status != "success" {
		msg := []rune(donnees.Nettoyer(r.Error))
		if len(msg) > 120 { // en caractères, pas en octets : on ne coupe jamais un « é » en deux
			msg = append(msg[:120], '…')
		}
		return nil, errors.New("Prometheus : " + string(msg))
	}
	if r.Data.ResultType != "vector" {
		return nil, fmt.Errorf("Prometheus : résultat %q inattendu", donnees.Nettoyer(r.Data.ResultType))
	}
	var es []Echantillon
	for _, x := range r.Data.Result {
		// Prometheus écrit la valeur en texte (« "12.5" », « "NaN" ») : .(string) vérifie que c'en est bien un.
		texte, ok := x.Value[1].(string)
		v, err := strconv.ParseFloat(texte, 64)
		if !ok || err != nil {
			return nil, errors.New("Prometheus : valeur illisible")
		}
		es = append(es, Echantillon{Etiquettes: x.Metric, Valeur: v})
	}
	return es, nil
}

// chiffres : les chiffres clés affichés, avec leur requête PromQL et leur mise en forme. Les métriques node_*
// viennent de node-exporter, serveur_http_requests_total de serveur-http (voir le homelab).
var chiffres = []struct{ nom, promql, format string }{
	{"CPU", `100 * (1 - avg(rate(node_cpu_seconds_total{mode="idle"}[5m])))`, "%.0f %%"},
	{"Mémoire", `100 * (1 - node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)`, "%.0f %%"},
	{"Disque /home", `100 * (1 - node_filesystem_avail_bytes{mountpoint="/home"} / node_filesystem_size_bytes{mountpoint="/home"})`, "%.0f %%"},
	{"Requêtes HTTP", `sum(rate(serveur_http_requests_total[5m]))`, "%.1f /s"},
}

// Lire rend les cibles de Prometheus (la série « up » : 1 en marche, 0 tombée), triées par nom, et les chiffres
// clés. Si « up » échoue, tout échoue ; si un chiffre échoue, il s'affiche « ? » et les autres restent.
func (c Client) Lire(ctx context.Context) ([]donnees.Cible, []donnees.Chiffre, error) {
	up, err := c.Requete(ctx, "up")
	if err != nil {
		return nil, nil, err
	}
	var cibles []donnees.Cible
	for _, e := range up {
		nom := donnees.Nettoyer(e.Etiquettes["job"])
		if nom == "" {
			nom = donnees.Nettoyer(e.Etiquettes["instance"])
		}
		cibles = append(cibles, donnees.Cible{Nom: nom, EnMarche: e.Valeur == 1})
	}
	sort.Slice(cibles, func(i, j int) bool { return cibles[i].Nom < cibles[j].Nom })

	var cs []donnees.Chiffre
	for _, ch := range chiffres {
		valeur := "?"
		if es, err := c.Requete(ctx, ch.promql); err == nil && len(es) == 1 {
			// La virgule décimale française : « 3.2 /s » devient « 3,2 /s ».
			valeur = strings.Replace(fmt.Sprintf(ch.format, es[0].Valeur), ".", ",", 1)
		}
		cs = append(cs, donnees.Chiffre{Nom: ch.nom, Valeur: valeur})
	}
	return cibles, cs, nil
}

// LireAlertes rend les alertes qui sonnent, triées par nom puis par sujet. Deux requêtes :
//   - ALERTS{alertstate="firing"} : une série par alerte en cours (Prometheus l'écrit tout seul) ;
//   - ALERTS_FOR_STATE : l'heure où chacune est devenue active (sa valeur, en secondes Unix). Prometheus ne
//     l'écrit que pour les règles qui ont un « for: » : sans elle, l'alerte s'affiche sans « depuis ».
//
// La deuxième requête peut échouer sans gêner la première.
func (c Client) LireAlertes(ctx context.Context) ([]donnees.Alerte, error) {
	actives, err := c.Requete(ctx, `ALERTS{alertstate="firing"}`)
	if err != nil {
		return nil, err
	}
	debuts := map[string]time.Time{}
	if es, err := c.Requete(ctx, "ALERTS_FOR_STATE"); err == nil {
		for _, e := range es {
			debuts[cleAlerte(e.Etiquettes)] = time.Unix(int64(e.Valeur), 0)
		}
	}
	var as []donnees.Alerte
	for _, e := range actives {
		as = append(as, donnees.Alerte{
			Nom:    donnees.Nettoyer(e.Etiquettes["alertname"]),
			Sujet:  donnees.Nettoyer(sujet(e.Etiquettes)),
			Depuis: debuts[cleAlerte(e.Etiquettes)],
		})
	}
	sort.Slice(as, func(i, j int) bool {
		if as[i].Nom != as[j].Nom {
			return as[i].Nom < as[j].Nom
		}
		return as[i].Sujet < as[j].Sujet
	})
	return as, nil
}

// sujet : ce sur quoi porte l'alerte, d'après ses étiquettes : le service (job), sinon le disque (mountpoint),
// sinon l'instance. Vide pour une alerte globale (RelanceCandidature).
func sujet(etiquettes map[string]string) string {
	for _, cle := range []string{"job", "mountpoint", "instance"} {
		if v := etiquettes[cle]; v != "" {
			return v
		}
	}
	return ""
}

// cleAlerte relie une série d'ALERTS à la série d'ALERTS_FOR_STATE de la même alerte. Le caractère nul ne peut
// apparaître dans aucune étiquette : « ab » + « c » ne se confond pas avec « a » + « bc ».
func cleAlerte(etiquettes map[string]string) string {
	return etiquettes["alertname"] + "\x00" + sujet(etiquettes)
}
