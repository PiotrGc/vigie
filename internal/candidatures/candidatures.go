// Package candidatures lit les relances du jour dans l'app Candidatures : sa route GET /api/relances (V1.5 de
// l'app), à travers Caddy (127.0.0.1:8001), avec le jeton de vigie déposé par le coffre.
// Utilisé par : main.go, dans la source du mode réel.
// Ne fait qu'un GET, et ne reçoit que l'entreprise et la date de chaque relance : rien d'autre ne sort de l'app.
package candidatures

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/PiotrGc/vigie/internal/donnees"
)

// tailleMax : une réponse de plus de 1 Mo est refusée (une liste de relances en fait quelques centaines d'octets).
const tailleMax = 1 << 20

// Lire envoie GET adresse avec le jeton (en-tête Bearer) et rend les relances, dans l'ordre de l'app (la plus
// ancienne d'abord). Erreur si l'app est injoignable, refuse le jeton (401), n'a pas d'API (404), répond autre
// chose que 200, trop gros, ou un JSON illisible. Le jeton n'apparaît dans aucun message d'erreur.
func Lire(ctx context.Context, client *http.Client, adresse, jeton string) ([]donnees.Relance, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresse, nil)
	if err != nil {
		return nil, fmt.Errorf("requête impossible : %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+jeton)
	rep, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Candidatures injoignable : %w", err)
	}
	defer rep.Body.Close()

	corps, err := io.ReadAll(io.LimitReader(rep.Body, tailleMax+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("réponse de Candidatures coupée : %w", err)
	case len(corps) > tailleMax:
		return nil, errors.New("réponse de Candidatures trop grosse (plus de 1 Mo)")
	case rep.StatusCode == http.StatusUnauthorized:
		return nil, errors.New("jeton refusé par Candidatures (401)")
	case rep.StatusCode == http.StatusNotFound:
		return nil, errors.New("l'app n'a pas d'API pour vigie (404 : lancée sans -jeton-vigie ?)")
	case rep.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("Candidatures a répondu %d", rep.StatusCode)
	}

	var lues []struct {
		Entreprise string `json:"entreprise"`
		Date       string `json:"date"`
	}
	if err := json.Unmarshal(corps, &lues); err != nil {
		return nil, errors.New("réponse de Candidatures illisible")
	}
	var rs []donnees.Relance
	for _, l := range lues {
		// time.Parse lit la date selon le modèle de Go : « 2006-01-02 » veut dire AAAA-MM-JJ.
		d, err := time.Parse("2006-01-02", l.Date)
		if err != nil {
			return nil, errors.New("Candidatures : date de relance illisible")
		}
		rs = append(rs, donnees.Relance{Entreprise: donnees.Nettoyer(l.Entreprise), Date: d})
	}
	return rs, nil
}
