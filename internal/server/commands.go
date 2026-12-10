package server

import (
	"regexp"
	"strings"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
)

// Command is one of the verbs the bot understands when mentioned in a
// PR comment. Empty string means "no command found in this comment".
// No command writes settings: they reach GitHub only when the default
// branch changes, so a comment can never apply anything (ADR 0005).
type Command string

const (
	CmdNone    Command = ""
	CmdRecheck Command = "recheck" // re-run dry-run, refresh the diff comment
	CmdDiff    Command = "diff"    // alias of recheck
	CmdHelp    Command = "help"    // post the command list
)

// ParsedCommand is the result of scanning a comment body. Slug is the
// lowercase mention that triggered the parse (without the leading @);
// it's empty for slash-command form.
type ParsedCommand struct {
	Command Command
	Slug    string
}

// ParseComment scans body for either an @-mention of botSlug followed
// by a verb, or a slash command "/<botSlug> <verb>" or just "/<verb>"
// when botSlug is empty.
//
// Recognized forms (case-insensitive):
//
//	@<botSlug> recheck
//	/<botSlug> recheck
//	/repo-settings recheck
//
// Anything before the trigger is ignored, so quoting prior comments
// doesn't accidentally re-fire a command. The first trigger line wins; a
// trigger with no verb, or with an unknown one such as the removed
// "apply", returns CmdHelp.
func ParseComment(body, botSlug string) ParsedCommand {
	if body == "" {
		return ParsedCommand{}
	}
	slug := strings.ToLower(strings.TrimSpace(botSlug))
	// Patterns are restricted to start-of-line (after optional whitespace)
	// to avoid firing on quoted markdown like "> @bot recheck".
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ">") {
			continue
		}
		if cmd, found := matchTrigger(trimmed, slug); found {
			return cmd
		}
	}
	return ParsedCommand{}
}

var verbRE = regexp.MustCompile(`(?i)^(recheck|diff|help)\b`)

// matchTrigger returns the command word that follows an @-mention or
// slash invocation of slug. Tolerates a colon and one or more spaces
// between the trigger and the verb ("@bot: apply").
func matchTrigger(line, slug string) (ParsedCommand, bool) {
	low := strings.ToLower(line)
	rest := ""
	switch {
	case slug != "" && strings.HasPrefix(low, "@"+slug):
		rest = line[len("@"+slug):]
	case slug != "" && strings.HasPrefix(low, "/"+slug):
		rest = line[len("/"+slug):]
	case strings.HasPrefix(low, "/repo-settings"):
		rest = line[len("/repo-settings"):]
	default:
		return ParsedCommand{}, false
	}
	rest = strings.TrimLeft(rest, ": \t")
	m := verbRE.FindString(rest)
	if m == "" {
		// Triggered but no verb — caller may want to reply with help.
		return ParsedCommand{Slug: slug, Command: CmdHelp}, true
	}
	return ParsedCommand{Slug: slug, Command: normalizeVerb(m)}, true
}

func normalizeVerb(s string) Command {
	switch strings.ToLower(s) {
	case "recheck", "diff":
		return CmdRecheck // diff is an alias
	case "help":
		return CmdHelp
	}
	return CmdNone
}

// CanWrite reports whether a repository permission is write or above. It
// reads GitHub's base role, where maintain maps to write and triage to
// read, so a custom role built on write passes and one built on read
// does not.
func CanWrite(p ghclient.RepoPermission) bool {
	return p.Permission == "admin" || p.Permission == "write"
}

// HelpMarkdown is what the bot replies when asked for help or when an
// unrecognized verb follows a valid trigger, such as the removed "apply",
// so it ends by saying how settings do apply. The commands stay English in
// every language, so one command set works everywhere (ADR 0003).
func HelpMarkdown(slug string, lang catalog.Language) string {
	if slug == "" {
		slug = "repo-settings"
	}
	return lang.Text(catalog.HelpTitle, slug) + "\n\n" +
		"- " + lang.Text(catalog.HelpRecheck, slug) + "\n" +
		"- " + lang.Text(catalog.HelpHelp, slug) + "\n\n" +
		lang.Text(catalog.HelpMergeApplies) + "\n"
}
