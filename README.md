# faSchedule

Telegram bot that sends the class schedule for a Financial University group. It looks up the group and pulls the timetable from the university's schedule service at `ruz.fa.ru`.

Stack: Go 1.24, [go-telegram-bot-api v5](https://github.com/go-telegram-bot-api/telegram-bot-api), plain `net/http` for the schedule API.

## How to run

You need a bot token from [BotFather](https://t.me/BotFather).

```bash
echo "TELEGRAM_TOKEN=<your token>" > config.env
go run .
```

`config.env` is read from the working directory and is in `.gitignore`. If the file is missing, the bot uses the `TELEGRAM_TOKEN` environment variable instead. The bot works with long polling, so it doesn't need a public URL or open port.

## Usage

`/start` and `/help` explain the format. Send the group name and a date range in one message, separated by `;`, with dates as `MM-DD`:

```
<group>;02-09;02-14
```

The bot calls two endpoints of `https://ruz.fa.ru/api`:

- `GET /search?term=<group>&type=group` to find the group id (the first match is used)
- `GET /schedule/group/<id>?start=2026-02-09&finish=2026-02-14&lng=1` to get the classes

Each class is sent back as a separate message: date and weekday, time, discipline and type of class, room, lecturer.

## Project structure

```
main.go      config, bot setup, shutdown on SIGINT/SIGTERM
config/      reads TELEGRAM_TOKEN from config.env or the environment
handler/     Telegram update loop, commands, message parsing
service/     HTTP client for ruz.fa.ru
model/       Group and Class structs for the API JSON
```

## Known limitations

- The year is hardcoded, dates are always sent as `2026-MM-DD`.
- No input validation yet. A message without two `;`, or a group the search can't find, makes the handler panic and the bot stops. Network errors in `service/` also exit the process (`os.Exit` / `log.Fatal`).
- Spaces around `;` aren't trimmed, so `group; 02-09; 02-14` won't work.
- If there are no classes in the range, the bot sends nothing.
- The API base URL is hardcoded in `main.go`.
- No tests yet.
