package config

// File envelopes — what each YAML file under .github/settings/ looks like.
// Loader reads into one of these per filename, then folds the inner config
// into Settings.

type RepoFile struct {
	Version    int         `yaml:"_version" check:"required,enum=1"`
	Repository *RepoConfig `yaml:"repository,omitempty"`
	Topics     *[]string   `yaml:"topics,omitempty" check:"maxitems=20,dive,maxlen=50,pattern=^[a-z0-9][a-z0-9-]*$"`
}

type TeamsFile struct {
	Version int          `yaml:"_version" check:"required,enum=1"`
	Teams   []TeamAccess `yaml:"teams" check:"required,minitems=1,unique=slug"`
}

type RulesetsFile struct {
	Version  int       `yaml:"_version" check:"required,enum=1"`
	Rulesets []Ruleset `yaml:"rulesets" check:"required,minitems=1,unique=name"`
}

type EnvironmentsFile struct {
	Version      int           `yaml:"_version" check:"required,enum=1"`
	Environments []Environment `yaml:"environments" check:"required,minitems=1,unique=name"`
}

type WebhooksFile struct {
	Version  int       `yaml:"_version" check:"required,enum=1"`
	Webhooks []Webhook `yaml:"webhooks" check:"required,minitems=1,unique=url"`
}

type AutolinksFile struct {
	Version   int        `yaml:"_version" check:"required,enum=1"`
	Autolinks []Autolink `yaml:"autolinks" check:"required,minitems=1,unique=key_prefix"`
}

type ActionsFile struct {
	Version int           `yaml:"_version" check:"required,enum=1"`
	Actions ActionsConfig `yaml:"actions"`
}

type SecurityFile struct {
	Version  int            `yaml:"_version" check:"required,enum=1"`
	Security SecurityConfig `yaml:"security"`
}

type PagesFile struct {
	Version int         `yaml:"_version" check:"required,enum=1"`
	Pages   PagesConfig `yaml:"pages"`
}

type SecretsFile struct {
	Version           int         `yaml:"_version" check:"required,enum=1"`
	RepositorySecrets []SecretRef `yaml:"repository_secrets" check:"required,minitems=1,unique=name"`
}

type VariablesFile struct {
	Version   int        `yaml:"_version" check:"required,enum=1"`
	Variables []Variable `yaml:"variables" check:"required,minitems=1,unique=name"`
}

type DeployKeysFile struct {
	Version    int         `yaml:"_version" check:"required,enum=1"`
	DeployKeys []DeployKey `yaml:"deploy_keys" check:"required,minitems=1,unique=title"`
}

type CustomPropertiesFile struct {
	Version          int            `yaml:"_version" check:"required,enum=1"`
	CustomProperties map[string]any `yaml:"custom_properties" check:"required,minitems=1,dive,types=string|boolean|[string]"`
}

type CollaboratorsFile struct {
	Version       int            `yaml:"_version" check:"required,enum=1"`
	Collaborators []Collaborator `yaml:"collaborators" check:"required,minitems=1,unique=username"`
}

type BranchesFile struct {
	Version  int                `yaml:"_version" check:"required,enum=1"`
	Branches []BranchProtection `yaml:"branches" check:"required,minitems=1,unique=pattern"`
}

// FileNames is the canonical list of settings files; ConfigKeys returns the
// matching applier keys. SettingsDirPrefix is where they live in a repo.
const SettingsDirPrefix = ".github/settings/"

var FileNames = []string{
	"repo.yml",
	"teams.yml",
	"rulesets.yml",
	"branches.yml",
	"environments.yml",
	"webhooks.yml",
	"autolinks.yml",
	"actions.yml",
	"security.yml",
	"pages.yml",
	"secrets.yml",
	"variables.yml",
	"deploy-keys.yml",
	"custom-properties.yml",
	"collaborators.yml",
}
