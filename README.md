# Go MCP Playground

A simple Model Context Protocol (MCP) server implementation in Go which can be used as a playground for Go based MCP server implementations and experiments.

## Overview

This project demonstrates how to build an MCP server using the [mcp-go](https://github.com/mark3labs/mcp-go) library.


## Tool Details

### `get_current_datetime`

Returns the current date and time as a JSON object with the following fields:

```json
{
  "dateString": "2024-01-15",
  "year": 2024,
  "month": 1,
  "day": 15,
  "timeString": "14:30:45",
  "hour": 14,
  "minute": 30,
  "seconds": 45
}
```

## Prerequisites

- Go 1.24.2 or later

## Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd go-mcp-playground
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

## Usage

### Running the Server

Start the HTTP server:

```bash
go run main.go
```

The server will start listening on port 9091 at the `/mcp` endpoint.

### Testing the Server

You can test the server using curl:

```bash
curl -X POST http://localhost:9091/mcp \
  -H "Content-Type: application/json" \
  -d '{"method": "tools/call", "params": {"name": "get_current_datetime", "arguments": {}}}'
```

## Alternative Modes

The server is currently configured to run in HTTP mode. There's commented code for running in stdio mode:

```go
// Uncomment these lines to run in stdio mode instead
// fmt.Println("MCP server running (stdio mode)")
// if err := server.ServeStdio(s); err != nil {
//     fmt.Printf("Server error: %v\n", err)
// }
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is provided as-is for educational and demonstration purposes.
