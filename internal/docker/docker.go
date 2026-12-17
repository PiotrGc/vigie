// Package docker lit l'état des conteneurs du homelab avec une seule commande, figée et en lecture :
//
//	docker ps -a --filter label=com.docker.compose.project=homelab --format json
//
// Utilisé par : main.go, dans la source du mode réel.
// Ne lance aucune autre commande Docker, jamais à travers un shell, et ne donne le socket Docker à personne :
// c'est le client docker de mon compte qui parle au démon rootless.
package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/PiotrGc/vigie/internal/donnees"
)

// Commande et Delai sont des variables pour que les tests puissent lancer un faux docker, et ne pas attendre 3 s.
var (
	Commande = "docker"
	Delai    = 3 * time.Second
)

// arguments : la commande entière, figée. -a montre aussi les conteneurs arrêtés (ce sont eux qu'on veut voir) ;
// le filtre garde ceux du projet Compose « homelab » ; json : un objet JSON par ligne, facile à lire sans fragilité.
var arguments = []string{"ps", "-a", "--filter", "label=com.docker.compose.project=homelab", "--format", "json"}

// tailleMax : au-delà de 1 Mo de sortie, on coupe. Une douzaine de conteneurs en font environ 20 Ko.
const tailleMax = 1 << 20

// plafond : un io.Writer qui garde au plus max octets et jette le reste. Il accepte toujours tout ce qu'on lui
// écrit (il rend len(b)) : la commande n'est jamais bloquée en écriture, même si elle déborde.
type plafond struct {
	buf     []byte
	max     int
	depasse bool
}

func (p *plafond) Write(b []byte) (int, error) {
	reste := max(p.max-len(p.buf), 0)
	if len(b) > reste {
		p.buf, p.depasse = append(p.buf, b[:reste]...), true
	} else {
		p.buf = append(p.buf, b...)
	}
	return len(b), nil
}

// Lire lance la commande et rend les conteneurs du homelab, triés par nom.
// Erreur si docker ne répond pas en Delai ou échoue. Les conteneurs peuvent être rendus AVEC une erreur : c'est
// alors un avertissement (sortie coupée, lignes illisibles), affiché au-dessus de la liste.
func Lire(ctx context.Context) ([]donnees.Conteneur, error) {
	// context.WithTimeout : au bout de Delai, le contexte est annulé, et exec tue la commande.
	ctx, annuler := context.WithTimeout(ctx, Delai)
	defer annuler()

	sortie, erreurs := &plafond{max: tailleMax}, &plafond{max: 4096}
	// exec.CommandContext lance le programme directement, avec ses arguments un par un : pas de shell, donc
	// aucune chance qu'un texte soit interprété comme une commande.
	// Semgrep signale ici un programme passé par une variable. Faux positif, vérifié : Commande vaut toujours
	// « docker » (seuls les tests la remplacent par un faux docker) et les arguments sont figés plus haut.
	cmd := exec.CommandContext(ctx, Commande, arguments...) // nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	cmd.Stdout, cmd.Stderr = sortie, erreurs
	// WaitDelay : si la commande tuée laisse un processus enfant qui garde la sortie ouverte, Run n'attend pas
	// plus d'une seconde de plus.
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("docker ne répond pas (délai de %s dépassé)", Delai)
		}
		msg := strings.TrimSpace(string(bytes.SplitN(erreurs.buf, []byte("\n"), 2)[0]))
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New("docker : " + donnees.Nettoyer(msg))
	}

	cs, illisibles := Analyser(sortie.buf)
	var avertissements []string
	if sortie.depasse {
		avertissements = append(avertissements, "sortie de docker coupée à 1 Mo")
	}
	if illisibles > 0 {
		avertissements = append(avertissements, fmt.Sprintf("%d ligne(s) illisible(s) ignorée(s)", illisibles))
	}
	if len(avertissements) > 0 {
		return cs, errors.New(strings.Join(avertissements, " · "))
	}
	return cs, nil
}

// ligne : les seuls champs lus dans chaque objet JSON de docker ps. encoding/json ignore tous les autres.
type ligne struct {
	Names, State, Status, HealthStatus string
}

// Analyser lit la sortie de docker ps --format json (un objet par ligne) et rend les conteneurs triés par nom,
// plus le nombre de lignes illisibles, ignorées. Tous les textes sont nettoyés avant d'être affichés.
func Analyser(sortie []byte) (cs []donnees.Conteneur, illisibles int) {
	for _, l := range bytes.Split(sortie, []byte("\n")) {
		if l = bytes.TrimSpace(l); len(l) == 0 {
			continue
		}
		var x ligne
		if err := json.Unmarshal(l, &x); err != nil || x.Names == "" {
			illisibles++
			continue
		}
		cs = append(cs, donnees.Conteneur{
			Nom:    nomCourt(x.Names),
			Etat:   donnees.Nettoyer(x.State),
			Sante:  donnees.Nettoyer(x.HealthStatus),
			Statut: donnees.Nettoyer(x.Status),
		})
	}
	// sort.Slice trie sur place avec la fonction « est-ce que i vient avant j » : l'ordre reste stable à l'écran.
	sort.Slice(cs, func(i, j int) bool { return cs[i].Nom < cs[j].Nom })
	return cs, illisibles
}

// nomCourt : « homelab-grafana-1 » devient « grafana » (le projet et le numéro de Compose n'apprennent rien).
func nomCourt(n string) string {
	return strings.TrimSuffix(strings.TrimPrefix(donnees.Nettoyer(n), "homelab-"), "-1")
}
