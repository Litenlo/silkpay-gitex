# Operating the showcase

## Process

The default command serves one origin with a report at `/`, visitor bank at `/bank/` and guided bank at `/tour/`. HTTP requests under the respective API prefixes reach the same Go implementation. `GET /health` reports process readiness and the presence of the optional source archive.

The [project library](library.md) is embedded with the site. `GET /documents.zip` streams the public project files, grouped by task, even without the optional source archive. Allow about 70 MB per download. Keep the content security policy for the six static Pix pages separate from the rest of the site. They use sandboxed frames with inline CSS and no script permissions.

The default listener is `127.0.0.1:8080`. Set `PORT` to select another port. The Compose container binds to its internal interfaces through `SILKPAY_BIND` and publishes only to the host loopback address. For a reviewed HTTPS deployment set `SILKPAY_PUBLIC_HOST` to the exact external hostname without scheme or port. Terminate TLS at the reverse proxy and preserve the original Host. This option enables Secure guest cookies. Keep the report and banking client on the same origin. A static-only host cannot execute the Go service.

Each guest scope has its own in-memory SQLite connection, path-scoped cookies and session. The first sign-in seeds AED 7,500 in current and AED 2,000 in savings. Signing out ends the session. Reset discards that scope’s database. An idle database expires after 30 minutes and a server restart clears all visitor data. Tabs sharing one browser profile share the manual demo. Starting a new tour resets that profile’s tour only.

The process allows up to 96 simultaneous demo databases, including guided sessions, and four concurrent sign-ins. It checks the request format before allocating a database and retains a new visit only after successful sign-in. A failed first sign-in releases the reserved slot. A reset detaches the visit immediately and lets any active requests finish before closing the database. Before a public campaign, size these limits under expected load, apply request limits at the edge and plan sticky sessions if using multiple instances. Use a single instance for a local rehearsal.

The original `go run . stand` mode is for local development with a persistent SQLite file. It reads `SILKPAY_DB`, `SILKPAY_DEMO_PASSWORD` and `SILKPAY_SECOND_DEMO_PASSWORD` when initializing a new fixture. Keep that mode private. The public showcase requires none of these variables.

## Package the source

Review the tracked files and the selected commit. Create the archive from that commit with the following commands at the repository root.

```sh
mkdir -p dist
git archive --format=zip --prefix=silkpay/ --output=dist/silkpay.zip HEAD
python tests/publication.py --source dist/silkpay.zip
```

Start the server after placing the file at `dist/silkpay.zip`. The report will offer that file through `/silkpay.zip`. To attach it in a container, mount the reviewed archive read-only at `/app/dist/silkpay.zip`. The archive is excluded from Git and the Docker build context.

The publication check tests filenames, ZIP integrity and the local HTML companions. Separately review the tracked history, document contents and screenshot pixels for personal data and secrets. Run the tests and open the downloaded archive in a clean directory. Confirm the source license, media permissions, branding, final domain and publication target before making the distribution public. The repository workflow tests code and builds a binary without publishing artifacts or deploying services.
