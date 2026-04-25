package main

import "fmt"

// ConsoleLogger — real implementation
type ConsoleLogger struct{ Verbose bool }

func (c *ConsoleLogger) Log(msg string) {
    fmt.Println(msg)
}

// LogEvent accepts 'any' — the empty interface
// Could be a string, int, struct, map — anything
func (c *ConsoleLogger) LogEvent(event string, data any) {
    if !c.Verbose { return }

    // Type switch to handle different data types
    switch v := data.(type) {
    case string:
        fmt.Printf("[EVENT] %s: %s\n", event, v)
    case int:
        fmt.Printf("[EVENT] %s: %d\n", event, v)
    case Fighter:
        fmt.Printf("[EVENT] %s: %s\n", event, v.Status())
    default:
        fmt.Printf("[EVENT] %s: %v\n", event, v)
    }
}
