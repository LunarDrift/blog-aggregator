# Gator - RSS Feed Aggregator

Gator is a command-line RSS feed aggregator. It lets you follow RSS feeds, automatically scrape them in the background, and browse the latest posts from your terminal.

## Prerequisites

- [Go](https://golang.org/doc/install)
- [PostgreSQL](https://www.postgresql.org/download/)

## Installation

```bash
go install github.com/LunarDrift/blog-aggregator@latest
```

This will install the `gator` binary to your `$GOPATH/bin`. Make sure that directory is in your `PATH`.

## Configuration

Gator looks for a config file at `~/.gatorconfig.json`. Create it with the following structure:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your PostgreSQL credentials.

### Setting up the database

Once PostgreSQL is running and your config file is in place, run the migrations to set up the database schema:

```bash
goose -dir sql/schema postgres "your-connection-string" up
```

## Commands

### User management

Register a new user:

```bash
gator register <username>
```

Log in as an existing user:

```bash
gator login <username>
```

List all users:

```bash
gator users
```

### Feed management

Add a new RSS feed and follow it:

```bash
gator addfeed "Feed Name" https://example.com/feed.xml
```

List all available feeds:

```bash
gator feeds
```

Follow an existing feed:

```bash
gator follow https://example.com/feed.xml
```

Unfollow a feed:

```bash
gator unfollow https://example.com/feed.xml
```

List feeds you're currently following:

```bash
gator following
```

### Scraping & browsing

Start the scraper (runs continuously, fetching feeds at the given interval):

```bash
gator agg 1m
```

Common interval formats: `30s`, `1m`, `5m`, `1h`. It's recommended to leave this running in a separate terminal while you browse.

Browse the latest posts from feeds you follow:

```bash
gator browse        # defaults to 2 posts
gator browse 10     # show 10 posts
```

## Example workflow

```bash
# Register and log in
gator register alice
gator login alice

# Add some feeds
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator addfeed "Boot.dev Blog" https://www.boot.dev/blog/index.xml
gator addfeed "TechCrunch" https://techcrunch.com/feed/

# Start scraping in a separate terminal
gator agg 1m

# Browse posts
gator browse 5
```
