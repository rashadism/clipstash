# Clipstash

A snippet-sharing app (multi-file clips, markdown rendering) used to demo OpenChoreo's resource provisioning and dependency injection. Single Go binary with an embedded UI, backed by Postgres.

The interesting part is [`workload.yaml`](workload.yaml): the app's only link to the database is a dependency on a Resource named `clipstash-postgres`. OpenChoreo injects `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` at deploy time — no connection config, no secrets in the repo.

## Demo flow (portal UI)

1. **Create a project** (e.g. `clipstash`).
2. **Create the database** — add a Resource:
   - Type: `postgres`
   - Name: `clipstash-postgres`
   - Parameters:
     - `database`: `clips`

   Deploy it to development with `adminEnabled: true`.
3. **Seed it** — click the **admin URL** on the resource (Adminer, password `demo`), open *SQL command*, paste [`seed.sql`](seed.sql). Creates the tables, grants the app user, inserts sample clips.
4. **Create the component** — new component in the project, built from source:
   - Component type: `web-application`
   - Repository: `https://github.com/rashadism/clipstash`
   - Branch: `main`
   - Workflow: Dockerfile builder
   - Build context: `/`
   - Dockerfile path: `/Dockerfile`

   OpenChoreo builds the image and picks up `workload.yaml`, including the database dependency.

   *Alternative (no build):* create the component **from image** instead, using the pre-built multi-arch image:
   - Image: `rashadxyz/clipstash:latest` (or `rashadxyz/clipstash:v0.1.0`)

   With this path `workload.yaml` isn't read from the repo, so declare the endpoint (HTTP, port 8080, external) and the `clipstash-postgres` dependency with its env bindings on the Workload yourself.
5. **Open the app** — hit the component's endpoint URL. The seeded clips are there; `README.md` renders as markdown. Add a row in Adminer, refresh, it's live.

Optional punchline: print the app container's environment to show the injected connection details — credentials that appear nowhere in the repo or the portal forms:

```bash
kubectl exec -n <cell-namespace> deploy/clipstash -- env | grep DB_
```

## Notes

- The resource **must** be named `clipstash-postgres` (referenced by `workload.yaml`).
- `seed.sql` grants access to `clipstash-postgres-user` — the app user the platform provisions for that resource; its password is generated on the data plane and never surfaces anywhere.
- `adminEnabled` is demo-only; don't enable it outside development.

## Local dev

```bash
export DB_HOST=... DB_PORT=5432 DB_USER=... DB_PASSWORD=... DB_NAME=clips
go run .
```
