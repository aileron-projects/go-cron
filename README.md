<!-- markdownlint-disable MD013 MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-cron?sort=semver)](https://github.com/aileron-projects/go-cron/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-cron.svg)](https://pkg.go.dev/github.com/aileron-projects/go-cron)
[![Test](https://github.com/aileron-projects/go-cron/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-cron/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-cron)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-cron)

</div>

# go-cron

**A lightweight cron expression parser and job scheduler for Go. Zero dependencies.**

## Features

- Cron expression parser with optional seconds and timezone
- Aliases (`@daily`, `@monday`, ...) and `@every <duration>`
- Job scheduler with concurrency limit, retry, and event hooks
- Panic-safe job execution

## Installation

```sh
go get github.com/aileron-projects/go-cron
```

Requires Go 1.26 or later (see [go.mod](./go.mod)).

## Quick start

### Run a job

```go
c, err := cron.NewCron(&cron.Config{
    Crontab: "*/5 * * * * *", // Every 5 seconds.
    JobFunc: func(ctx context.Context) error {
        log.Println("tick")
        return nil
    },
})
if err != nil {
    log.Fatal(err)
}

go c.Start()   // Start blocks, so run it in a goroutine if needed.
defer c.Stop() // Stops scheduling new jobs. Running jobs are not interrupted.
```

Main options of `cron.Config`:

| Field            | Description                                                   | Default              |
| :--------------- | :------------------------------------------------------------ | :------------------- |
| `Crontab`        | Cron expression                                               | (required)           |
| `JobFunc`        | Job to run                                                    | (required)           |
| `MaxConcurrency` | Max number of jobs running at once. Excess runs are declined. | `1`                  |
| `MaxRetry`       | Max number of retries when `JobFunc` returns an error         | `0` (no retry)       |
| `WithContext`    | Provides the `context.Context` for each run                   | `context.Background` |
| `EventHook`      | Receives job events (run, declined, failed, panicked, ...)    | none                 |

See [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-cron#Config) for the full reference,
including the list of events.

### Calculate the next time

```go
ct, err := cron.Parse("0 0 0 */5 * *") // Every 5 days at 00:00:00.
if err != nil {
    log.Fatal(err)
}
ct.Next()                                                  // Next time from now.
ct.NextAfter(time.Date(2026, 7, 31, 0, 0, 0, 0, time.UTC)) // 2026-08-01 00:00:00 UTC
```

## Crontab syntax

```txt
TZ=UTC * * * * * *
|      | | | | | |
|      | | | | | |- Day of week
|      | | | | |--- Month
|      | | | |----- Day of month
|      | | |------- Hour
|      | |--------- Minute
|      |----------- Second (Optional)
|------------------ Timezone (Optional)
```

| Field        | Required |     Values      | Special characters |
| :----------- | :------: | :-------------: | :----------------: |
| Timezone     |    No    |  Timezone name  |                    |
| Second       |    No    |      0-59       |  `*` `/` `,` `-`   |
| Minute       |   Yes    |      0-59       |  `*` `/` `,` `-`   |
| Hour         |   Yes    |      0-23       |  `*` `/` `,` `-`   |
| Day of month |   Yes    |      1-31       |  `*` `/` `,` `-`   |
| Month        |   Yes    | 1-12 or JAN-DEC |  `*` `/` `,` `-`   |
| Day of week  |   Yes    | 0-6 or SUN-SAT  |  `*` `/` `,` `-`   |

> [!IMPORTANT]
> "Day of month" and "Day of week" are combined with **AND** (standard cron uses OR).

### Timezone and DST

Schedules are evaluated in the wall clock time of the timezone.
If `TZ=` is omitted, the local timezone (`time.Local`) is used.

In timezones with daylight saving time (DST), the following rules apply:

- **When DST starts**, scheduled times that do not exist are **skipped**.
  For example, when the clock jumps from 02:00 to 03:00, `0 30 2 * * *` does not run on that day.
- **When DST ends**, scheduled times that occur twice run **only once**.
  For example, when the clock goes back from 02:00 to 01:00, `0 30 1 * * *` runs once on that day.
  Jobs such as `* * * * * *` do not run during the repeated hour.

> [!TIP]
> Use `TZ=UTC` to avoid DST effects. UTC has no DST.

### Aliases

| Alias                     | Equivalent                  |
| :------------------------ | :-------------------------- |
| `CRON_TZ=`                | `TZ=`                       |
| `@monthly`                | `0 0 1 * *`                 |
| `@weekly`                 | `0 0 * * 0`                 |
| `@daily`                  | `0 0 * * *`                 |
| `@hourly`                 | `0 * * * *`                 |
| `@sunday` ... `@saturday` | `0 0 * * 0` ... `0 0 * * 6` |

Aliases can be combined with a timezone, e.g. `TZ=Asia/Tokyo @daily`.

### `@every <duration>`

Takes a duration in the [time.ParseDuration](https://pkg.go.dev/time#ParseDuration) format
that is greater than `0s` and less than `24h`. It is converted to an equivalent cron expression.

| Duration    | Resolved cron       |
| :---------- | :------------------ |
| `1s`        | `*/1 * * * * *`     |
| `15m30s`    | `*/30 */15 * * * *` |
| `1h30m`     | `0 */30 */1 * * *`  |
| `0s`, `24h` | error               |

## Docs & Examples

- [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-cron)
- [example_test.go](./example_test.go)
- [examples/cronjob/](./examples/cronjob/): simple cron job
- [examples/eventhook/](./examples/eventhook/): event hook

## References

- [robfig/cron](https://github.com/robfig/cron)
- [go-co-op/gocron](https://github.com/go-co-op/gocron)
- [Wikipedia: Cron](https://en.wikipedia.org/wiki/Cron)
- [crontab.guru](https://crontab.guru/)
