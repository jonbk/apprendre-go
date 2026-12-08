# 00 · Outillage (15 min)

## Ce qu'il faut retenir

- **Un module** = un `go.mod` à la racine, comme un `composer.json`. Ce dépôt en a un seul, nommé
  `github.com/jonbk/apprendre-go`. Chaque import interne commence par ce nom.
- **Un paquet** = un dossier. Tous les fichiers `.go` d'un dossier forment le même paquet, et partagent
  leurs variables et fonctions sans `require` ni `use`.
- Le paquet `main` avec une fonction `main()` produit un exécutable. Tout autre paquet est une bibliothèque.
- Il n'y a pas d'interpréteur : `go run` compile dans un dossier temporaire, puis exécute.
- Toutes les commandes passent par `./dev`, qui les lance dans le conteneur Go (voir le README principal).

## À faire

```bash
cd modules/00-outillage/bonjour
../../../dev go run .                 # compile et lance, dans le conteneur
../../../dev go run . Jonathan        # avec un argument
../../../dev go build -o bonjour .    # un vrai binaire… pour Linux, l'OS du conteneur
../../../dev ./bonjour                # il tourne dans le conteneur
ls -lh bonjour                        # quelques Mo, sans aucune dépendance

# La compilation croisée : un binaire pour TON Mac, produit par un Go qui tourne sous Linux.
../../../dev env GOOS=darwin GOARCH=arm64 go build -o bonjour-mac .
./bonjour-mac Jonathan                # s'exécute directement sur macOS, sans Go installé
rm bonjour bonjour-mac
```

C'est tout l'intérêt d'un binaire Go : on le copie et il tourne, sans runtime ni extensions à installer.

Puis, depuis la racine du dépôt :

```bash
./dev gofmt -l .         # liste les fichiers mal formatés (aucun, normalement)
./dev go vet ./...       # analyse statique : `./...` veut dire « ce dossier et tous ses sous-dossiers »
./dev go doc fmt.Println # la doc d'une fonction, dans le terminal
```

Configure ton éditeur pour formater à l'enregistrement : en Go, personne ne discute du style.

## Défi rapide

Modifie `bonjour/main.go` pour qu'il affiche aussi l'heure (`time.Now().Format("15:04")`). Le format de date
de Go est déroutant : on écrit la date de référence `Mon Jan 2 15:04:05 2006`, et non `H:i`.
