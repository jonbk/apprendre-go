# 00 · Outillage (15 min)

## Ce qu'il faut retenir

- **Un module** = un `go.mod` à la racine, comme un `composer.json`. Ce dépôt en a un seul, nommé
  `github.com/jonbk/apprendre-go`. Chaque import interne commence par ce nom.
- **Un paquet** = un dossier. Tous les fichiers `.go` d'un dossier forment le même paquet, et partagent
  leurs variables et fonctions sans `require` ni `use`.
- Le paquet `main` avec une fonction `main()` produit un exécutable. Tout autre paquet est une bibliothèque.
- Il n'y a pas d'interpréteur : `go run` compile dans un dossier temporaire, puis exécute.

## À faire

```bash
cd modules/00-outillage/bonjour
go run .                    # compile et lance
go run . Jonathan           # avec un argument
go build -o bonjour . && ./bonjour   # un vrai binaire, autonome
ls -lh bonjour              # quelques Mo, sans dépendance : pas besoin d'installer Go pour l'exécuter
GOOS=linux GOARCH=amd64 go build -o bonjour-linux .   # compilation croisée pour un serveur Linux
rm bonjour bonjour-linux
```

Puis, depuis la racine du dépôt :

```bash
gofmt -l .       # liste les fichiers mal formatés (aucun, normalement)
go vet ./...     # analyse statique : `./...` veut dire « ce dossier et tous ses sous-dossiers »
go doc fmt.Println   # la doc d'une fonction, dans le terminal
```

Configure ton éditeur pour formater à l'enregistrement : en Go, personne ne discute du style.

## Défi rapide

Modifie `bonjour/main.go` pour qu'il affiche aussi l'heure (`time.Now().Format("15:04")`). Le format de date
de Go est déroutant : on écrit la date de référence `Mon Jan 2 15:04:05 2006`, et non `H:i`.
