# Clipstash on OpenChoreo

Clipstash is a small snippet-sharing app (in the spirit of GitHub Gists) that showcases OpenChoreo's managed-infrastructure Resource model:

1. The developer creates a **Postgres Resource** from the shipped `ClusterResourceType`.
2. The schema and sample data are seeded through the **Postgres web portal** (Adminer, enabled by the dev binding).
3. The developer deploys a **single component** (Go backend + embedded UI) that declares a dependency on the Resource.
4. OpenChoreo **injects the connection details and credentials** (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`) — no connection config appears anywhere in the manifests.

The app: clips with multiple files each (`clips` + `files` tables). Markdown files render like on GitHub; everything else shows as code. Create clips from the UI.

## Prerequisites

- An OpenChoreo cluster with the control plane installed (the getting-started set, so `ClusterResourceType/postgres` exists)
- `kubectl` access

## Build the image (once)

```bash
docker build -t ghcr.io/rashadism/clipstash:latest .
docker push ghcr.io/rashadism/clipstash:latest
```

(Or retag to your own reclipstashry and update `deploy/component.yaml` accordingly.)

## Demo script

### 1. Create the project and the Postgres Resource

```bash
kubectl apply -f deploy/project.yaml
kubectl apply -f deploy/postgres.yaml
kubectl apply -f deploy/postgres-binding-development.yaml
```

### 2. Promote the Resource to development

```bash
release=$(kubectl get resource clipstash-postgres -n default -o jsonpath='{.status.latestRelease.name}')
kubectl patch resourcereleasebinding clipstash-postgres-development -n default \
  --type=merge -p "{\"spec\":{\"resourceRelease\":\"$release\"}}"
```

Wait for `Ready=True`:

```bash
kubectl get resourcereleasebinding clipstash-postgres-development -n default -w
```

### 3. Seed the schema via the web portal

Grab the Adminer URL and open it (login password: `demo`):

```bash
kubectl get resourcereleasebinding clipstash-postgres-development -n default \
  -o jsonpath='{.status.outputs[?(@.name=="adminURL")].value}'
```

In Adminer, open **SQL command** and paste the contents of [`seed.sql`](seed.sql). It creates the two tables, grants the app user access, and inserts a few sample clips.

> The `GRANT` lines matter: Adminer logs in as the `demo` superuser, while the app connects as `clipstash-postgres-user` with an ESO-generated password that never surfaces anywhere.

### 4. Deploy the app

```bash
kubectl apply -f deploy/component.yaml
```

The Workload's only link to the database is:

```yaml
dependencies:
  resources:
    - ref: clipstash-postgres
      envBindings:
        host: DB_HOST
        port: DB_PORT
        username: DB_USER
        password: DB_PASSWORD
        database: DB_NAME
```

### 5. Open the app

```bash
kubectl get releasebinding clipstash-development -n default -o jsonpath='{.status.endpoints[0].url}'
```

Open the URL — the seeded clips are there, `README.md` renders as markdown. Create a clipstash from the UI, or insert a row in Adminer and refresh to see it live.

The "no manual configuration" punchline:

```bash
kubectl get releasebinding clipstash-development -n default -o jsonpath='{.status.namespace}'
# then, in that namespace on the data plane:
kubectl exec -n <namespace> deploy/clipstash -- env | grep DB_
```

## Cleanup

```bash
kubectl delete -f deploy/project.yaml
```

Deleting the Project cascades through the Component, Resource, and bindings; `retainPolicy: Delete` removes the database itself.
