package reconciler

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Depthmark/repositories-settings/internal/applier"
	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/diff"
)

// FormatReportMarkdown renders a Report into the full PR-comment /
// /api/check `summary` body. Order favours visibility of the things
// that change behaviour silently:
//
//  1. Verdict line — H2 with human status + counts
//  2. ⚠️ Disabled by operator policy — TOP, open by default, so a
//     user whose secrets/pages YAML is being silently ignored sees
//     the warning before they scroll into the diff
//  3. Org policy violations — what the org refused, and why
//  4. Errors / Not allowed — open by default (action required)
//  5. What's changing — the per-resource diff
//  6. Merge hint — one-liner saying a merge applies the changes
//
// Every section is wrapped in <details> so a reviewer can collapse
// any of them; the warning and error sections default to open since
// they require action, the diff parent is open, and the per-action
// sub-sections inside the diff (Remove/Modify/Add/Unchanged) are
// each collapsible too — collapsed by default for Unchanged because
// it can grow long when most config is steady-state.
//
// This formatter is shared between /api/check and the bot's sticky
// PR comment, so both surfaces look identical. Its words come from the
// catalog in lang; resource names, fields, values and reasons stay as
// they are (ADR 0003).
func FormatReportMarkdown(rep *Report, lang catalog.Language) string {
	if rep == nil {
		return ""
	}
	blocked := blockedFromApplied(rep.Applied)
	skipped := skippedFromApplied(rep.Applied)
	createN, updateN, deleteN, _ := countDiffs(rep.Diffs)
	totalChanges := createN + updateN + deleteN

	var b strings.Builder

	// 1. Verdict — first line a reviewer reads.
	writeVerdict(&b, lang, rep, blocked, skipped, totalChanges, createN, updateN, deleteN)

	// 2. Operator-disabled lanes — TOP, with warning emoji. Promoted
	// from "informational footer" to "top warning" because silently
	// ignoring a configured section is exactly the failure mode this
	// section exists to surface — burying it lost the point.
	if len(skipped) > 0 {
		fmt.Fprintf(&b, "<details open>\n<summary>:warning: %s</summary>\n\n", lang.Text(catalog.SkippedSummary, len(skipped)))
		b.WriteString(lang.Text(catalog.SkippedDetail) + "\n\n")
		writeSkippedTable(&b, lang, skipped)
		b.WriteString("\n</details>\n\n")
	}

	// 3. Org policy. A refused run never reached a lane, so its
	// violations are the only thing to report — and even on a run that
	// went ahead, warnings belong here where the reader can see the
	// policy tightening coming.
	if len(rep.Violations) > 0 {
		writeViolations(&b, lang, rep)
	}

	// 4. Errors — open by default, these block the apply and require
	// action. A policy refusal already rendered its own section above,
	// and the synthetic Results behind it would only repeat it.
	if len(blocked) > 0 && !rep.Blocked {
		fmt.Fprintf(&b, "<details open>\n<summary>:no_entry: %s</summary>\n\n", lang.Text(catalog.ErrorsSummary, len(blocked)))
		b.WriteString(lang.Text(catalog.ErrorsDetail) + "\n\n")
		writeBlockedTable(&b, lang, blocked)
		b.WriteString("\n</details>\n\n")
	}

	// 5. The diff — the actual changes the reviewer is approving.
	// Wrapped in <details open> so it can be collapsed for runs where
	// the user only cares about the verdict + warnings above. A refused
	// run computed no diff, so there is nothing to show.
	if !rep.Blocked {
		fmt.Fprintf(&b, "<details open>\n<summary>%s</summary>\n\n", lang.Text(catalog.ChangesSummary))
		b.WriteString(diff.FormatMarkdown(rep.Diffs, lang))
		b.WriteString("\n</details>\n\n")
	}

	// 6. Merge hint — only meaningful when there's something to apply
	// and nothing's blocking. Errors take priority; in that state the
	// hint would be misleading (the merge would re-fail). No comment
	// applies settings, so the hint points at the merge (ADR 0005).
	if rep.DryRun && totalChanges > 0 && len(blocked) == 0 && !rep.Blocked {
		b.WriteString("> " + lang.Text(catalog.MergeHint) + "\n")
	}

	return b.String()
}

// writeVerdict emits the H2 line summarising the entire run. The
// phrasing depends on three axes — DryRun, has-errors, has-changes —
// and chooses the verb tense and adjective accordingly. Subtotals
// follow on the next line so the reader has full breakdown without
// scrolling.
func writeVerdict(b *strings.Builder, lang catalog.Language, rep *Report, blocked, skipped []blockedEntry, totalChanges, createN, updateN, deleteN int) {
	switch {
	case rep.Blocked:
		fmt.Fprintf(b, "## :no_entry: %s\n\n", lang.Text(catalog.VerdictRefused, countSeverity(rep.Violations, config.SevError)))
		b.WriteString(lang.Text(catalog.VerdictRefusedDetail) + "\n\n")
		return
	case len(blocked) > 0:
		fmt.Fprintf(b, "## :rotating_light: %s\n\n", lang.Text(catalog.VerdictBlocked, len(blocked)))
	case totalChanges == 0 && rep.DryRun:
		fmt.Fprintf(b, "## :white_check_mark: %s\n\n", lang.Text(catalog.VerdictNoChanges))
	case totalChanges == 0:
		fmt.Fprintf(b, "## :white_check_mark: %s\n\n", lang.Text(catalog.VerdictAppliedNoChanges))
	case rep.DryRun:
		fmt.Fprintf(b, "## :large_blue_circle: %s\n\n", lang.Text(catalog.VerdictReady, totalChanges))
	default:
		fmt.Fprintf(b, "## :white_check_mark: %s\n\n", lang.Text(catalog.VerdictApplied, totalChanges))
	}

	// Subtotal line: only printed when there's something to count.
	// Skipping when zero keeps the no-changes verdict from being
	// followed by a meaningless "0 add · 0 modify · 0 remove".
	if totalChanges > 0 {
		fmt.Fprintf(b, "**%s**", lang.Text(catalog.VerdictSubtotal, createN, updateN, deleteN))
		if len(skipped) > 0 {
			fmt.Fprintf(b, "  ·  %s", lang.Text(catalog.VerdictSkipped, len(skipped)))
		}
		b.WriteString("\n\n")
	} else if len(skipped) > 0 {
		fmt.Fprintf(b, "**%s**\n\n", lang.Text(catalog.VerdictSkipped, len(skipped)))
	}
}

// writeViolations renders the org policy verdict. Errors and warnings
// are separated because they mean different things to the reader: an
// error is why nothing happened, a warning is a heads-up that the org
// intends to refuse this later.
func writeViolations(b *strings.Builder, lang catalog.Language, rep *Report) {
	errs := filterSeverity(rep.Violations, config.SevError)
	warns := filterSeverity(rep.Violations, config.SevWarning)

	if len(errs) > 0 {
		fmt.Fprintf(b, "<details open>\n<summary>:no_entry_sign: %s</summary>\n\n", lang.Text(catalog.ViolationsSummary, len(errs)))
		b.WriteString(lang.Text(catalog.ViolationsDetail) + "\n\n")
		writeViolationTable(b, lang, errs)
		b.WriteString("\n</details>\n\n")
	}
	if len(warns) > 0 {
		fmt.Fprintf(b, "<details>\n<summary>:warning: %s</summary>\n\n", lang.Text(catalog.WarningsSummary, len(warns)))
		b.WriteString(lang.Text(catalog.WarningsDetail) + "\n\n")
		writeViolationTable(b, lang, warns)
		b.WriteString("\n</details>\n\n")
	}
}

func writeViolationTable(b *strings.Builder, lang catalog.Language, vs []config.PolicyViolation) {
	b.WriteString(lang.TableHeader("", catalog.ColumnField, catalog.ColumnPolicy, catalog.ColumnReason))
	sorted := append([]config.PolicyViolation(nil), vs...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Field != sorted[j].Field {
			return sorted[i].Field < sorted[j].Field
		}
		return sorted[i].Message < sorted[j].Message
	})
	for _, v := range sorted {
		fmt.Fprintf(b, "| `%s` | `%s` | %s |\n", v.Field, v.OrgPolicy, escapePipe(firstLine(v.Message)))
	}
}

func filterSeverity(vs []config.PolicyViolation, want config.PolicySeverity) []config.PolicyViolation {
	out := make([]config.PolicyViolation, 0, len(vs))
	for _, v := range vs {
		if v.Severity == want {
			out = append(out, v)
		}
	}
	return out
}

func countSeverity(vs []config.PolicyViolation, want config.PolicySeverity) int {
	return len(filterSeverity(vs, want))
}

func countDiffs(diffs []diff.Diff) (creates, updates, deletes, noops int) {
	for _, d := range diffs {
		switch d.Action {
		case diff.Create:
			creates++
		case diff.Update:
			updates++
		case diff.Delete:
			deletes++
		case diff.Noop:
			noops++
		}
	}
	return
}

// blockedEntry summarises one failed lane Result for the "Errors"
// section. Sorted by Resource so reruns produce stable output.
type blockedEntry struct {
	Resource string
	Action   applier.Action
	Reason   string
}

// blockedFromApplied collects every Result whose Success is false.
// Operator-disabled lanes are emitted as Skipped+Success=true, so
// they don't appear here — they get their own section.
func blockedFromApplied(rs []applier.Result) []blockedEntry {
	out := make([]blockedEntry, 0, len(rs))
	for _, r := range rs {
		if r.Success {
			continue
		}
		out = append(out, blockedEntry{
			Resource: r.Resource,
			Action:   r.Action,
			Reason:   firstLine(r.Error),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Resource != out[j].Resource {
			return out[i].Resource < out[j].Resource
		}
		return out[i].Reason < out[j].Reason
	})
	return out
}

// skippedFromApplied collects every Skipped/Success=true Result.
func skippedFromApplied(rs []applier.Result) []blockedEntry {
	out := make([]blockedEntry, 0, len(rs))
	for _, r := range rs {
		if r.Action != applier.Skipped || !r.Success {
			continue
		}
		out = append(out, blockedEntry{
			Resource: r.Resource,
			Action:   r.Action,
			Reason:   firstLine(r.Error),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Resource < out[j].Resource })
	return out
}

func writeSkippedTable(b *strings.Builder, lang catalog.Language, entries []blockedEntry) {
	b.WriteString(lang.TableHeader("", catalog.ColumnResource, catalog.ColumnReason))
	for _, e := range entries {
		fmt.Fprintf(b, "| `%s` | %s |\n", e.Resource, escapePipe(e.Reason))
	}
}

func writeBlockedTable(b *strings.Builder, lang catalog.Language, entries []blockedEntry) {
	b.WriteString(lang.TableHeader("", catalog.ColumnResource, catalog.ColumnAttempted, catalog.ColumnReason))
	for _, e := range entries {
		fmt.Fprintf(b, "| `%s` | %s | %s |\n", e.Resource, e.Action, escapePipe(e.Reason))
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func escapePipe(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
