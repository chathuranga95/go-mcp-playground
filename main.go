package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// DateTimeResult is the structure returned by the tool
// {dateString, year, month, day, timeString, hour, minute, seconds}
type DateTimeResult struct {
	DateString string `json:"dateString"`
	Year       int    `json:"year"`
	Month      int    `json:"month"`
	Day        int    `json:"day"`
	TimeString string `json:"timeString"`
	Hour       int    `json:"hour"`
	Minute     int    `json:"minute"`
	Seconds    int    `json:"seconds"`
}

func getCurrentDateTimeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	now := time.Now()
	result := DateTimeResult{
		DateString: now.Format("2006-01-02"),
		Year:       now.Year(),
		Month:      int(now.Month()),
		Day:        now.Day(),
		TimeString: now.Format("15:04:05"),
		Hour:       now.Hour(),
		Minute:     now.Minute(),
		Seconds:    now.Second(),
	}
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError("Failed to marshal result"), nil
	}
	return mcp.NewToolResultText(string(jsonBytes)), nil
}

func jsonContentTypeWrapper(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
	})
}

func main() {
	s := server.NewMCPServer(
		"DateTime MCP Server",
		"1.0.0",
	)

	// Define the tool (no input parameters)
	dateTimeTool := mcp.NewTool(
		"get_current_datetime",
		mcp.WithDescription("Get the current date and time as an object with dateString, year, month, day, timeString, hour, minute, seconds."),
	)

	s.AddTool(dateTimeTool, getCurrentDateTimeHandler)

	httpServer := server.NewStreamableHTTPServer(s)

	http.Handle("/mcp", jsonContentTypeWrapper(httpServer))
	fmt.Printf("HTTP server listening on :9091/mcp\n")
	http.ListenAndServe(":9091", nil)

	// fmt.Println("MCP server running (stdio mode)")
	// if err := server.ServeStdio(s); err != nil {
	// 	fmt.Printf("Server error: %v\n", err)
	// }
}
