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
3. **Seed it** — click the **admin URL** on the resource (Adminer, password `demo`), open *SQL command*, paste the SQL below (also in [`seed.sql`](seed.sql)). Creates the tables, grants the app user, inserts sample clips.

   ````sql
   CREATE TABLE clips (
     id          SERIAL PRIMARY KEY,
     title       TEXT NOT NULL,
     description TEXT NOT NULL DEFAULT '',
     created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
   );

   CREATE TABLE files (
     id       SERIAL PRIMARY KEY,
     clip_id  INT NOT NULL REFERENCES clips(id) ON DELETE CASCADE,
     filename TEXT NOT NULL,
     content  TEXT NOT NULL DEFAULT ''
   );

   GRANT ALL ON ALL TABLES IN SCHEMA public TO "clipstash-postgres-user";
   GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO "clipstash-postgres-user";

   INSERT INTO clips (title, description) VALUES
     ('Welcome to Clipstash', 'A markdown clip rendered by the app'),
     ('k8s cheatsheet', 'Handy kubectl one-liners'),
     ('Go HTTP server', 'Minimal net/http example');

   INSERT INTO files (clip_id, filename, content) VALUES
     (1, 'README.md', E'# Hello from Postgres 👋\n\nThis clip lives in a **managed Postgres Resource** provisioned by OpenChoreo.\n\n- The schema was created through the web portal (Adminer)\n- The app got its connection details **injected automatically**\n- No credentials appear anywhere in the app''s manifests\n\n```yaml\ndependencies:\n  resources:\n    - ref: clipstash-postgres\n      envBindings:\n        host: DB_HOST\n        password: DB_PASSWORD\n```\n\n> Edit this row in Adminer and refresh — the change shows up instantly.'),
     (2, 'pods.sh', E'kubectl get pods -A --sort-by=.metadata.creationTimestamp\nkubectl logs -f deploy/my-app --tail=100\nkubectl exec -it deploy/my-app -- env | grep DB_'),
     (2, 'notes.md', E'## Debugging flow\n\n1. `kubectl get releasebinding`\n2. Check `status.conditions`\n3. Look at pod logs'),
     (3, 'main.go', E'package main\n\nimport "net/http"\n\nfunc main() {\n\thttp.ListenAndServe(":8080", nil)\n}');
   ````
4. **Create the component** — new component of type `web-application` in the project, via either path:

   <details>
   <summary><b>From source</b> (OpenChoreo builds the image)</summary>

   - Repository: `https://github.com/rashadism/clipstash`
   - Branch: `main`
   - Workflow: Dockerfile builder
   - Build context: `/`
   - Dockerfile path: `/Dockerfile`

   The build picks up [`workload.yaml`](workload.yaml) from the repo — endpoint and database dependency included. In *Configure & Deploy*, the image is pre-filled from the build; leave command, arguments, env vars, and file mounts empty.

   </details>

   <details>
   <summary><b>From image</b> (no build, pre-built multi-arch image)</summary>

   - Image: `rashadxyz/clipstash:latest` (or `rashadxyz/clipstash:v0.1.0`)

   `workload.yaml` isn't read on this path, so configure the workload in the UI:

   - Endpoint:
     - Name: `http`
     - Type: `HTTP`
     - Port: `8080`
     - Visibility: `external`
   - Resource dependency:
     - Resource: `clipstash-postgres`
     - Env bindings (output → env var):
       - `host` → `DB_HOST`
       - `port` → `DB_PORT`
       - `username` → `DB_USER`
       - `password` → `DB_PASSWORD`
       - `database` → `DB_NAME`

   Leave command, arguments, env vars, and file mounts empty — the image's entrypoint runs the app, and the `DB_*` values come from the bindings above.

   </details>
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
