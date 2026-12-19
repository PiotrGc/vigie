# Le GIF du README : vigie en mode démo (données fictives, aucune donnée réelle). Enregistré par vhs (Charm) :
#   bash scripts/go.sh go build -trimpath -ldflags="-s -w" -o vigie .
#   docker run --rm -v "$PWD":/vhs ghcr.io/charmbracelet/vhs:v2.0.0@sha256:7aeb3b71e4bb872e0177b6945a622c252ee9ced46b7a0007ede1b96c557799ca demo.tape
# Ce qu'on voit : la grille, puis serveur-http qui tombe au bout de 6 s (conteneur rouge, cible tombée, alerte),
# le détail du panneau des alertes (Entrée), et le retour à la grille (Échap).

Output docs/demo.gif

Set Shell bash
Set FontSize 15
Set Width 1280
Set Height 760
Set Padding 0
Set Framerate 24
Set TypingSpeed 40ms
# Les couleurs du terminal sont celles du thème sombre de vigie (fond #121212, texte #EDEDED).
Set Theme { "name": "vigie", "black": "#121212", "red": "#E08A8A", "green": "#8FBF9A", "yellow": "#D9B26F", "blue": "#9090D5", "magenta": "#9090D5", "cyan": "#A0A0A0", "white": "#EDEDED", "brightBlack": "#2A2A2A", "brightRed": "#E08A8A", "brightGreen": "#8FBF9A", "brightYellow": "#D9B26F", "brightBlue": "#9090D5", "brightMagenta": "#9090D5", "brightCyan": "#A0A0A0", "brightWhite": "#EDEDED", "background": "#121212", "foreground": "#EDEDED", "selection": "#2A2A2A", "cursor": "#9090D5" }
# Les vraies couleurs (24 bits), comme dans un terminal moderne.
Env COLORTERM truecolor

# La commande est tapée hors champ : le GIF commence sur vigie.
Hide
Type "./vigie -demo -theme sombre"
Enter
Sleep 700ms
Show

# La grille, puis la panne de serveur-http (à 6 s).
Sleep 8s
Screenshot docs/demo.png
# Le panneau des alertes : deux fois Tab, puis Entrée pour le détail.
Tab
Sleep 600ms
Tab
Sleep 900ms
Enter
Sleep 2.5s
Escape
Sleep 2s

Hide
Type "q"
