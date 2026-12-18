<div align="center">
  <img src="./assets/musi-telegram-music-logo.png" alt="Musi - Listen. Together." width="720">
</div>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Telegram-Bot-26A5E4?logo=telegram&logoColor=white" alt="Telegram">
  <img src="https://img.shields.io/badge/FFmpeg-Audio-007808?logo=ffmpeg&logoColor=white" alt="FFmpeg">
  <img src="https://img.shields.io/badge/Supabase-Postgres-3FCF8E?logo=supabase&logoColor=white" alt="Supabase">
  <img src="https://img.shields.io/badge/Railway-Hosting-0B0D0E?logo=railway&logoColor=white" alt="Railway">
  <img src="https://img.shields.io/badge/Heroku-Hosting-430098?logo=heroku&logoColor=white" alt="Heroku">
</p>

# Musi

Musi is a Go Telegram music bot. A Telegram bot receives playback commands, while a signed-in Telegram user account joins an active group video chat and plays audio there.

## Features

- Resolve YouTube searches and URLs with `yt-dlp`.
- Queue tracks, play a track immediately, and control playback with bot commands or inline buttons.
- Check that a group video chat is active before starting playback.
- Decode audio to interleaved stereo, signed 16-bit little-endian PCM at 48 kHz with FFmpeg.
- Serve an HTTP health check at `/healthz`.

The PCM format is the input to NTgCalls; NTgCalls handles sending audio through Telegram's group-call transport. The actual transmitted bitrate and listener-side quality depend on that transport and have not been independently verified.

## Requirements

- Go 1.27 or later
- FFmpeg and `yt-dlp` for local runs
- Telegram API credentials from [my.telegram.org](https://my.telegram.org)
- A bot token from [@BotFather](https://t.me/BotFather)
- A Telegram user account for MTProto group-call playback
- NTgCalls native library

The included [NTgCalls installer](./scripts/install-ntgcalls.sh) supports Linux x86_64. The [Dockerfile](./Dockerfile) builds an image with FFmpeg, `yt-dlp`, and the pinned NTgCalls library; its native library is for `linux/amd64`.

## Configuration

Copy [`.env.example`](./.env.example) to `.env` and fill in the values:

| Variable | Required | Description |
| --- | --- | --- |
| `TELEGRAM_API_ID` | Yes | Telegram API application ID |
| `TELEGRAM_API_HASH` | Yes | Telegram API application hash |
| `TELEGRAM_PHONE` | Yes | Phone number for the MTProto user account, including country code |
| `TELEGRAM_2FA_PASSWORD` | No | Two-step verification password; if omitted, Musi prompts in the terminal when needed |
| `TELEGRAM_BOT_TOKEN` | Yes | Token from @BotFather |
| `SUPABASE_DATABASE_URL` | No | PostgreSQL/Supabase connection URL |
| `MTPROTO_SESSION_PATH` | No | MTProto session file; defaults to `./data/musi.session` |
| `OWNER_IDS` | No | Comma-separated Telegram user IDs allowed to request playback; empty means playback requests are unrestricted |
| `HTTP_ADDR` | No | Health server address; defaults to `:8080` |

Musi reads environment variables and does **not** load `.env` automatically. In a shell, export the values before running it:

```sh
cp .env.example .env
# Edit .env, then:
set -a
. ./.env
set +a
```

Keep `.env` and the generated `data/` session files private. Do not commit credentials or MTProto session files.

## Set up Supabase

Musi can connect to a Supabase Postgres database using `SUPABASE_DATABASE_URL`:

1. Create a Supabase project and open its **Connect** dialog.
2. Copy a Postgres connection string. For a persistent host with IPv6 support, use the direct connection; for an IPv4-only host, use the **Session pooler** connection.
3. Replace the password placeholder and URL-encode any reserved characters in the password.
4. Set the complete URI as `SUPABASE_DATABASE_URL` in `.env` or in your hosting provider's secret variables.

On startup, Musi creates the `musi_groups` table if a database URL is configured. The current playback queue is stored in memory; Supabase does not persist the MTProto login session or playback queue.

## Run locally

Install Go, FFmpeg, `yt-dlp`, and the native build tools for your platform. On Debian or Ubuntu, the system packages include:

```sh
sudo apt-get update
sudo apt-get install -y build-essential ffmpeg yt-dlp curl unzip
```

Install NTgCalls on Linux x86_64:

```sh
./scripts/install-ntgcalls.sh
```

Load your configuration and start Musi:

```sh
set -a
. ./.env
set +a
go run ./cmd/musi
```

On the first run, the MTProto user account may need to enter its Telegram login code and two-step verification password in the terminal. The authenticated session is saved to `MTPROTO_SESSION_PATH`.

## Run with Docker

Build and run from the project root:

```sh
docker build --platform linux/amd64 -t musi .
docker run --platform linux/amd64 --rm \
  --env-file .env \
  -e MTPROTO_SESSION_PATH=/data/musi.session \
  -p 8080:8080 \
  -v "$PWD/data:/data" \
  musi
```

The mounted `data/` directory preserves the MTProto session across container runs. The image includes FFmpeg and `yt-dlp`, so they do not need to be installed on the host for Docker use.

Check the health endpoint:

```sh
curl http://localhost:8080/healthz
```

A healthy response is `ok`.

## Deploy on Railway

Railway can build the root [Dockerfile](./Dockerfile) directly:

1. Push the repository to GitHub, then create a Railway project and deploy the repository.
2. In the service's **Variables** settings, add the required Telegram variables from the configuration table. Add `SUPABASE_DATABASE_URL` if using Supabase.
3. Set `HTTP_ADDR` to `:8080` and configure the service's public networking target port as `8080`. Musi listens on this address by default.
4. Attach a Railway volume mounted at `/data`. The Docker image stores the MTProto session at `/data/musi.session`.
5. If you enable a public domain, `/healthz` can be used as the health-check path.

The first MTProto login requires a Telegram code read from standard input. The current app does not provide a web-based login flow, so provision the session securely before running it as a non-interactive service. Keep the session file on the persistent `/data` volume; do not commit it or bake it into the image.

See Railway's [Dockerfile deployment guide](https://docs.railway.com/guides/dockerfiles) and [Volumes documentation](https://docs.railway.com/reference/volumes).

## Deploy on Heroku

Heroku can run the Docker image as a **worker** dyno, but the current app is not suitable for reliable Heroku operation without additional session handling:

- The MTProto login asks for a Telegram code through standard input, which is not available during a normal non-interactive dyno startup.
- Heroku dyno filesystems are ephemeral, so the session file is lost when a dyno restarts or is replaced. Supabase does not store this session.
- The app listens on its configured `HTTP_ADDR` (default `:8080`), not Heroku's dynamically assigned `PORT`. Use a worker dyno; the health endpoint will not be exposed through Heroku's web router.

If you have separately arranged a valid session and accept the session-persistence limitation, the container deployment commands are:

```sh
heroku login
heroku create musi-your-app-name --stack container
heroku container:login
heroku container:push worker --app musi-your-app-name
heroku container:release worker --app musi-your-app-name
heroku ps:scale worker=1 --app musi-your-app-name
```

Set the required Telegram credentials and optional `SUPABASE_DATABASE_URL` under the app's **Settings → Config Vars**. Do not put credentials in the Docker image or source repository. For a production deployment, use a host with persistent storage or add a supported secure session bootstrap/persistence mechanism first.

See Heroku's [Container Registry documentation](https://devcenter.heroku.com/articles/container-registry-and-runtime) and [dyno filesystem documentation](https://devcenter.heroku.com/articles/dynos#ephemeral-filesystem).

## Telegram setup

1. Add the bot account to the group.
2. Start Musi and complete the MTProto user-account login if prompted.
3. Start a **group video chat** in the group.
4. Send `/play <track name or URL>` to the bot.

Musi checks for an active group video chat before resolving the track. If no call is active, it asks the command sender to start one first. `/join` displays a reminder to use `/play`; it does not join the call by itself.

## Commands

| Command | Description |
| --- | --- |
| `/help` | Show available commands |
| `/ping` | Check whether the bot responds |
| `/play <query or URL>` | Play now if idle; otherwise add the track to the queue |
| `/playnow <query or URL>` | Start immediately and put the current track at the front of the queue |
| `/np` | Show the current track and queue length |
| `/stats` | Show playback and queue status |
| `/pause` | Pause playback |
| `/resume` | Resume playback |
| `/skip` | Skip to the next queued track |
| `/stop` | Stop playback and leave the call, retaining queued tracks |
| `/end` | Stop playback, clear the queue, and leave the call |
| `/leave` | Leave the group video chat |
| `/join` | Show the instructions for starting playback |

The now-playing message also has Pause, Resume, Skip, and Stop buttons.

## Development

Run the tests and build the binary:

```sh
go test ./...
go build -o ./bin/musi ./cmd/musi
```

`SUPABASE_DATABASE_URL` is optional. When configured, Musi connects to PostgreSQL and creates the `musi_groups` table at startup. Playback queue state is held in memory.

## Troubleshooting

- **`TELEGRAM_BOT_TOKEN is required`**: Set it in `.env`, export it into the shell, or provide it to Docker.
- **`load NTgCalls` or `libntgcalls.so` not found**: On Linux x86_64, run `./scripts/install-ntgcalls.sh`. For Docker, rebuild with the commands above.
- **FFmpeg or `yt-dlp` errors**: Confirm both are installed for local runs and that the source URL is accessible.
- **Musi asks you to start a video chat**: Start a group video chat in the target group, then retry `/play`.
- **Audio playback issues**: Review the structured logs for source-resolution, FFmpeg, PCM, and group-call connection diagnostics.

Passing unit tests or building the binary does not verify audible playback in a real Telegram group call.
