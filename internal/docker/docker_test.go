// Tests de la lecture des conteneurs : Analyser sur des échantillons de vraie sortie de docker ps, puis Lire
// avec un faux docker (un petit script sh), pour les arguments figés, le délai, l'échec et la sortie énorme.
package docker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Des lignes au format de docker ps --format json (relevé sur le homelab le 17/12/2026, champs inutiles retirés).
const echantillon = `{"HealthStatus":"healthy","Names":"homelab-caddy-1","State":"running","Status":"Up 2 minutes (healthy)"}
{"HealthStatus":"none","Names":"homelab-grafana-1","State":"exited","Status":"Exited (128) 2 days ago"}
pas du json
{"HealthStatus":"unhealthy","Names":"homelab-candidatures-1","State":"running","Status":"Up 1 hour (unhealthy)"}

{"HealthStatus":"none","Names":"homelab-ntfy-1","State":"restarting","Status":"Restarting (1) 3 seconds ago"}
{"HealthStatus":"none","Names":"homelab-\u001b[2Jpirate-1","State":"running","Status":"Up 1 second"}
{"State":"running"}
`

func TestAnalyser(t *testing.T) {
	cs, illisibles := Analyser([]byte(echantillon))
	if illisibles != 2 { // « pas du json » et l'objet sans nom ; la ligne vide n'est pas comptée
		t.Errorf("%d lignes illisibles, attendu 2", illisibles)
	}
	noms := []string{}
	for _, c := range cs {
		noms = append(noms, c.Nom)
	}
	// Triés par nom, sans « homelab- » ni « -1 », et sans le caractère ESC de « pirate ».
	if got, want := strings.Join(noms, ","), "[2Jpirate,caddy,candidatures,grafana,ntfy"; got != want {
		t.Errorf("noms %q, attendu %q", got, want)
	}
	if c := cs[2]; c.Etat != "running" || c.Sante != "unhealthy" || c.Statut != "Up 1 hour (unhealthy)" {
		t.Errorf("candidatures mal lu : %+v", c)
	}
}

func TestAnalyserUneSortieVide(t *testing.T) {
	if cs, n := Analyser(nil); len(cs) != 0 || n != 0 {
		t.Errorf("sortie vide : %d conteneurs, %d illisibles", len(cs), n)
	}
}

// fauxDocker écrit un script sh qui joue le rôle de docker, et le met à la place de la vraie commande pour la
// durée du test (t.Cleanup remet tout en place).
func fauxDocker(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	chemin := filepath.Join(dir, "docker")
	if err := os.WriteFile(chemin, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	ancienne, ancienDelai := Commande, Delai
	Commande, Delai = chemin, 500*time.Millisecond
	t.Cleanup(func() { Commande, Delai = ancienne, ancienDelai })
	return dir
}

func TestLireLanceLaCommandeFigee(t *testing.T) {
	dir := fauxDocker(t, `echo "$@" > "$(dirname "$0")/args"
echo '{"HealthStatus":"none","Names":"homelab-kv-go-1","State":"running","Status":"Up 3 days"}'`)
	cs, err := Lire(context.Background())
	if err != nil || len(cs) != 1 || cs[0].Nom != "kv-go" {
		t.Fatalf("Lire : %+v, %v", cs, err)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	// La sécurité de vigie repose sur cette commande : en lecture seule, toujours la même.
	if got, want := strings.TrimSpace(string(args)), "ps -a --filter label=com.docker.compose.project=homelab --format json"; got != want {
		t.Errorf("arguments %q, attendu %q", got, want)
	}
}

func TestLireQuandDockerEchoue(t *testing.T) {
	fauxDocker(t, `echo "Cannot connect to the Docker daemon at unix:///run/user/1000/docker.sock" >&2; exit 1`)
	_, err := Lire(context.Background())
	if err == nil || !strings.Contains(err.Error(), "Cannot connect") {
		t.Errorf("erreur %v, attendu le message de docker", err)
	}
}

func TestLireQuandDockerNeRepondPas(t *testing.T) {
	fauxDocker(t, `sleep 10`)
	debut := time.Now()
	_, err := Lire(context.Background())
	if err == nil || !strings.Contains(err.Error(), "ne répond pas") {
		t.Errorf("erreur %v, attendu « ne répond pas »", err)
	}
	if d := time.Since(debut); d > 3*time.Second {
		t.Errorf("Lire a attendu %s : le délai n'a pas coupé la commande", d)
	}
}

func TestLireCoupeUneSortieEnorme(t *testing.T) {
	// 2 Mo de « a » sans retour à la ligne : coupés à 1 Mo, et la ligne coupée est illisible.
	fauxDocker(t, `head -c 2000000 /dev/zero | tr '\0' a`)
	cs, err := Lire(context.Background())
	if len(cs) != 0 || err == nil || !strings.Contains(err.Error(), "coupée") {
		t.Errorf("Lire : %d conteneurs, erreur %v ; attendu « coupée »", len(cs), err)
	}
}
