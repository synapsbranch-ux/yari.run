# Progress demo

A short film of the current build, recorded on the real app: the real API, PostgreSQL and the
credential broker with OpenBao, starting from an empty database. Every step goes through the
product or its public API. Nothing on screen is mocked. The overlay (captions and a visible cursor)
exists only in the recording.

This is not the M7 keynote. The keynote needs the live app and real deploys (see `docs/PLAN.md`).

## Record

1. Start Postgres and OpenBao (`make up`), migrate an empty database, and run the broker and the
   API against it with `YARI_ENV=dev`.
2. Run the client dev server with `PUBLIC_DEV_SUBJECT=Sami` and `PUBLIC_API_URL` pointing at that
   API, and add the client origin to `YARI_CORS_ORIGINS`.
3. `node demo/progress/record.cjs` (Playwright). Set `DEMO_APP_URL`, `DEMO_API_URL` and
   `DEMO_SUBJECT` if they differ from the defaults at the top of the script. The raw take goes to
   `demo/raw/` (gitignored).
4. `demo/progress/render.sh` writes `demo/out/yari-progress-<date>.mp4` (needs ffmpeg).

The database must be empty: the script creates the organization through the welcome screen.
