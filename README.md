<div align="center">
  <img src="./assets/musi-telegram-music-logo.png" alt="Musi - Listen. Together." width="720">
</div>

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
