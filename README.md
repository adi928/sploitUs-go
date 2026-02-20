# sploitUs-go

A lightweight Go REST API that wraps [Sploitus](https://sploitus.com/) — built for programmatic and LLM consumption.

Most exploit search tools (searchsploit, direct Vulners API, etc.) are designed for humans at a terminal. This project bridges that gap by exposing Sploitus data over a simple HTTP interface with clean JSON responses, making it easy to plug into AI agents, MCP tool chains, or any automated security workflow.

**Why not just use the Vulners API directly?** Vulners manages the underlying vulnerability database but enforces strict rate limits. sploitUs-go wraps the Sploitus aggregation layer instead, adding an in-memory LRU cache on top to make repeated or high-frequency queries practical.

> ⚠️ **Intended for security research, penetration testing labs, and educational use only.** Use responsibly and only against systems you have explicit permission to test.

## Features

- **JSON Output**: Returns pure, structured JSON originally provided by Sploitus.
- **Easy Querying**: Search for exploits or tools using simple HTTP GET parameters.
- **Pagination**: Supports the native Sploitus pagination features via the `offset` parameter. 
- **Robust Error Handling**: Safely enforces 10-second request timeouts, structured JSON error returns, and automatic retry capabilities on `429 Too Many Requests`.
- **Intelligent Caching**: Automatically caches recent queries for 5 minutes using an in-memory LRU cache to reduce Sploitus rate limits drastically.
- **Lightweight**: Written purely in Go standard library `net/http` and the `hashicorp/golang-lru` concurrency module.

## Running the Server

1. Build the server binary:
   ```bash
   go build -o sploit-api main.go
   ```
2. Start the server:
   ```bash
   ./sploit-api
   ```

The server will begin listening strictly on port `8080`.

## API Usage

### Endpoint
`GET /search`

### Parameters

- `query` (required): The search terms you want to find.
- `type` (optional): `exploits` (default) or `tools`.
- `sort` (optional): `default` (default), `date`, or `score`.
- `offset` (optional): The results offset for pagination. Default is `0`.

### Examples

**Search for "gobuster" tools:**
```bash
curl "http://localhost:8080/search?query=gobuster&type=tools"
```

**Search for "Linux Kernel" exploits, sorted by date:**
```bash
curl "http://localhost:8080/search?query=Linux%20Kernel&type=exploits&sort=date"
```
