# 06 · Tests (1 h)

Tu as déjà fait passer des tests. Ici, c'est toi qui les **écris**. Tout est intégré à `go test` : pas de
PHPUnit à installer, pas de configuration.

## La boîte à outils

| Besoin | Go | PHPUnit |
|---|---|---|
| Un test | `func TestX(t *testing.T)` dans `x_test.go` | une méthode `testX()` |
| Plusieurs jeux de données | **test en table** : un slice de cas + une boucle | `@dataProvider` |
| Nommer chaque cas | `t.Run(nom, func(t *testing.T) { … })` | le nom du data set |
| Lancer un seul cas | `go test -run 'TestSlugifier/accents'` | `--filter` |
| Assertions | de simples `if`, pas de bibliothèque d'assertions | `assertSame`… |
| Fonction utilitaire | `t.Helper()` en première ligne | |
| Parallélisme | `t.Parallel()` | ParaTest |
| Mesurer la performance | `func BenchmarkX(b *testing.B)` + `for b.Loop()` | PHPBench |
| Chercher des cas limites | `func FuzzX(f *testing.F)` | Infection, en partie |
| Exemple documenté et vérifié | `func ExampleX()` + `// Output:` | |
| Couverture | `go test -cover`, `-coverprofile` | `--coverage-html` |

```bash
./dev go test ./modules/06-tests/ -v                    # détail
./dev go test ./modules/06-tests/ -bench . -benchmem    # benchmarks, avec les allocations
./dev go test ./modules/06-tests/ -fuzz FuzzSlugifier -fuzztime 20s
./dev go test ./modules/06-tests/ -coverprofile=c.out
./dev go tool cover -html=c.out -o couverture.html && open couverture.html
```

## Exercice

1. Implémente `Slugifier` dans `slug.go` pour que les tests existants passent.
2. Dans `slug_test.go`, transforme `TestSlugifier` en vrais sous-tests avec `t.Run`, et ajoute au moins
   trois cas.
3. Écris `BenchmarkSlugifier`, puis essaie de réduire les allocations (`-benchmem`).
4. Écris `FuzzSlugifier` : pour n'importe quelle entrée, la sortie ne contient que `a-z`, `0-9` et `-`,
   ne commence ni ne finit par `-`, et ne contient jamais `--`. Laisse le fuzzer tourner : trouve-t-il une
   faille dans ta version ?
5. Écris `ExampleSlugifier` avec un commentaire `// Output:`. Il apparaîtra dans `go doc`.

La branche `solutions` contient une version de chacun.
