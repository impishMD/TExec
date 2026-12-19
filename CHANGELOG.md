# Changelog

## Unreleased

## v1.8.0

- Mark Ansible debug messages with `texec_notify` to highlight them in the task log and open the Messages list from a run or its status.
- Insert `{{ task.debug }}` into Telegram result templates and `{{ source.debug }}` into workflow notifications and approval requests. Existing templates stay unchanged.
- Query tagged output with `?debug=true` using the existing task log permissions. The database migration adds a flag and an index to task output.
- Helm chart 1.8.0 deploys TExec v1.8.0. Update remote runners and job images as well.

[English release notes](release-notes/en/v1.8.0.md) · [Русский](release-notes/ru/v1.8.0.md)

## v1.7.0

- Added a multiline description field to task template forms. Hover over a template name, run number or workflow task to read the description.
- Kept the shared description separate from individual run messages.
- Preserved descriptions when updating other template fields. Description-only updates are audited and reject missing or invalid values.
- Helm chart 1.7.0 deploys TExec v1.7.0 with existing values.

[English release notes](release-notes/en/v1.7.0.md) · [Русский](release-notes/ru/v1.7.0.md)

## v1.6.0

- Updated Go, Node.js, Alpine, the automation tools, web dependencies, Swagger UI and CI actions. Docker builds verify the Terraform, OpenTofu and Terragrunt downloads for both architectures.
- Fixed hangs on silent Terraform initialization and lost default plan arguments. Added Terragrunt 1.x forwarding and protected existing local backend files.
- Preserved final task statuses and original start times across approvals. Discarded stale statistics responses and corrected application update detection.
- Updated the Helm chart to 1.6.0. Review the toolchain changes before upgrading runners.

[English release notes](release-notes/en/v1.6.0.md) · [Русский](release-notes/ru/v1.6.0.md)

## v1.5.0

- Added an optional Topic ID to project Telegram settings for task results, workflow notifications and approval alerts.
- Notification tests use the unsaved topic from the form; global bot credential tests also accept a temporary Topic ID.
- Preserved existing delivery behavior when the Topic ID is empty, without a database schema migration or new deployment settings.
- Helm chart 1.5.0 deploys TExec v1.5.0 with compatible existing values.

[English release notes](release-notes/en/v1.5.0.md) · [Русский](release-notes/ru/v1.5.0.md)

## v1.4.1

- Fixed empty task status charts on PostgreSQL/MySQL by matching timestamp-formatted API dates to their calendar day in both project and template statistics.
- Corrected template detail labels for scripts, infrastructure directories and workspaces; hide inventories for applications that do not use them.
- Helm chart 1.4.1 deploys TExec v1.4.1 with compatible existing values.

[English release notes](release-notes/en/v1.4.1.md) · [Русский](release-notes/ru/v1.4.1.md)

## v1.4.0

- Added ten appearance palettes and three higher-contrast options, each with light and dark variants.
- Added a global default under Management → General settings → Appearance and personal overrides under Account → Appearance, stored in the database.
- Personal Default inherits the global palette; the global Default retains the original TExec appearance.
- Applied palettes to login, navigation, controls, charts and workflows while preserving the independent light/dark switch.
- Matched the TExec logo, wordmark and browser favicon to the active palette and light/dark mode.
- Helm chart 1.4.0 deploys TExec v1.4.0 with compatible existing values.

[English release notes](release-notes/en/v1.4.0.md) · [Русский](release-notes/ru/v1.4.0.md)

## v1.3.0

- Added schedule timezone configuration in General settings, stored in the database.
- Environment and configuration-file overrides take precedence over the saved timezone and make the setting read-only, with an explanation.
- Fixed schedule enabled controls and added a label to the schedule state column.
- Fixed daily task statistics: failed and stopped tasks without a start time are counted, and status bars stack correctly.
- Improved chart readability in dark mode and removed misleading times from daily tooltips.
- Corrected the launch prompt label to Workspace for Terraform, OpenTofu and Terragrunt.
- Added lightweight checks for pull requests into dev; full validation runs on release branches.

Upgrade note: without an explicit timezone setting, schedules now use the server's system timezone instead of UTC. In Docker, this is the container's timezone. To preserve UTC scheduling, explicitly configure UTC.

Timezone priority: TEXEC_SCHEDULE_TIMEZONE > schedule.timezone in the configuration file > database setting > system timezone.

Container images are published to Docker Hub and GHCR for linux/amd64 and linux/arm64. Helm chart 1.3.0 is published separately.

[Русский](https://github.com/impishMD/TExec/blob/v1.3.0/release-notes/ru/v1.3.0.md)

## v1.2.0

- Customize project task success and error notifications per channel, starting with Telegram.
- Preview messages with task variables, completion date/time and a shortened error summary.
- Reset each template to the current interface language; saved text keeps its language across account changes.
- Configure Telegram through General and Message templates tabs with one save and test action; disabled channels also disable their template controls.
- Preserve channel message templates in project backups and imports without exporting notification credentials.
- Helm chart 1.2.0 deploys TExec v1.2.0.

[English release notes](release-notes/en/v1.2.0.md) · [Русский](release-notes/ru/v1.2.0.md)

## v1.1.0

- Workflow notification nodes and approval alerts with Telegram delivery, message variables, previews and delivery history.
- Persistent notification queue with retries and configurable delivery failure behavior.
- Improved workflow editor and run headers: readable names, statuses, revision numbers and counters.
- Repository file suggestions for Ansible inventories, including YAML, INI and extensionless files, with manual path entry.
- Releases from `release/*` branches reuse successful CI for the tagged commit.
- Helm chart 1.1.0 deploys TExec v1.1.0.

[English release notes](release-notes/en/v1.1.0.md) · [Русский](release-notes/ru/v1.1.0.md)

## v1.0.0

First TExec release. TExec is an independent fork of Semaphore UI.

- Automation for Ansible, Terraform, OpenTofu, Terragrunt and scripts.
- Projects, inventories, repositories, credentials, templates, workflows and schedules.
- Personal and project API tokens, role-based access, OIDC, LDAP and two-factor authentication.
- Execution logs, audit events and notification settings.
- Linux/macOS binaries, DEB/RPM packages, multi-platform containers and Helm chart 1.0.0.

[English release notes](release-notes/en/v1.0.0.md) · [Русский](release-notes/ru/v1.0.0.md)
