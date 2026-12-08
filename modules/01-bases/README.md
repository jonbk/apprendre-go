# 01 · Bases éclair (45 min)

Tu sais programmer : on ne voit que ce qui **diffère** de PHP. Lis la section « Variables et types » de
[l'antisèche](../../PHP-VERS-GO.md), puis attaque l'exercice et consulte la doc au besoin.

## Les 6 choses qui changent

1. **Typage statique.** Une variable garde son type pour toujours. `x := 3` puis `x = "trois"` ne compile pas.
2. **Valeurs zéro.** `var n int` vaut `0`, `var s string` vaut `""`. Il n'y a pas de `null` pour les
   types de base.
3. **Une seule boucle, `for`**, sous quatre formes :
   ```go
   for i := 0; i < 10; i++ {}   // classique
   for i := range 10 {}         // de 0 à 9 (Go 1.22+)
   for cond {}                  // le « while »
   for i, v := range slice {}   // le « foreach » ; i, _ := ou _, v := pour ignorer une valeur
   ```
4. **Slice ou map**, au lieu du tableau PHP fourre-tout. `append` renvoie un nouveau slice : on réaffecte
   toujours (`s = append(s, x)`).
5. **Plusieurs valeurs de retour**, très utilisées : `valeur, ok := m["cle"]`, `n, err := strconv.Atoi(s)`.
6. **Chaînes en octets.** `len("café")` vaut 5, pas 4. Une `string` est une suite d'octets UTF-8, et un
   caractère est une `rune` (un `int32`). `for _, r := range s` parcourt les runes, alors que `s[i]` renvoie
   un octet.

## Exercice

Complète `bases.go` jusqu'à ce que `./dev go test ./modules/01-bases/` passe.

Paquets utiles : `strings` (`Fields`, `ToLower`, `Builder`), `strconv`, `unicode`.

## Pour vérifier que tu as compris

- Pourquoi `Inverser("café")` est-il faux si on inverse les octets ?
- Que vaut `m["absent"]` pour une `map[string]int` ? Comment distinguer « absent » de « vaut 0 » ?
