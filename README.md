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

## Docker and Kubernetes

The `Dockerfile` builds the bot in a Go image and copies the binary into a small alpine image. To run just the container:

```bash
docker build -t fa-schedule:latest .
docker run --rm --env-file config.env fa-schedule:latest
```

The Helm chart in `k8-golang-demo/` runs it in a cluster (minikube here):

```bash
minikube image build -t fa-schedule:latest .
kubectl create secret generic fa-schedule-telegram --from-literal=TELEGRAM_TOKEN=<your token>
helm upgrade --install fa-schedule ./k8-golang-demo
```

- The image has no `config.env`, so the token comes from the `fa-schedule-telegram` Secret as the `TELEGRAM_TOKEN` environment variable. The Secret name and key are set under `telegram` in `values.yaml`.
- `pullPolicy` is `Never`, so the cluster only uses an image it already has. `minikube image build` builds it right inside minikube. Don't rely on `minikube image load` for updates: it doesn't replace an existing `fa-schedule:latest` that a pod is using.
- After rebuilding the image, run `kubectl rollout restart deployment/fa-schedule-k8-golang-demo`. The tag stays `latest`, so Kubernetes won't notice the new image by itself.
- Keep one replica: Telegram allows only one long-polling client per bot, a second pod gets `409 Conflict`. Autoscaling is off for the same reason. This also counts copies outside the cluster, so stop the pod (or minikube) before `go run .` or `docker run` with the same token.
- There are no liveness or readiness probes, because the bot doesn't serve HTTP.

## Usage

`/start` and `/help` explain the format. Send the group name and a date range in one message, separated by `;`:

```
ПИ22-4в;11-03;11-08
```

Dates are `MM-DD`, and the year is filled in automatically: the start date gets the year that puts it closest to today, and the end date is the first such day on or after the start. So `12-28;01-10` works across the new year, and asking for `01-12;01-17` in late December gives next January. If you need a specific year, write the full date, e.g. `2027-01-12`. Spaces around `;` are fine. One request can cover up to 31 days.

If the message can't be parsed, the group isn't found, or ruz.fa.ru doesn't answer, the bot replies with what went wrong instead of crashing.

The bot calls two endpoints of `https://ruz.fa.ru/api`:

- `GET /search?term=<group>&type=group` to find the group id (an exact name match wins, otherwise the first result)
- `GET /schedule/group/<id>?start=2026-11-03&finish=2026-11-08&lng=1` to get the classes

Each class is sent back as a separate message: date and weekday, time, discipline and type of class, room, lecturer.

## Project structure

```
main.go          config, bot setup, shutdown on SIGINT/SIGTERM
config/          reads TELEGRAM_TOKEN from config.env or the environment
handler/         Telegram update loop, commands, request parsing (request.go)
service/         HTTP client for ruz.fa.ru
model/           Group and Class structs for the API JSON
Dockerfile       multi-stage build of the bot image
k8-golang-demo/  Helm chart for running the bot in Kubernetes
```

## Tests

```bash
go test ./...
```

Request parsing (formats, year rollover, errors) is covered in `handler/request_test.go`, the ruz.fa.ru client in `service/schedule_test.go` with a fake HTTP server.
