# ACP agents

Tasking acts as an ACP client and starts configured external agent processes. Configure agents under `agents` as shown in [Configuration](configuration.md). `command` is required; `args`, `cwd`, `env`, `allow_read`, `allow_write`, and `allow_terminal` are optional. Environment references in `cwd` and `env` values are expanded when configuration is loaded.

In Settings, the **Agents** selector opens a structured editor without raw YAML editing, with changes applied through the same **Apply session** or **Save** action as other preferences.

- **Adding and editing entries**: **Add agent** creates an entry; selecting an existing agent opens its name, command, arguments, working directory, environment, and permission switches, with Save, Duplicate, and Delete actions.
- **Deleting entries**: **Delete** removes the agent from the configuration file of the selected scope on Save; agents defined in other layers stay inherited.
- **List display**: Entries are name-sorted and show the command and configuration source.
- **Environment variables**: Environment entries use one unique `KEY=VALUE` pair per line. Project scope rejects secret literals; use exact environment references such as `$API_TOKEN`.

The `allow_*` options advertise filesystem and terminal capabilities to the agent. Requests still require an Allow/Deny decision in the TUI. File access is confined to the project root, including checks for symlink escapes. Closing or cancelling a session also cancels associated operations and cleans up the agent process.

Press `A` on a selected entity to start an agent. A single configured agent starts immediately; multiple agents open a name-sorted selection list. The prompt includes the selected entity, its ancestors, direct children, and dependencies. Tasking also supplies an MCP server running the current executable with `tasking --root <project-root> mcp`, allowing the agent to call `tasking_pick_work` and the other Tasking tools.

