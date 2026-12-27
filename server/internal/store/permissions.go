package store

import "slices"

// Permission allows one kind of action. Every route names the one it needs
// (see access.go in internal/api).
type Permission string

const (
	PermContainersView     Permission = "containers.view"
	PermContainersLogs     Permission = "containers.logs"
	PermContainersControl  Permission = "containers.control"
	PermContainersDeploy   Permission = "containers.deploy"
	PermContainersDelete   Permission = "containers.delete"
	PermContainersTerminal Permission = "containers.terminal"

	PermKubernetesView   Permission = "kubernetes.view"
	PermKubernetesLogs   Permission = "kubernetes.logs"
	PermKubernetesManage Permission = "kubernetes.manage"

	PermServerProcesses Permission = "server.processes"
	PermServerSignal    Permission = "server.signal"
	PermServicesView    Permission = "services.view"
	PermServicesControl Permission = "services.control"
	PermServerLogs      Permission = "server.logs"
	PermServerFiles     Permission = "server.files"
	PermServerTerminal  Permission = "server.terminal"
	PermServerBrowser   Permission = "server.browser"

	PermScripts   Permission = "automation.scripts"
	PermWorkflows Permission = "automation.workflows"
	PermRules     Permission = "automation.rules"

	PermPluginsRun    Permission = "plugins.run"
	PermPluginsManage Permission = "plugins.manage"
	PermUsersManage   Permission = "users.manage"
	PermSSO           Permission = "sso.manage"
	PermSettings      Permission = "settings.manage"
	PermAlerts        Permission = "alerts.manage"
	PermCluster       Permission = "cluster.manage"
	PermUpdates       Permission = "updates.manage"
	PermAuditView     Permission = "audit.view"
)

// PermissionInfo describes a permission for the role editor.
type PermissionInfo struct {
	ID    Permission `json:"id"`
	Area  string     `json:"area"`
	Label string     `json:"label"`
	// Risk says how this one can lead to control of the whole server, for
	// those that can.
	Risk string `json:"risk,omitempty"`
}

// Permissions lists all of them, in the order the editor shows them.
// Dashboard metrics need none: everyone who can sign in sees those.
var Permissions = []PermissionInfo{
	{PermContainersView, "Containers", "See containers and images", ""},
	{PermContainersLogs, "Containers", "Read container logs, which can contain secrets", ""},
	{PermContainersControl, "Containers", "Start, stop, restart and nickname containers", ""},
	{PermContainersDeploy, "Containers", "Create, deploy and update containers, and pull images", "A new container can be given access to every file on the server."},
	{PermContainersDelete, "Containers", "Delete containers and images", ""},
	{PermContainersTerminal, "Containers", "Open a terminal in a container", "Some containers can control the server."},

	{PermKubernetesView, "Kubernetes", "See pods, deployments and services", ""},
	{PermKubernetesLogs, "Kubernetes", "Read pod logs, which can contain secrets", ""},
	{PermKubernetesManage, "Kubernetes", "Scale, restart and delete", ""},

	{PermServerProcesses, "Server", "See processes and open ports", ""},
	{PermServerSignal, "Server", "Stop processes", ""},
	{PermServicesView, "Server", "See system services", ""},
	{PermServicesControl, "Server", "Start, stop, enable and disable system services", ""},
	{PermServerLogs, "Server", "Read the system log", ""},
	{PermServerFiles, "Server", "Read files anywhere on the server", "This includes passwords and keys."},
	{PermServerTerminal, "Server", "Open a terminal on the server", "This is full control of the server."},
	{PermServerBrowser, "Server", "Use the browser that runs on the server", "It can open files and pages only the server can reach."},

	{PermScripts, "Automation", "Edit and run scripts and tests", "A script can do anything on the server."},
	{PermWorkflows, "Automation", "Edit and run workflows", "A workflow can run any command."},
	{PermRules, "Automation", "Change the built-in rules, and clean up unused containers and images", "Backups can copy any folder on the server."},

	{PermPluginsRun, "Plugins", "Run plugin actions meant for operators", ""},
	{PermPluginsManage, "Plugins", "Turn plugins on, change them and run all their actions", "Plugins run commands on the server."},

	{PermUsersManage, "Administration", "Manage users, sign-in requests and roles, up to their own permissions", ""},
	{PermSSO, "Administration", "Set up single sign-on", "Whoever chooses the sign-in provider can decide who gets in as whom."},
	{PermSettings, "Administration", "Change the appearance settings", ""},
	{PermAlerts, "Administration", "Change email alerts", ""},
	{PermCluster, "Administration", "Manage the cluster", "Another server can be given a copy of every account, or control of this one."},
	{PermUpdates, "Administration", "Update ServerDash", ""},
	{PermAuditView, "Administration", "Read and export the audit log", ""},
}

// PermissionSet is what someone may do.
type PermissionSet []Permission

func (p PermissionSet) Has(perm Permission) bool { return slices.Contains(p, perm) }

// Covers reports whether p includes everything in other.
func (p PermissionSet) Covers(other PermissionSet) bool {
	for _, o := range other {
		if !p.Has(o) {
			return false
		}
	}
	return true
}

// KnownPermissions keeps the valid ones, once each, in the usual order.
func KnownPermissions(list []Permission) PermissionSet {
	out := PermissionSet{}
	for _, info := range Permissions {
		if slices.Contains(list, info.ID) {
			out = append(out, info.ID)
		}
	}
	return out
}

func AllPermissions() PermissionSet {
	out := PermissionSet{}
	for _, info := range Permissions {
		out = append(out, info.ID)
	}
	return out
}

func viewerPermissions(more ...Permission) PermissionSet {
	return KnownPermissions(append([]Permission{PermContainersView, PermContainersLogs, PermKubernetesView, PermKubernetesLogs}, more...))
}

// builtInRoles can't be changed. The first three are as old as ServerDash.
var builtInRoles = []RoleInfo{
	{ID: RoleAdmin, Name: "Admin", BuiltIn: true, Permissions: AllPermissions(),
		Description: "Everything."},
	{ID: RoleOperator, Name: "Operator", BuiltIn: true,
		Description: "Runs containers, pods and plugin actions, and sees processes, services and system logs.",
		Permissions: viewerPermissions(PermContainersControl, PermContainersDeploy, PermKubernetesManage,
			PermServerProcesses, PermServicesView, PermServerLogs, PermPluginsRun)},
	{ID: RoleViewer, Name: "Viewer", BuiltIn: true, Permissions: viewerPermissions(),
		Description: "Sees the dashboard, containers, pods and their logs."},
	{ID: "auditor", Name: "Auditor", BuiltIn: true,
		Description: "Sees everything a viewer does, plus processes, services, system logs and the audit log. Changes nothing.",
		Permissions: viewerPermissions(PermServerProcesses, PermServicesView, PermServerLogs, PermAuditView)},
	{ID: "deployer", Name: "Deployer", BuiltIn: true,
		Description: "Deploys, restarts and reads logs for containers. Can't delete them or open a terminal.",
		Permissions: KnownPermissions([]Permission{PermContainersView, PermContainersLogs, PermContainersControl, PermContainersDeploy})},
	{ID: "automation-manager", Name: "Automation manager", BuiltIn: true,
		Description: "A viewer who also edits and runs scripts and workflows. Only for people you trust with the server.",
		Permissions: viewerPermissions(PermScripts, PermWorkflows)},
}
