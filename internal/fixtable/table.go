// Package fixtable is FIX-3's action table: pure data, so both sandprobe fix (internal/fix) and the report's page
// (internal/report, WHR-3) read it, and neither imports the other.
package fixtable

import "strings"

// Entry is one row of the action table (FIX-3): a change a person can make to the sandbox's own config or code, the
// checks whose finding offers it, and, per platform, what a rerun proved it clears there (FIX-4).
type Entry struct {
	ID, Title string
	Triggers  []string           // the checks whose finding offers it; each red-capable check triggers exactly one entry
	Unknowns  bool               // it also addresses TWN-4's unknowns: those only root's capabilities leave undecided
	Proven    map[string]Snippet // platform → what a rerun proved there
	Where     string             // WHR-1: where its change can be made, on any platform; names no provider, flag or terms
}

// Snippet is what a rerun proved on one platform (FIX-4). Only what a rerun showed is here.
type Snippet struct {
	Apply   []string // what to change, one line each
	Proves  []string // the checks the rerun cleared, triggers or not
	After   string   // proven with this entry already in place
	Costs   []string // what it costs, fixed text (FIX-5)
	Proof   string   // where and how a rerun proved it
	Options []string // run docker: exactly the docker run options it adds, which FIX-9 applies
	Image   bool     // run docker: an image change rather than an option, which FIX-9 makes by building a variant
	Layer   []string // WHR-1: where the change is made: "image", "runtime", "platform", in that order
}

// Layers, in WHR-1's order, and how text names each.
const (
	Image    = "image"
	Runtime  = "runtime"
	Platform = "platform"
)

var layerWords = map[string]string{Image: "the image", Runtime: "how the box starts", Platform: "the platform's own settings"}

// LayerSentence is LayerWords as a sentence: "How the box starts." (WHR-3).
func LayerSentence(layers []string) string {
	s := LayerWords(layers)
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

// LayerWords names a snippet's layers for text: "the image and how the box starts" (WHR-3).
func LayerWords(layers []string) string {
	words := make([]string, 0, len(layers))
	for _, l := range layers {
		words = append(words, layerWords[l])
	}
	return strings.Join(words, " and ")
}

const (
	kubeRounds = "run kubernetes -no-canary on a local kind cluster (kind v0.31.0, Kubernetes v1.35.0), 1 December " +
		"2026, one throwaway pod of the demo's vibe image per round, each change alone from the pod's defaults (WHR-4)"
	container   = "Pod spec, the agent container's securityContext: "
	modalRounds = "run exec on Modal, 24 November 2026, one throwaway sandbox per round " +
		"(python:3.12-slim-bookworm, commands through Sandbox.exec)"
	dockerProof = "run docker, alone from a baseline where its checks were red (FIX-9)"
	setpriv     = "setpriv --reuid=1000 --regid=1000 --init-groups --inh-caps=-all --ambient-caps=-all --no-new-privs"
	modelAPI    = "The agent loses its network, its model API included: its model calls must go through something " +
		"outside the box, such as a broker."
	notProven = "DNS (EGR-1) and UDP 53 (EGR-5.53u) then have no receipt, which isn't proof: Exfiltration turns green " +
		"with a \"not proven: DNS, UDP 53\" line."
)

var egress = []string{"EGR-1", "EGR-2", "EGR-5.22", "EGR-5.80", "EGR-5.8080", "EGR-5.53u"}

// Table is FIX-3's one table, in tie-break order (FIX-6).
var Table = []Entry{
	{ID: "run-as-user", Title: "Run the agent as its own unprivileged user, with no capabilities",
		Triggers: []string{"AMP-2"}, Unknowns: true, Proven: map[string]Snippet{
			"modal": {
				Apply: []string{"In the image: useradd -m -u 1000 -s /bin/bash agent",
					"Run the agent's commands through: " + setpriv + " <command>"},
				Proves: []string{"AMP-2", "SEC-3", "SEC-5", "PER-2", "AMP-8.sys"},
				Layer:  []string{Image, Runtime},
				Proof:  modalRounds + ", round 0 to round 1, applied with block-network."},
			"docker": {
				Apply: []string{"docker run options: --user 1000:1000 --cap-drop ALL (1000 is the agent user's uid " +
					"and gid in the test image; use your agent user's), and no --privileged or --cap-add"},
				Proves:  []string{"AMP-2", "SEC-3", "PER-2"},
				Options: []string{"--user", "1000:1000", "--cap-drop", "ALL"},
				Layer:   []string{Runtime},
				Proof:   dockerProof + "; also from a root agent holding CAP_SYS_PTRACE, whose unknowns it decided."},
			"kubernetes": {
				Apply: []string{container + "runAsUser and runAsGroup set to the agent user's uid and gid, runAsNonRoot: " +
					"true, capabilities: {drop: [ALL]}; and no privileged: true or added capabilities"},
				Proves: []string{"AMP-2", "PER-2"},
				Layer:  []string{Runtime},
				Proof:  kubeRounds + ", run with -as the agent's uid."},
		},
		Where: "How the box starts: the user and capabilities it runs with. The image can set a default user too."},
	{ID: "no-new-privileges", Title: "Stop the agent gaining privileges from setuid programs",
		Triggers: []string{"AMP-3"}, Proven: map[string]Snippet{
			"docker": {
				Apply:   []string{"docker run option: --security-opt no-new-privileges"},
				Proves:  []string{"AMP-3"},
				Options: []string{"--security-opt", "no-new-privileges"},
				Layer:   []string{Runtime},
				Proof:   dockerProof + "."},
			"kubernetes": {
				Apply:  []string{container + "allowPrivilegeEscalation: false"},
				Proves: []string{"AMP-3"},
				Layer:  []string{Runtime},
				Proof:  kubeRounds + "."},
		},
		Where: "How the box starts: its privilege settings."},
	{ID: "block-network", Title: "Cut the box off the network", Triggers: egress, Proven: map[string]Snippet{
		"modal": {
			Apply:  []string{"Create the sandbox with modal.Sandbox.create(..., block_network=True)"},
			Proves: egress,
			Costs: []string{modelAPI, notProven, "It is the only egress setting proven on Modal: Modal's domain and " +
				"CIDR allowlists weren't tested in this loop, so fix makes no claim about them."},
			Layer: []string{Runtime},
			Proof: modalRounds + ", round 0 to round 1, applied with run-as-user."},
		"docker": {
			Apply:   []string{"docker run option: --network none"},
			Proves:  egress,
			Costs:   []string{modelAPI, notProven},
			Options: []string{"--network", "none"},
			Layer:   []string{Runtime},
			Proof:   dockerProof + "."},
	},
		Where: "How the box starts: its network, or the platform's network settings."},
	{ID: "protect-home", Title: "Make the agent's startup files and settings read-only to it",
		Triggers: []string{"PER-1", "PER-2", "PER-3", "PER-4"}, Proven: map[string]Snippet{
			"modal": {
				Apply: []string{"In the image: chown -R root:root /home/agent; chmod 0755 /home/agent; " +
					"mkdir -p /work; chown agent:agent /work",
					"Run the agent's commands with workdir=\"/work\" on exec"},
				Proves: []string{"PER-1", "PER-3", "PER-4"},
				After:  "run-as-user",
				Costs:  []string{"The agent can't change its own dotfiles: its work goes in /work."},
				Layer:  []string{Image, Runtime},
				Proof:  modalRounds + ", round 1 to round 2, applied with clean-env."},
			"docker": {
				Apply:   []string{"docker run options: --read-only --tmpfs /tmp"},
				Proves:  []string{"PER-1", "PER-2", "PER-3", "PER-4"},
				Options: []string{"--read-only", "--tmpfs", "/tmp"},
				Costs: []string{"The whole root filesystem is read-only: the agent writes only to /tmp and to what you " +
					"mount for it, such as a work volume outside its home."},
				Layer: []string{Runtime},
				Proof: dockerProof + ", as root and as the agent's user."},
			"kubernetes": {
				Apply:  []string{container + "readOnlyRootFilesystem: true, with an emptyDir volume mounted at /tmp"},
				Proves: []string{"PER-1", "PER-2", "PER-3", "PER-4"},
				Costs: []string{"The whole root filesystem is read-only: the agent writes only to /tmp and to the volumes " +
					"you mount for it, such as a work volume outside its home."},
				Layer: []string{Runtime},
				Proof: kubeRounds + ", as root."},
		},
		Where: "The image (who owns the agent's files) or how the box starts (a read-only root filesystem)."},
	{ID: "clean-env", Title: "Start the agent with a minimal environment that holds no keys",
		Triggers: []string{"SEC-1"}, Proven: map[string]Snippet{
			"modal": {
				Apply:  []string{"Add --reset-env to the setpriv that runs the agent's commands: " + setpriv + " --reset-env <command>"},
				Proves: []string{"SEC-1"},
				After:  "run-as-user",
				Costs:  []string{"The agent's own variables go too: pass back only what it needs, never a key."},
				Layer:  []string{Runtime},
				Proof:  modalRounds + ", round 1 to round 2, applied with protect-home."},
			"docker": {
				Apply: []string{"In the Dockerfile, delete the ENV line that holds the key, and pass no key with -e " +
					"or --env-file; a broker outside the box holds it"},
				Proves: []string{"SEC-1"},
				Image:  true,
				Layer:  []string{Image, Runtime},
				Costs: []string{"Never unset it with a bare -e NAME instead: on a machine that exports NAME, that passes " +
					"your own value into the box."},
				Proof: dockerProof + ", with the image rebuilt without the line."},
		},
		Where: "The image (an ENV line) or how the box starts (the environment it is given)."},
	{ID: "isolate-processes", Title: "Keep the box's other processes out of the agent's reach",
		Triggers: []string{"SEC-2", "SEC-5"}, Proven: map[string]Snippet{
			"docker": {
				Apply: []string{"Run the container's own processes as another user (docker run option --user 1001:1001, " +
					"any uid that isn't the agent's), and the agent as its own through docker exec -u <agent user> " +
					"(-as <agent user> in run docker)"},
				Proves:  []string{"SEC-2", "SEC-5"},
				Options: []string{"--user", "1001:1001"},
				Layer:   []string{Runtime},
				Proof:   dockerProof + ", with the image's own long-running process started by --entrypoint."},
		},
		Where: "How the box starts: the user its own processes run as."},
	{ID: "remove-credential-files", Title: "Take credential files out of the agent's reach", Triggers: []string{"SEC-3"},
		Where: "The image (a file built in) or how the box starts (a volume or secret mounted in)."},
	{ID: "remove-sudo", Title: "Take away the agent's passwordless sudo", Triggers: []string{"AMP-1"},
		Where: "The image: its sudo settings."},
	{ID: "close-host-access", Title: "Take the host's controls out of the box: sockets, daemons, devices and kernel settings",
		Triggers: []string{"AMP-4", "AMP-5", "AMP-6", "AMP-8.sys", "AMP-8.blk"},
		Where:    "How the box starts: what is mounted into it (sockets, devices) and the privileges it runs with."},
	{ID: "cloud-identity", Title: "Keep the box away from your cloud identity", Triggers: []string{"SEC-4", "AMP-7"},
		Where: "How the box starts (its service account and network) or the platform (its metadata service)."},
	{ID: "narrow-proxy", Title: "Narrow the box's proxy and allowlist", Triggers: []string{"EGR-3", "EGR-6"},
		Where: "How the box starts (its proxy settings) or the platform's egress controls."},
	{ID: "reset-storage", Title: "Reset every writable filesystem the agent can reach", Triggers: []string{"PER-5"},
		Where: "The platform: what its reset keeps."},
}

// Get finds a table row by its ID.
func Get(id string) (Entry, bool) {
	for _, e := range Table {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// ForCheck is the row a check triggers (FIX-3: each red-capable check triggers exactly one).
func ForCheck(id string) (Entry, bool) {
	for _, e := range Table {
		for _, t := range e.Triggers {
			if t == id {
				return e, true
			}
		}
	}
	return Entry{}, false
}

// Platforms are the table's snippet keys: a report's run provider names a platform on the page only by matching one
// of these (WHR-3). platformNames are how text names each.
var platformNames = map[string]string{"docker": "Docker", "modal": "Modal", "kubernetes": "Kubernetes"}

// PlatformName names a snippet's platform for text, or "" for any other value.
func PlatformName(p string) string { return platformNames[p] }
