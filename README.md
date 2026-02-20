# Sploit-API

Sploit-API is a lightweight Go web server that acts as a simple proxy for the [Sploitus](https://sploitus.com/) API. It exposes a single GET endpoint, allowing you to easily query exploits and tools programmatically, returning the results in cleanly structured JSON.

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
