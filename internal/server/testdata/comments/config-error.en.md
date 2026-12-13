## repo-settings — configuration error

The bot couldn't parse the configuration in this branch:

**`repo.yml`**
- line 3: `repository.has_wiki`: must be `true` or `false`, not `yes`. (`boolean`)
- line 4: `repository.visibility`: must be one of `public`, `private`, `internal`, not `secret`. (`enum`)
- line 5: `repository.has_issue`: is not a field this file accepts. Check its spelling in the settings reference, or remove it. (`unknown_field`)

**`teams.yml`**
- line 5: `teams[1].slug`: repeats `platform`, already used on line 3. Each entry of `teams` needs its own `slug`. (`unique`)
- line 5: `teams[1].permission`: is required and has no value. Set one. (`required`)
- line 7: `teams[2].permission`: must be one of `pull`, `triage`, `push`, `maintain`, `admin`, not `` `@octocat` owner ``. (`enum`)

- reading .github/settings/variables.yml: 404 Not Found

Fix the file(s) above and push again, or comment `recheck` to retry.