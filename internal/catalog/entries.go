package catalog

// Key names one catalog entry.
type Key int

// The entries, grouped by the surface that shows them. Markup that does not
// read as words, such as HTML, headings and emoji, stays in the code that
// renders the entry; values arrive as arguments.
const (
	// The verdict that opens a dry-run or apply report.
	VerdictRefused Key = iota
	VerdictRefusedDetail
	VerdictBlocked
	VerdictNoChanges
	VerdictAppliedNoChanges
	VerdictReady
	VerdictApplied
	VerdictSubtotal
	VerdictSkipped

	// The sections of a report, then their table headers.
	SkippedSummary
	SkippedDetail
	ViolationsSummary
	ViolationsDetail
	WarningsSummary
	WarningsDetail
	ErrorsSummary
	ErrorsDetail
	ChangesSummary
	ApplyHint
	ColumnField
	ColumnPolicy
	ColumnReason
	ColumnResource
	ColumnAttempted
	ColumnChange

	// The diff inside "What's changing".
	DiffEmpty
	DiffInspected
	DiffRemove
	DiffModify
	DiffAdd
	DiffUnchanged

	// The comments that answer a pull request command.
	ApplyTitle
	ApplyNothing
	ApplySucceeded
	ApplyFailed
	ConfigErrorTitle
	ConfigErrorIntro
	ConfigErrorOutro
	PermissionUnchecked
	PermissionTooLow
	LoadingPullRequestFailed
	LoadingConfigFailed
	ReconcileFailed
	HelpTitle
	HelpRecheck
	HelpApply
	HelpHelp

	// The repo-settings check run on a pull request, then the sticky
	// comment of a pull request that no longer changes settings.
	CheckTitleNoSettingsChanges
	CheckNoSettingsChangesDetail
	CheckTitleRefusedFork
	CheckTitleRefusedAuthor
	CheckTitleRefusedNoTrust
	CheckRefusedDetail
	CheckTitleSettingsMatch
	CheckTitleChangesOnMerge
	CheckTitleBlocked
	CheckTitleInvalid
	CheckTitleUnfinished
	CheckUnfinishedDetail
	CheckSummaryCut
	CheckSummaryCutLink
	VerdictNoSettingsChanges

	// What to do about each /api error code.
	HelpBodyMalformed
	HelpRepositoryRequired
	HelpUnauthenticated
	HelpRepositoryOutOfScope
	HelpApplyEventNotAllowed
	HelpApplyRefNotAllowed
	HelpRepositoryUnverifiable
	HelpSettingsInvalid
	HelpInternalError
	HelpMetricsUnauthenticated

	// Where an issue in a settings file is, then what breaking each rule
	// of a settings file means and what to do about it (ADR 0006). The
	// value, the field path and the allowed values arrive as code spans.
	IssueAtLineAndPath
	IssueAtLine
	IssueAtPath
	IssueSyntax
	IssueDocuments
	IssueUnknownField
	IssueDuplicateKey
	IssueType
	IssueTypeOneOf
	IssueBoolean
	IssueRequired
	IssueEnum
	IssueRangeBetween
	IssueRangeMin
	IssueRangeMax
	IssueLength
	IssuePattern
	IssueMinItems
	IssueMaxItems
	IssueUnique
	IssueURL
	IssueURLHTTP
	IssueContains
	IssueUnsupported
	IssueUnsupportedEnvironmentVariables
	IssueUnsupportedEnvironmentSecrets
	IssueUnsupportedBranchPolicies
	IssueUnsupportedWebhookSecretRef
	IssueUnsupportedDeployKeyRef
	IssueUnknownFile
	IssuePathSegment

	// keyCount follows the last key, so a test can visit every one.
	keyCount
)

// entries holds each key's text by language. The English text of a report
// or comment is the text it carried before the catalog, byte for byte.
var entries = map[Key]map[Language]string{
	VerdictRefused: {
		English: "repo-settings — refused by org policy (%d violation(s))",
		French:  "repo-settings — refusé par la politique de l'organisation (%d violation(s))",
	},
	VerdictRefusedDetail: {
		English: "Nothing was read or written. The organization's admin policy does not permit this configuration.",
		French:  "Rien n'a été lu ni écrit. La politique d'administration de l'organisation n'autorise pas cette configuration.",
	},
	VerdictBlocked: {
		English: "repo-settings — blocked (%d error(s))",
		French:  "repo-settings — bloqué (%d erreur(s))",
	},
	VerdictNoChanges: {
		English: "repo-settings — no changes",
		French:  "repo-settings — aucun changement",
	},
	VerdictAppliedNoChanges: {
		English: "repo-settings — applied (no changes)",
		French:  "repo-settings — appliqué (aucun changement)",
	},
	VerdictReady: {
		English: "repo-settings — %d change(s) ready to apply",
		French:  "repo-settings — %d changement(s) prêt(s) à appliquer",
	},
	VerdictApplied: {
		English: "repo-settings — applied %d change(s)",
		French:  "repo-settings — %d changement(s) appliqué(s)",
	},
	VerdictSubtotal: {
		English: "%d add · %d modify · %d remove",
		French:  "%d ajout(s) · %d modification(s) · %d suppression(s)",
	},
	VerdictSkipped: {
		English: "%d skipped by operator policy",
		French:  "%d ignorée(s) par la politique de l'opérateur",
	},

	SkippedSummary: {
		English: "%d section(s) disabled by operator policy",
		French:  "%d section(s) désactivée(s) par la politique de l'opérateur",
	},
	SkippedDetail: {
		English: "These sections are configured in this repo but the deployment operator has disabled them. The YAML stays in place; reconciliation will resume if the operator re-enables the lane.",
		French:  "Ces sections sont configurées dans ce dépôt, mais l'opérateur du déploiement les a désactivées. Le YAML reste en place ; la réconciliation reprendra si l'opérateur réactive la section.",
	},
	ViolationsSummary: {
		English: "%d org policy violation(s)",
		French:  "%d violation(s) de la politique de l'organisation",
	},
	ViolationsDetail: {
		English: "These are set by the organization's admin repository, not by this repository. Remove the override, or ask an org admin to change the policy.",
		French:  "Ces règles viennent du dépôt d'administration de l'organisation, pas de ce dépôt. Retirez la surcharge, ou demandez à un administrateur de l'organisation de modifier la politique.",
	},
	WarningsSummary: {
		English: "%d org policy warning(s)",
		French:  "%d avertissement(s) de la politique de l'organisation",
	},
	WarningsDetail: {
		English: "These do not block the apply today.",
		French:  "Ces avertissements ne bloquent pas l'application pour l'instant.",
	},
	ErrorsSummary: {
		English: "%d error(s) — these block the apply",
		French:  "%d erreur(s) — elles bloquent l'application",
	},
	ErrorsDetail: {
		English: "Resolve the underlying issue before merging. Common causes: missing GitHub App permission, locked branch protection, or a value rejected by the GitHub API.",
		French:  "Corrigez la cause avant de fusionner. Causes fréquentes : une permission manquante de la GitHub App, une protection de branche verrouillée, ou une valeur refusée par l'API GitHub.",
	},
	ChangesSummary: {
		English: "What's changing",
		French:  "Ce qui change",
	},
	ApplyHint: {
		English: "Comment `apply` to apply now, `recheck` to refresh.",
		French:  "Commentez `apply` pour appliquer maintenant, `recheck` pour actualiser.",
	},
	ColumnField:     {English: "Field", French: "Champ"},
	ColumnPolicy:    {English: "Policy", French: "Politique"},
	ColumnReason:    {English: "Reason", French: "Raison"},
	ColumnResource:  {English: "Resource", French: "Ressource"},
	ColumnAttempted: {English: "Attempted", French: "Tentative"},
	ColumnChange:    {English: "Change", French: "Changement"},

	DiffEmpty: {
		English: "No resources to inspect. Configuration is empty or all sections are unmanaged.",
		French:  "Aucune ressource à inspecter. La configuration est vide ou aucune section n'est gérée.",
	},
	DiffInspected: {
		English: "**%d resource(s) inspected** — %d add · %d modify · %d remove · %d unchanged",
		French:  "**%d ressource(s) inspectée(s)** — %d ajout(s) · %d modification(s) · %d suppression(s) · %d inchangée(s)",
	},
	DiffRemove:    {English: "Remove", French: "Suppression"},
	DiffModify:    {English: "Modify", French: "Modification"},
	DiffAdd:       {English: "Add", French: "Ajout"},
	DiffUnchanged: {English: "%d unchanged", French: "%d inchangée(s)"},

	ApplyTitle: {
		English: "repo-settings — applied",
		French:  "repo-settings — appliqué",
	},
	ApplyNothing: {
		English: "No mutations were necessary; configuration already matched.",
		French:  "Aucune modification n'était nécessaire ; la configuration correspondait déjà.",
	},
	ApplySucceeded: {English: "%d successful", French: "%d réussie(s)"},
	ApplyFailed:    {English: "%d failed", French: "%d en échec"},
	ConfigErrorTitle: {
		English: "repo-settings — configuration error",
		French:  "repo-settings — erreur de configuration",
	},
	ConfigErrorIntro: {
		English: "The bot couldn't parse the configuration in this branch:",
		French:  "Le bot n'a pas pu lire la configuration de cette branche :",
	},
	ConfigErrorOutro: {
		English: "Fix the file(s) above and push again, or comment `recheck` to retry.",
		French:  "Corrigez le ou les fichiers ci-dessus et poussez de nouveau, ou commentez `recheck` pour réessayer.",
	},
	PermissionUnchecked: {
		English: "`apply` refused: the permission of @%s on this repository could not be checked.",
		French:  "`apply` refusé : la permission de @%s sur ce dépôt n'a pas pu être vérifiée.",
	},
	PermissionTooLow: {
		English: "`apply` requires write, maintain or admin permission; @%s has `%s`.",
		French:  "`apply` exige la permission write, maintain ou admin ; @%s a `%s`.",
	},
	LoadingPullRequestFailed: {
		English: "loading the pull request failed: `%s`",
		French:  "le chargement de la demande de tirage a échoué : `%s`",
	},
	LoadingConfigFailed: {
		English: "loading config failed: `%s`",
		French:  "le chargement de la configuration a échoué : `%s`",
	},
	ReconcileFailed: {
		English: "reconcile failed: `%s`",
		French:  "la réconciliation a échoué : `%s`",
	},
	HelpTitle: {
		English: "**%s** commands:",
		French:  "Commandes de **%s** :",
	},
	HelpRecheck: {
		English: "`@%s recheck` (alias `diff`) — dry-run this pull request's head and refresh the diff comment.",
		French:  "`@%s recheck` (alias `diff`) — lance une simulation sur la tête de cette demande de tirage et actualise le commentaire des changements.",
	},
	HelpApply: {
		English: "`@%s apply` — apply the default branch's configuration now. Requires write, maintain or admin permission.",
		French:  "`@%s apply` — applique maintenant la configuration de la branche par défaut. Exige la permission write, maintain ou admin.",
	},
	HelpHelp: {
		English: "`@%s help` — show this message.",
		French:  "`@%s help` — affiche ce message.",
	},

	CheckTitleNoSettingsChanges: {
		English: "No settings changes",
		French:  "Aucun changement de paramètres",
	},
	CheckNoSettingsChangesDetail: {
		English: "This pull request changes no file under `.github/settings/`, so repo-settings ran no dry run.",
		French:  "Cette demande de tirage ne modifie aucun fichier sous `.github/settings/`, donc repo-settings n'a lancé aucune simulation.",
	},
	CheckTitleRefusedFork: {
		English: "Refused: settings changes from a fork",
		French:  "Refusée : changements de paramètres depuis un fork",
	},
	CheckTitleRefusedAuthor: {
		English: "Refused: author below write permission",
		French:  "Refusée : auteur sous la permission write",
	},
	CheckTitleRefusedNoTrust: {
		English: "Refused: could not verify the pull request",
		French:  "Refusée : impossible de vérifier la demande de tirage",
	},
	CheckRefusedDetail: {
		English: "repo-settings accepts a settings change only from a pull request opened from a branch of this repository by a user with write, maintain or admin permission. It read no live setting and refuses this pull request, and no re-run or command changes that: a maintainer who wants this change opens it again from a branch of this repository.",
		French:  "repo-settings n'accepte un changement de paramètres que d'une demande de tirage ouverte depuis une branche de ce dépôt par un utilisateur ayant la permission write, maintain ou admin. Il n'a lu aucun paramètre en vigueur et refuse cette demande de tirage, et aucune relance ni commande n'y change rien : un responsable qui veut ce changement l'ouvre de nouveau depuis une branche de ce dépôt.",
	},
	CheckTitleSettingsMatch: {
		English: "Settings already match",
		French:  "Les paramètres correspondent déjà",
	},
	CheckTitleChangesOnMerge: {
		English: "%d change(s) apply on merge",
		French:  "%d changement(s) s'appliqueront à la fusion",
	},
	CheckTitleBlocked: {
		English: "Settings cannot apply",
		French:  "Les paramètres ne peuvent pas s'appliquer",
	},
	CheckTitleInvalid: {
		English: "Invalid settings",
		French:  "Paramètres invalides",
	},
	CheckTitleUnfinished: {
		English: "Dry run could not finish",
		French:  "La simulation n'a pas pu se terminer",
	},
	CheckUnfinishedDetail: {
		English: "repo-settings could not check this pull request (trace ID `%s`). Re-run this check, or comment `@%s recheck`.",
		French:  "repo-settings n'a pas pu vérifier cette demande de tirage (identifiant de trace `%s`). Relancez cette vérification, ou commentez `@%s recheck`.",
	},
	CheckSummaryCut: {
		English: "This report is cut at GitHub's size limit.",
		French:  "Ce rapport est coupé à la limite de taille de GitHub.",
	},
	CheckSummaryCutLink: {
		English: "Read it in full in the [pull request comment](%s).",
		French:  "Lisez-le en entier dans le [commentaire de la demande de tirage](%s).",
	},
	VerdictNoSettingsChanges: {
		English: "repo-settings — no settings changes",
		French:  "repo-settings — aucun changement de paramètres",
	},

	HelpBodyMalformed: {
		English: "The request body is not a JSON object this endpoint accepts, or it is larger than 1 MiB. Send the fields the API reference lists for this endpoint: https://depthmark.github.io/repositories-settings/reference/api/#endpoints",
		French:  "Le corps de la requête n'est pas un objet JSON que cet appel accepte, ou il dépasse 1 Mio. Envoyez les champs que la référence de l'API indique pour cet appel : https://depthmark.github.io/repositories-settings/fr/reference/api/#endpoints",
	},
	HelpRepositoryRequired: {
		English: "The request names no repository. Set both `owner` and `repo` in the JSON body.",
		French:  "La requête ne nomme aucun dépôt. Renseignez `owner` et `repo` dans le corps JSON.",
	},
	HelpUnauthenticated: {
		English: "The request carries no credential this server accepts. Send a GitHub Actions OIDC token whose audience is `OIDC_AUDIENCE`, or the static `API_TOKEN`, as a Bearer token in the `Authorization` header.",
		French:  "La requête ne porte aucun identifiant que ce serveur accepte. Envoyez un jeton OIDC de GitHub Actions dont l'audience est `OIDC_AUDIENCE`, ou le jeton statique `API_TOKEN`, comme jeton Bearer dans l'en-tête `Authorization`.",
	},
	HelpRepositoryOutOfScope: {
		English: "This credential is scoped to `%s` and cannot act on another repository. Name that repository, or call from a workflow in the repository you name.",
		French:  "Cet identifiant est limité à `%s` et ne peut pas agir sur un autre dépôt. Nommez ce dépôt, ou appelez depuis un workflow du dépôt que vous nommez.",
	},
	HelpApplyEventNotAllowed: {
		English: "This workflow event may only request dry runs. Apply from a `push`, `workflow_dispatch` or `schedule` run on the default branch, or set `dry_run` to `true`.",
		French:  "Cet événement de workflow ne peut demander que des simulations. Appliquez depuis une exécution `push`, `workflow_dispatch` ou `schedule` sur la branche par défaut, ou mettez `dry_run` à `true`.",
	},
	HelpApplyRefNotAllowed: {
		English: "An apply needs a token minted on the repository's current default branch, whose repository and owner IDs match GitHub's. Run the workflow on the default branch, or set `dry_run` to `true`.",
		French:  "Une application exige un jeton émis sur la branche par défaut actuelle du dépôt, dont les identifiants de dépôt et de propriétaire correspondent à ceux de GitHub. Lancez le workflow sur la branche par défaut, ou mettez `dry_run` à `true`.",
	},
	HelpRepositoryUnverifiable: {
		English: "GitHub did not confirm the repository's identity and default branch, so the apply was refused. Retry later, and give the operator the `trace_id` if it keeps failing.",
		French:  "GitHub n'a pas confirmé l'identité et la branche par défaut du dépôt : l'application est refusée. Réessayez plus tard, et donnez le `trace_id` à l'opérateur si l'échec se répète.",
	},
	HelpSettingsInvalid: {
		English: "The repository's `.github/settings/` files do not load. Send them to `POST /api/validate` to see each issue by file.",
		French:  "Les fichiers `.github/settings/` du dépôt ne se chargent pas. Envoyez-les à `POST /api/validate` pour voir chaque problème par fichier.",
	},
	HelpMetricsUnauthenticated: {
		English: "This endpoint needs the operator's `METRICS_AUTH_TOKEN` as a Bearer token in the `Authorization` header. Scrape it with the same token the operator configured.",
		French:  "Cet appel exige le `METRICS_AUTH_TOKEN` de l'opérateur comme jeton Bearer dans l'en-tête `Authorization`. Collectez-le avec le même jeton que l'opérateur a configuré.",
	},
	HelpInternalError: {
		English: "The server could not finish this request. Retry, and give the operator the `trace_id` if it fails again.",
		French:  "Le serveur n'a pas pu terminer cette requête. Réessayez, et donnez le `trace_id` à l'opérateur si l'échec se répète.",
	},

	IssueAtLineAndPath: {English: "line %d: %s: %s", French: "ligne %d : %s : %s"},
	IssueAtLine:        {English: "line %d: %s", French: "ligne %d : %s"},
	IssueAtPath:        {English: "%s: %s", French: "%s : %s"},
	IssueSyntax: {
		English: "the YAML does not parse: %s. Fix its syntax.",
		French:  "le YAML ne se lit pas : %s. Corrigez sa syntaxe.",
	},
	IssueDocuments: {
		English: "the file holds more than one YAML document. Keep the first, and remove the `---` line that starts the next.",
		French:  "le fichier contient plus d'un document YAML. Gardez le premier, et retirez la ligne `---` qui ouvre le suivant.",
	},
	IssueUnknownField: {
		English: "is not a field this file accepts. Check its spelling in the settings reference, or remove it.",
		French:  "n'est pas un champ que ce fichier accepte. Vérifiez son orthographe dans la référence des paramètres, ou retirez-le.",
	},
	IssueDuplicateKey: {
		English: "is set twice in the same mapping, first on line %s. Keep one.",
		French:  "est défini deux fois dans le même mappage, d'abord à la ligne %s. Gardez-en un.",
	},
	IssueType: {
		English: "has type %s, where %s is expected.",
		French:  "est de type %s, alors que le type %s est attendu.",
	},
	IssueTypeOneOf: {
		English: "has type %s, where one of %s is expected.",
		French:  "est de type %s, alors que l'un des types %s est attendu.",
	},
	IssueBoolean: {
		English: "must be `true` or `false`, not %s.",
		French:  "doit valoir `true` ou `false`, pas %s.",
	},
	IssueRequired: {
		English: "is required and has no value. Set one.",
		French:  "est obligatoire et n'a pas de valeur. Renseignez-en une.",
	},
	IssueEnum: {
		English: "must be one of %s, not %s.",
		French:  "doit valoir l'une de ces valeurs : %s, pas %s.",
	},
	IssueRangeBetween: {
		English: "must be between %s and %s, not %s.",
		French:  "doit être compris entre %s et %s, pas %s.",
	},
	IssueRangeMin: {
		English: "must be at least %s, not %s.",
		French:  "doit valoir au moins %s, pas %s.",
	},
	IssueRangeMax: {
		English: "must be at most %s, not %s.",
		French:  "doit valoir au plus %s, pas %s.",
	},
	IssueLength: {
		English: "must be at most %s characters long, and it has %s.",
		French:  "doit compter au plus %s caractères, et il en compte %s.",
	},
	IssuePattern: {
		English: "must match the pattern %s, and %s does not.",
		French:  "doit correspondre au motif %s, ce que %s ne fait pas.",
	},
	IssueMinItems: {
		English: "needs at least %s entry(ies), and it has %s.",
		French:  "doit contenir au moins %s entrée(s), et il en a %s.",
	},
	IssueMaxItems: {
		English: "takes at most %s entry(ies), and it has %s.",
		French:  "accepte au plus %s entrée(s), et il en a %s.",
	},
	IssueUnique: {
		English: "repeats %s, already used on line %s. Each entry of %s needs its own %s.",
		French:  "répète %s, déjà utilisé à la ligne %s. Chaque entrée de %s doit avoir son propre %s.",
	},
	IssueURL: {
		English: "must be an absolute URL such as `https://example.com`, not %s.",
		French:  "doit être une URL absolue comme `https://example.com`, pas %s.",
	},
	IssueURLHTTP: {
		English: "must be an `http` or `https` URL, not %s.",
		French:  "doit être une URL `http` ou `https`, pas %s.",
	},
	IssueContains: {
		English: "must contain %s, and %s does not.",
		French:  "doit contenir %s, ce que %s ne fait pas.",
	},
	IssueUnsupported: {
		English: "is not supported yet: this service does not apply it. Remove the key.",
		French:  "n'est pas encore pris en charge : ce service ne l'applique pas. Retirez la clé.",
	},
	IssueUnsupportedEnvironmentVariables: {
		English: "is not supported yet: this service does not apply environment variables. Declare them in `variables.yml`, or remove the key.",
		French:  "n'est pas encore pris en charge : ce service n'applique pas les variables d'environnement. Déclarez-les dans `variables.yml`, ou retirez la clé.",
	},
	IssueUnsupportedEnvironmentSecrets: {
		English: "is not supported yet: this service does not apply environment secrets. Remove the key.",
		French:  "n'est pas encore pris en charge : ce service n'applique pas les secrets d'environnement. Retirez la clé.",
	},
	IssueUnsupportedBranchPolicies: {
		English: "is not supported yet: named branch policies are not applied. Set `custom_branch_policies` and add the patterns in the GitHub UI, or remove the key.",
		French:  "n'est pas encore pris en charge : les politiques de branche nommées ne sont pas appliquées. Activez `custom_branch_policies` et ajoutez les motifs dans l'interface de GitHub, ou retirez la clé.",
	},
	IssueUnsupportedWebhookSecretRef: {
		English: "is not supported yet: this service does not apply the webhook secret. Remove the key, or set the secret by hand.",
		French:  "n'est pas encore pris en charge : ce service n'applique pas le secret du webhook. Retirez la clé, ou définissez le secret à la main.",
	},
	IssueUnsupportedDeployKeyRef: {
		English: "is not supported yet: this service has no secret store to resolve a reference against. Put the public key in `key`, or add the key in the GitHub UI.",
		French:  "n'est pas encore pris en charge : ce service n'a pas de coffre de secrets où résoudre une référence. Mettez la clé publique dans `key`, ou ajoutez la clé dans l'interface de GitHub.",
	},
	IssueUnknownFile: {
		English: "This is not a settings file repo-settings reads. Rename it to a file the settings reference lists, or move it out of `.github/settings/`.",
		French:  "Ce n'est pas un fichier de paramètres que repo-settings lit. Renommez-le comme un fichier de la référence des paramètres, ou sortez-le de `.github/settings/`.",
	},
	IssuePathSegment: {
		English: "must be a single folder name, not %s, since it names the folder that holds this suborg's settings.",
		French:  "doit être un seul nom de dossier, pas %s, car il nomme le dossier qui contient les paramètres de cette sous-organisation.",
	},
}
