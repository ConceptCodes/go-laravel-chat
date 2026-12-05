# Signal

Signal is a research chat application for comparing technical options, checking claims, and finding sources. This guide covers local setup, tests, and Railway deployment.

## Research with Signal

Choose a model and follow its reply as it streams. When the model searches the web, Signal shows the search query and links to the results. You can stop a reply, edit or retry the prompt, and return to saved conversations from the sidebar.

Signal uses Laravel for Go, Inertia, and React. OpenRouter supplies model responses, Exa searches the web, and PostgreSQL stores conversations, sessions, and queued jobs. A background worker generates replies and conversation titles. Signal saves the prompt and reply progress so you can refresh while a reply is generating.

## Run Signal locally

Install Go 1.27 or later, Node.js 24.11 or later in the 24.x release line, and PostgreSQL. Create a local PostgreSQL database and obtain credentials for OpenRouter and Exa.

1. From the repository root, install the frontend dependencies and copy the environment template.

   ```sh
   npm ci
   cp .env.example .env
   go run . key:generate
   ```

2. In `.env`, set `DATABASE_URL` to your local PostgreSQL connection string. Set `OPENROUTER_API_KEY` for model replies and `EXA_API_KEY` for web search.
3. Apply the migrations and create the local test account.

   ```sh
   go run . migrate
   go run . db:seed
   ```

4. Start the web server, queue worker, and Vite development server.

   ```sh
   npm run dev
   ```

Open [Signal at localhost](http://localhost:8000) and sign in with `test@example.com` and the password `password`. Use the seeded account only for local development.

To enable live updates through Reverb locally, set `BROADCAST_CONNECTION=reverb` and supply matching `REVERB_APP_ID`, `REVERB_APP_KEY`, and `REVERB_APP_SECRET` values in `.env`. Start Reverb in a separate terminal with `go run . reverb:start`. The browser polls for saved progress if Reverb is unavailable.

## Run the checks

With local PostgreSQL running, run the Go tests, check TypeScript, and build the production frontend. The PostgreSQL role in `DATABASE_URL` needs permission to create test databases.

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
```

GitHub Actions also runs a Chromium smoke test against a test model. It verifies that you can stop a streamed reply, retry the prompt, and reload the saved answer. [Application CI workflow](.github/workflows/application-ci.yml)

## Deploy on Railway

Deploy the web service and queue worker from the same Dockerfile, with PostgreSQL as a separate service. The deployment guide covers environment variables, database migrations, health checks, and how to make Railway wait for GitHub Actions. [Railway deployment guide](infra/README.md)

## License

See the [MIT license](LICENSE.md).
