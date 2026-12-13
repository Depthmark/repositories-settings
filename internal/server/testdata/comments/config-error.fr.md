## repo-settings — erreur de configuration

Le bot n'a pas pu lire la configuration de cette branche :

**`repo.yml`**
- ligne 3 : `repository.has_wiki` : doit valoir `true` ou `false`, pas `yes`. (`boolean`)
- ligne 4 : `repository.visibility` : doit valoir l'une de ces valeurs : `public`, `private`, `internal`, pas `secret`. (`enum`)
- ligne 5 : `repository.has_issue` : n'est pas un champ que ce fichier accepte. Vérifiez son orthographe dans la référence des paramètres, ou retirez-le. (`unknown_field`)

**`teams.yml`**
- ligne 5 : `teams[1].slug` : répète `platform`, déjà utilisé à la ligne 3. Chaque entrée de `teams` doit avoir son propre `slug`. (`unique`)
- ligne 5 : `teams[1].permission` : est obligatoire et n'a pas de valeur. Renseignez-en une. (`required`)
- ligne 7 : `teams[2].permission` : doit valoir l'une de ces valeurs : `pull`, `triage`, `push`, `maintain`, `admin`, pas `` `@octocat` owner ``. (`enum`)

- reading .github/settings/variables.yml: 404 Not Found

Corrigez le ou les fichiers ci-dessus et poussez de nouveau, ou commentez `recheck` pour réessayer.