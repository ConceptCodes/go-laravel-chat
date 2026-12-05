# Deploy Signal on Railway

Create a PostgreSQL service named `Postgres` and two GitHub-backed services from this repository. Keep the repository root as the build context for both services.

| Service | Start command | Pre-deploy command | Health check |
| --- | --- | --- | --- |
| Web | Image default | `/usr/local/bin/signal migrate --force` | `/up` |
| Worker | `/usr/local/bin/signal queue:work` | None | None |

Set `PORT=8000` on Web and expose a public domain targeting port 8000. Worker runs the database queue, which generates replies and conversation titles. Run the first Web deployment successfully before starting Worker so the queue tables exist.

Set these Railway variables on both application services.

| Variable | Value |
| --- | --- |
| `RAILWAY_DOCKERFILE_PATH` | `/infra/Dockerfile` |
| `DATABASE_URL` | `${{Postgres.DATABASE_URL}}` |
| `APP_KEY` | A production key shared by Web and Worker. Generate it with `go run . key:generate --show`. |
| `APP_URL` | The Web service's public HTTPS URL |
| `SESSION_SECURE_COOKIE` | `true` |
| `QUEUE_CONNECTION` | `database` |
| `OPENROUTER_API_KEY` | Production OpenRouter credential |
| `EXA_API_KEY` | Production Exa credential |

The image listens on port 8000. Keep the Railway `PORT` variable and public domain target port aligned with `SERVER_PORT`. PostgreSQL stores conversations, sessions, and jobs. Container storage is ephemeral.

The runtime image contains the static Go binary, frontend assets, and CA certificates. Enter migration and worker commands directly in Railway because the image has no shell.

Build the image locally from the repository root with `docker build -f infra/Dockerfile -t signal:local .`.

## Enable Reverb updates

Use a production Reverb service with a public TLS endpoint. Set `BROADCAST_CONNECTION=reverb` and the same `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET`, `REVERB_HOST`, `REVERB_PORT=443`, and `REVERB_SCHEME=https` on Web and Worker. Configure Reverb to allow the Web service's origin. Signal passes the public key and endpoint to the browser at runtime. The secret stays on the servers.

## Gate automatic deployments on the image scan

The [Container security workflow](../.github/workflows/container-security.yml) builds the production Dockerfile on pull requests and every push to `main`. It scans the final image and fails on high or critical vulnerabilities, including findings without a fix.

After the workflow is on GitHub, enable **Wait for CI** in the service settings for both Web and Worker. Use `main` as the deployment branch. Railway waits for GitHub Actions on the commit before automatically deploying it. Railway builds the image separately from the same source and Dockerfile. [Railway GitHub autodeploys](https://docs.railway.com/deployments/github-autodeploys#wait-for-ci)

The [Application CI workflow](../.github/workflows/application-ci.yml) also runs on pull requests and pushes to `main`. It checks Go and TypeScript, applies migrations on a fresh PostgreSQL database, and runs the chat smoke test in Chromium against a test-only model. Require **Go and browser tests** and **Build and scan production image** in the GitHub ruleset for `main`. Scheduled security runs also check whether the application calls vulnerable Go functions.
