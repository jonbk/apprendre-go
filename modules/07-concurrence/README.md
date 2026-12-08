# 07 · Concurrence (1 h 30)

C'est **la** raison d'être de Go, et ce qui n'a aucun équivalent natif en PHP. Prends ton temps sur ce module.

## Goroutines

```go
go traiter(x)   // lance traiter dans une goroutine, et continue immédiatement
```

Une goroutine est un fil d'exécution très léger (quelques Ko). On en lance des milliers sans problème, et le
runtime Go les répartit sur les cœurs du processeur. Un serveur `net/http` lance une goroutine par requête.

## Channels : se parler plutôt que partager

*« Ne communique pas en partageant la mémoire ; partage la mémoire en communiquant. »*

```go
ch := make(chan int)        // non bufferisé : l'envoi attend que quelqu'un reçoive
ch := make(chan int, 10)    // bufferisé : l'envoi n'attend que si le buffer est plein
ch <- 42                    // envoyer
v := <-ch                   // recevoir
v, ok := <-ch               // ok vaut false si le channel est fermé et vide
close(ch)                   // c'est l'émetteur qui ferme, jamais le récepteur
for v := range ch { }       // reçoit jusqu'à la fermeture
```

`select` attend sur plusieurs channels à la fois, et prend le premier prêt :

```go
select {
case v := <-resultats:  …
case <-ctx.Done():      return ctx.Err()   // annulé ou délai dépassé
case <-time.After(time.Second): …          // délai
}
```

## `sync` : quand on partage quand même

- `sync.WaitGroup` attend la fin d'un groupe de goroutines. Depuis Go 1.25, `wg.Go(func() { … })` fait le
  `Add`, le `go` et le `Done` d'un coup.
- `sync.Mutex` protège une donnée partagée : `mu.Lock(); defer mu.Unlock()`.
- `sync.Once` pour une initialisation unique, `sync/atomic` pour un simple compteur.

## `context` : annuler et limiter dans le temps

`context.Context` circule en **premier paramètre** de toute fonction qui fait des entrées-sorties ou qui peut
durer. Il porte une annulation et une échéance : quand le client HTTP se déconnecte, le contexte de la requête
est annulé, et tout ce qui en dépend peut s'arrêter. Il n'y a pas d'équivalent en PHP-FPM, où le script va au
bout même si personne n'attend la réponse.

## Le détecteur de courses

```bash
./dev go test -race ./modules/07-concurrence/
```

Il détecte deux goroutines qui accèdent à la même donnée sans synchronisation. Lance-le **toujours** sur du
code concurrent. Il a besoin d'un compilateur C : l'image `golang:1.27` (Debian) en contient un.

## Exercice

Complète `concurrence.go` : `./dev go test -race ./modules/07-concurrence/`.
