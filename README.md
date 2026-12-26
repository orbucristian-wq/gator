# Gator

Gator is a multi-user RSS feed aggregator CLI written in Go and backed by PostgreSQL. It lets you register users, add and follow RSS feeds, continuously fetch posts in the background, and browse recent posts directly from your terminal.

## Prerequisites

Before installing and running `gator`, make sure you have the following installed:

- **Go** (1.22+ recommended) — [Download Go](https://go.dev/dl/)
- **PostgreSQL** — [Download PostgreSQL](https://www.postgresql.org/download/)
- **Goose** (for applying database migrations):
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

## Installation

Install the compiled `gator` CLI directly with `go install`:

```bash
go install github.com/orbucristian-wq/gator@latest
```

Make sure your Go binary directory (`$(go env GOPATH)/bin`, usually `~/go/bin`) is on your `PATH`. Once installed, `gator` is a standalone statically compiled binary that you can run from anywhere without invoking `go run .`.

## Setup

### 1. Create the PostgreSQL Database

Start PostgreSQL and create a database named `gator`:

```bash
createdb gator
```

(Or inside `psql`: `CREATE DATABASE gator;`)

### 2. Apply Database Migrations

Clone this repository (if you haven't already) and run the Goose migrations from `sql/schema`:

```bash
git clone https://github.com/orbucristian-wq/gator.git
cd gator
goose -dir sql/schema postgres "postgres://<username>:<password>@localhost:5432/gator?sslmode=disable" up
```

> On macOS with Homebrew Postgres (no password by default), the connection string is typically `postgres://<your-macos-user>@localhost:5432/gator?sslmode=disable`.

### 3. Configure `~/.gatorconfig.json`

Create a `.gatorconfig.json` file in your home directory (`~/.gatorconfig.json`) containing your PostgreSQL connection URL:

```json
{
  "db_url": "postgres://<username>:<password>@localhost:5432/gator?sslmode=disable"
}
```

The `current_user_name` field will be populated automatically when you register or log in.

## Usage & Commands

### Users
- **Register a new user** (and log in as them):
  ```bash
  gator register <username>
  ```
- **Log in as an existing user**:
  ```bash
  gator login <username>
  ```
- **List all users** (marks the currently logged-in user):
  ```bash
  gator users
  ```

### Feeds & Follows
- **Add a new RSS feed** (automatically follows it for the current user):
  ```bash
  gator addfeed "<feed_name>" "<feed_url>"
  ```
  Example:
  ```bash
  gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
  ```
- **List all feeds** across all users:
  ```bash
  gator feeds
  ```
- **Follow an existing feed** by URL:
  ```bash
  gator follow "<feed_url>"
  ```
- **List feeds the current user follows**:
  ```bash
  gator following
  ```
- **Unfollow a feed** by URL:
  ```bash
  gator unfollow "<feed_url>"
  ```

### Aggregating & Browsing Posts
- **Start the feed aggregator** (runs continuously on the given interval, e.g., `1m`, `30s`, `1h`; press `Ctrl+C` to stop):
  ```bash
  gator agg 1m
  ```
- **Browse recent posts** from followed feeds (defaults to `2` posts if no limit is given):
  ```bash
  gator browse
  gator browse 10
  ```

### Maintenance
- **Reset the database** (deletes all users, feeds, follows, and posts):
  ```bash
  gator reset
  ```
