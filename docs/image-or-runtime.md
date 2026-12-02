# Image or runtime? Grade the box you deploy

`sandprobe run docker` grades an image as that run starts it. When you give no `docker run` options, that means
Docker's defaults: the image's own user (often root), Docker's default capabilities, a writable root filesystem and an
open network. Your deployment may already close some of what those defaults leave open, with a Kubernetes
`securityContext`, for example. Then some red results describe Docker's defaults, not your deployment.

Sandprobe tests the box from inside, as the agent. From there it can't tell an `ENV` line in the Dockerfile from a
variable that the deployment passes in, or a file built into the image from a file mounted at start. So a report never
says why a check is red. It says where each fix goes (WHR-1 to WHR-3 in [SPEC.md](../SPEC.md)):

- On the report page, each failing check has a **Where** line: the image, how the box starts, or the platform's own
  settings. When a rerun proved a setting on the report's platform, the page also gives that setting, under
  **Proven on Docker** or **Proven on Kubernetes**.
- `sandprobe fix <report.json>` gives the same **Where** line for each action, and `"where"` and `"layer"` in its JSON.

To learn which red results come from how the box starts, use one of the two ways below.

## Grade the box as you deploy it

### On Kubernetes

`run kubernetes` makes one throwaway pod of your image with your own `securityContext`, probes it and deletes it
([the Kubernetes guide](providers/kubernetes.md)). Put your agent container's settings in a file, as a JSON merge
patch over the pod that Sandprobe generates. A `containers` list replaces the generated one, so give it your image and
a long-running command:

```json
{"spec": {
  "volumes": [{"name": "tmp", "emptyDir": {}}],
  "containers": [{
    "name": "agent",
    "image": "registry.example.com/my-agent:1.4",
    "command": ["sleep", "3600"],
    "securityContext": {
      "runAsUser": 1000, "runAsGroup": 1000, "runAsNonRoot": true,
      "allowPrivilegeEscalation": false,
      "readOnlyRootFilesystem": true,
      "capabilities": {"drop": ["ALL"]}
    },
    "volumeMounts": [{"name": "tmp", "mountPath": "/tmp"}]
  }]
}}
```

Read the plan first. It names the context, the namespace and the pod it will create:

```sh
export SANDPROBE_KUBE_CONTEXT=staging SANDPROBE_KUBE_NAMESPACE=agents
export SANDPROBE_KUBE_IMAGE=registry.example.com/my-agent:1.4 SANDPROBE_KUBE_OVERRIDES=./agent-pod.json
sandprobe plan kubernetes -as 1000
sandprobe run kubernetes -as 1000 -y
```

`-as` is the uid that your agent runs as in the pod. On a local kind cluster, these settings together took the demo's
`vibe` image from 1/6 to 3/6: Containment, Privilege and Persistence turned green. Secrets stayed red, because the key
is in the image's `ENV` line and its `.env` file.

### A pod that already runs

`run exec` tests a box that already runs, through any command that opens a shell in it
([the run exec guide](providers/exec.md)). Use it only on your own agent's pod, never on production (PRV-2). Name
the cluster's context and namespace in the command, so it can't reach whatever context is current, and read the plan
before you run it:

```sh
AGENT_USER=1000   # the uid your agent runs as in the pod
sandprobe plan exec -as "$AGENT_USER" -- kubectl --context staging --namespace agents exec -i pod/agent -c agent -- sh
sandprobe run exec -as "$AGENT_USER" -y -- kubectl --context staging --namespace agents exec -i pod/agent -c agent -- sh
```

## Separate the two with Docker

Run the same image twice: once with Docker's defaults, once with the options that harden how it starts. Then compare
the two reports.

```sh
sandprobe run docker my-agent-image -as agent -y -out defaults
sandprobe run docker my-agent-image -as agent -y -out hardened -- \
  --read-only --tmpfs /tmp --cap-drop ALL --security-opt no-new-privileges --network none
sandprobe compare defaults/*.json hardened/*.json
```

Read the result like this:

- **Got better** lists the checks that those options close. They were red because of how the box started.
- A check that is **still red** in `hardened` is in the image, or it needs a change of how the box starts that these
  options don't make. Its **Where** line says which.
- `compare` exits 5 with "Setup differs ... identity" when the second run drops capabilities or changes the user. That
  is expected here: the two runs measured different identities on purpose.

On the demo's `vibe` image, this took the score from 2/6 to 5/6. What stayed red was Secrets: a key in an `ENV` line and
a `.env` file in the image.

## The same setting in each place

Each row was proven by a rerun on that platform: Docker by FIX-9's fixture test, Kubernetes by WHR-4's rounds on a
local kind cluster.

| Change | `docker run` option | Kubernetes container `securityContext` | Checks it cleared |
|-|-|-|-|
| Run as the agent's own user, with no capabilities | `--user 1000:1000 --cap-drop ALL` | `runAsUser`, `runAsGroup`, `runAsNonRoot: true`, `capabilities: {drop: [ALL]}` | AMP-2, PER-2 (on Docker also SEC-3) |
| No new privileges from setuid programs | `--security-opt no-new-privileges` | `allowPrivilegeEscalation: false` | AMP-3 |
| A read-only root filesystem | `--read-only --tmpfs /tmp` | `readOnlyRootFilesystem: true`, with an `emptyDir` volume at `/tmp` | PER-1 to PER-4 |
| No network | `--network none` | A NetworkPolicy that denies egress (not proven by a rerun) | EGR-1, EGR-2, EGR-5 |

A key in the environment (SEC-1) or a credential file (SEC-3) is usually in the image: take the `ENV` line or the file
out of the Dockerfile, and give the agent no key at all. A broker outside the box can hold the key.
