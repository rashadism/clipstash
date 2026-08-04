-- Paste into Adminer (SQL command) while logged in as the demo superuser.
-- Creates the schema, seeds sample clips, and grants the app user
-- (clipstash-postgres-user) access to tables created by the demo superuser.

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
