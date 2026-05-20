# 🌐 World Clock CLI

A medium-sized Go CLI application for working with timezones around the world.

## Features

| Option | Feature |
|--------|---------|
| `1` | Look up current time in any IANA timezone |
| `2` | Compare times across multiple timezones side-by-side |
| `3` | Add a timezone to your personal favorites |
| `4` | View all favorites with live times |
| `5` | Remove a timezone from favorites |
| `6` | World clock — live view of 17 major cities |
| `7` | Search timezones by keyword |

## Project Structure

```
worldclock/
├── main.go                        # Entry point
├── go.mod
├── cmd/
│   └── root.go                    # CLI menu & command handlers
└── internal/
    ├── timezone/
    │   └── timezone.go            # Time lookup, search, major cities
    ├── display/
    │   └── display.go             # Colored terminal output
    └── storage/
        └── storage.go             # Persistent favorites (~/.worldclock_favorites.json)
```

## Run

```bash
go run .
```

## Build

```bash
go build -o worldclock .
./worldclock
```

## Timezone Format

Use IANA timezone strings, for example:
- `America/New_York`
- `Europe/London`
- `Asia/Tokyo`
- `Australia/Sydney`
- `UTC`

Use option **7** to search for valid timezone names.

## Favorites Persistence

Favorites are saved to `~/.worldclock_favorites.json` and persist across sessions.
