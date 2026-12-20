# vigie

Le tableau de bord de mon [homelab](https://github.com/PiotrGc/homelab), dans le terminal. On y voit l'état des conteneurs, les alertes en cours, les cibles Prometheus avec quelques chiffres clés, et les relances du jour de mon app [Candidatures](https://github.com/PiotrGc/candidatures). Écrit en Go avec [Bubble Tea](https://github.com/charmbracelet/bubbletea).

![vigie en mode démo : la grille, puis serveur-http qui tombe, et le détail des alertes](docs/demo.gif)

vigie est **en lecture seule**, et il n'ouvre **aucun port** de plus sur le PC. Il lit Prometheus par l'API de Grafana, derrière le reverse proxy déjà en place, avec un jeton qui n'a que le droit de lire. Pour les conteneurs, il lance une seule commande `docker ps`, et aucun conteneur ne reçoit le socket Docker.

```mermaid
flowchart LR
    vigie["vigie<br/>Go + Bubble Tea<br/>lecture seule"] -- "docker ps, sans shell<br/>délai 3 s, 1 Mo max" --> docker["Docker rootless"]
    vigie -- "jeton d'un compte Viewer" --> caddy["Caddy"]
    caddy --> grafana["API de Grafana"]
    grafana --> prom["Prometheus"]
    caddy -- "jeton de vigie" --> app["App Candidatures<br/>GET /api/relances"]
```

## Ce que j'ai appris
- Construire une interface de terminal avec Bubble Tea : un état, des messages, une vue qui se redessine.
- Lire Prometheus sans ouvrir de port : passer par l'API de Grafana derrière le reverse proxy, avec un jeton qui ne peut que lire.
- Lancer une commande système sans risque : un `docker ps` figé, sans shell, avec un délai et une sortie limitée.
- Vérifier l'accessibilité par un test : chaque couleur du thème atteint le contraste AA du WCAG.

## État
- [x] **V0.0** : `vigie -demo` démarre aux couleurs du thème, et un test vérifie que le contraste de chaque couleur atteint le niveau AA du WCAG.
- [x] **V0.1** : la grille de 4 panneaux en démo, avec des données fictives (une panne de serveur-http arrive au bout de 6 s, pour le GIF)
- [x] **V0.2** : les vrais conteneurs, lus par une seule commande `docker ps` figée (sans shell, délai de 3 s, sortie limitée à 1 Mo)
- [x] **V0.3** : les cibles et les chiffres de Prometheus, lus par l'API de Grafana derrière Caddy, avec le jeton d'un compte Viewer (aucun port nouveau)
- [x] **V0.4** : les alertes en cours (avec leur sujet et leur heure de début) et le détail d'un panneau (Entrée, ↑ ↓, Échap)
- [x] **V0.5** : les relances du jour, lues dans l'app Candidatures (GET /api/relances, jeton du coffre) ; le jeton Grafana se recrée tout seul (homelab V1.10)
- [x] **V0.6** : le thème clair de la DA, choisi selon le fond du terminal (`-theme auto`, par défaut) ou forcé (`-theme clair`, `-theme sombre`), contraste AA vérifié pour les deux
- [x] **V1.0** : le GIF (vhs), la CI (format, vet, tests avec -race, construction) et la release du binaire Linux avec son empreinte SHA-256

## Installer
Le binaire Linux (amd64, statique : rien d'autre à installer) est publié à chaque version, avec son empreinte :

```sh
gh release download --repo PiotrGc/vigie --pattern 'vigie-linux-amd64*'
sha256sum -c vigie-linux-amd64.sha256      # doit afficher « OK »
chmod +x vigie-linux-amd64 && ./vigie-linux-amd64 -demo
```

## Construire et lancer
Go n'est pas installé sur ma machine : `scripts/go.sh` lance chaque commande dans l'image officielle `golang`, épinglée par son digest.

```sh
bash scripts/go.sh go test ./...                                    # les tests
bash scripts/go.sh go build -trimpath -ldflags="-s -w" -o vigie .   # un binaire statique
./vigie -demo                                                       # q pour quitter
```

Le GIF se refait avec [vhs](https://github.com/charmbracelet/vhs) : la commande est en tête de `demo.tape`.

## Les jetons
Sans `-demo`, vigie lit deux jetons dans le dossier en mémoire du [coffre](https://github.com/PiotrGc/coffre) (`$XDG_RUNTIME_DIR/coffre/`, rempli par `coffre deverrouiller`). Ils ne passent jamais en argument ni en variable d'environnement, et n'apparaissent dans aucun message d'erreur.

- **`grafana_vigie_jeton`** : le jeton d'un compte de service Grafana au rôle **Viewer** (il ne peut que lire). Rien à faire à la main : `scripts/creer-jeton-vigie.sh` du [homelab](https://github.com/PiotrGc/homelab) crée le compte et son jeton, et le range dans le coffre ; `demarrer.sh` le lance tout seul quand le jeton manque ou est refusé.
- **`candidatures_vigie_jeton`** : le jeton que l'app Candidatures attend sur `GET /api/relances` (son option `-jeton-vigie`). `coffre generer candidatures_vigie_jeton` le tire au hasard (64 caractères, jamais affichés), et le homelab le donne à l'app.

**Si le volume de Grafana est effacé** (certains vérificateurs du homelab le font exprès, pour tester un démarrage à neuf), le compte de service disparaît avec lui : vigie affiche « jeton refusé par Grafana (401) ». Le prochain `bash scripts/demarrer.sh` du homelab le voit et recrée le compte et son jeton.
