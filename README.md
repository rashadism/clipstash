# Clipstash

A snippet-sharing app (multi-file clips, markdown rendering) used to demo OpenChoreo's resource provisioning and dependency injection. Single Go binary with an embedded UI, backed by Postgres.

The app reads a single env var, `DATABASE_URL`. It is never set by hand — the demo wires it live from a Postgres Resource, and OpenChoreo injects the full connection URL (credentials included) at deploy time.

## Demo flow (portal UI)

### Before the demo

Create a project (e.g. `clipstash`) and the component — type `web-application`, via either path — but **don't wire any database yet**:

<details>
<summary><b>From source</b> (OpenChoreo builds the image)</summary>

- Repository: `https://github.com/rashadism/clipstash`
- Branch: `main`
- Workflow: Dockerfile builder
- Build context: `/`
- Dockerfile path: `/Dockerfile`

The build picks up [`workload.yaml`](workload.yaml) — external HTTP endpoint on 8080, deliberately **no** database dependency. In *Configure & Deploy*, the image is pre-filled from the build; leave command, arguments, env vars, and file mounts empty.

</details>

<details>
<summary><b>From image</b> (no build, pre-built multi-arch image)</summary>

- Image: `rashadxyz/clipstash:latest` (or `rashadxyz/clipstash:v0.1.0`)

`workload.yaml` isn't read on this path, so add the endpoint in the UI:

- Name: `http`
- Type: `HTTP`
- Port: `8080`
- Visibility: `external`

Leave command, arguments, env vars, and file mounts empty.

</details>

### Live

1. **Deploy the component and open its URL** — the app comes up with *"🔌 No database connected yet"*. The app wants a `DATABASE_URL`; nobody has one to type.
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
     ('k8s cheatsheet', 'Handy kubectl one-liners'),
     ('Go HTTP server', 'Minimal net/http example'),
     ('If you can see this, the Postgres resource is consumed by this component and wired up correctly ✅', 'Seeded through Adminer, served through the injected DATABASE_URL');

   INSERT INTO files (clip_id, filename, content) VALUES
     (1, 'pods.sh', E'kubectl get pods -A --sort-by=.metadata.creationTimestamp\nkubectl logs -f deploy/my-app --tail=100\nkubectl exec -it deploy/my-app -- env | grep DATABASE_URL'),
     (1, 'notes.md', E'## Debugging flow\n\n1. `kubectl get releasebinding`\n2. Check `status.conditions`\n3. Look at pod logs'),
     (2, 'main.go', E'package main\n\nimport "net/http"\n\nfunc main() {\n\thttp.ListenAndServe(":8080", nil)\n}'),
     (3, 'README.md', E'# Hello from Postgres 👋\n\nThis clip lives in a **managed Postgres Resource** provisioned by OpenChoreo.\n\n- The schema was created through the web portal (Adminer)\n- The app got its connection details **injected automatically**\n- No credentials appear anywhere in the app''s manifests\n\n```yaml\ndependencies:\n  resources:\n    - ref: clipstash-postgres\n      envBindings:\n        url: DATABASE_URL\n```\n\n> Edit this row in Adminer and refresh — the change shows up instantly.');
   ````
4. **Wire the dependency** — on the component's workload, add a resource dependency:
   - Resource: `clipstash-postgres`
   - Env bindings (output → env var):
     - `url` → `DATABASE_URL`

   Redeploy.
5. **Refresh the app** — the top clip reads *"If you can see this, the Postgres resource is consumed by this component and wired up correctly ✅"*. `README.md` renders as markdown; add a row in Adminer and refresh to show it live.

Optional punchline: print the app container's environment to show the injected connection URL — credentials that appear nowhere in the repo or the portal forms:

```bash
kubectl exec -n <cell-namespace> deploy/clipstash -- env | grep DATABASE_URL
```

## Notes

- The seed's `GRANT` lines target `clipstash-postgres-user` — the app user the platform provisions for a resource named `clipstash-postgres`. Rename the resource and the grants must follow (`<resource-name>-user`).
- `adminEnabled` is demo-only; don't enable it outside development.

## Local dev

```bash
export DATABASE_URL=postgres://user:pass@localhost:5432/clips?sslmode=disable
go run .
```
