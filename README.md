# Gator - RSS Feed Aggregator CLI

Gator is a command-line RSS feed aggregator that allows you to follow, collect, and browse posts from your favorite RSS feeds.

## Prerequisites

Before installing Gator, make sure you have the following installed:

- **Go** (1.21 or higher) - [Installation Guide](https://golang.org/doc/install)
- **PostgreSQL** - [Installation Guide](https://www.postgresql.org/download/)

## Installation

Install Gator using `go install`:

```bash
go install github.com/w00fx/blog-aggr@latest
```

This will compile and install the `blog-aggr` binary to your `$GOPATH/bin` directory.

## Configuration

Gator requires a configuration file to connect to your PostgreSQL database.

1. Create a file named `.gatorconfig.json` in your home directory:

```bash
touch ~/.gatorconfig.json
```

2. Add the following content to the file:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

Replace `username` and `password` with your PostgreSQL credentials.

3. Create the database:

```bash
createdb gator
```

4. Run the database migrations using [Goose](https://github.com/pressly/goose):

```bash
goose -dir sql/schema postgres "your_connection_string" up
```

## Usage

### User Management

Register a new user:
```bash
gator register <username>
```

Login as an existing user:
```bash
gator login <username>
```

List all users:
```bash
gator users
```

### Feed Management

Add a new feed:
```bash
gator addfeed <name> <url>
```

List all feeds:
```bash
gator feeds
```

Follow a feed:
```bash
gator follow <url>
```

Unfollow a feed:
```bash
gator unfollow <url>
```

List feeds you're following:
```bash
gator following
```

### Aggregation

Start the feed aggregator (runs continuously):
```bash
gator agg <time_between_requests>
```

Example:
```bash
gator agg 1m    # Fetch feeds every 1 minute
gator agg 30s   # Fetch feeds every 30 seconds
```

### Browsing Posts

Browse posts from feeds you follow:
```bash
gator browse         # Shows 2 posts (default)
gator browse 10      # Shows 10 posts
```

### Database Reset

Reset the database (delete all users and data):
```bash
gator reset
```

## Example RSS Feeds

Here are some feeds to get you started:

- Boot.dev Blog: `https://blog.boot.dev/index.xml`
- TechCrunch: `https://techcrunch.com/feed/`
- Hacker News: `https://news.ycombinator.com/rss`

## Development

For development, you can run the program directly:

```bash
go run . <command> [args]
```

Build the binary:

```bash
go build -o gator
```
