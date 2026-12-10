## :large_blue_circle: repo-settings — 3 change(s) ready to apply

**1 add · 1 modify · 1 remove**  ·  1 skipped by operator policy

<details open>
<summary>:warning: 1 section(s) disabled by operator policy</summary>

These sections are configured in this repo but the deployment operator has disabled them. The YAML stays in place; reconciliation will resume if the operator re-enables the lane.

| Resource | Reason |
|----------|--------|
| `secrets` | disabled by DISABLED_RESOURCES |

</details>

<details>
<summary>:warning: 1 org policy warning(s)</summary>

These do not block the apply today.

| Field | Policy | Reason |
|-------|--------|--------|
| `repository.visibility` | `locked` | the org will lock visibility on 2027-01-01 |

</details>

<details open>
<summary>What's changing</summary>

**4 resource(s) inspected** — 1 add · 1 modify · 1 remove · 1 unchanged

<details open>
<summary>➖ Remove (1)</summary>

- `rulesets.legacy`
  | Field | Change |
  |-------|--------|
  | `enforcement` | `"active"` |


</details>

<details open>
<summary>✏️ Modify (1)</summary>

- `repository`
  | Field | Change |
  |-------|--------|
  | `description` | `"old"` → `"Settings for <team>"` |


</details>

<details open>
<summary>➕ Add (1)</summary>

- `teams.platform`
  | Field | Change |
  |-------|--------|
  | `permission` | `"push"` |


</details>

<details>
<summary>✅ 1 unchanged</summary>

- `autolinks.JIRA-`

</details>


</details>

> Merge this pull request to apply these changes, or comment `recheck` to refresh.
