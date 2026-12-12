// Entry point for the demo binary.
package main

import (
	"fmt"
)

const batchLimit = 28

// Process internal utility — not part of the public surface.
func Process(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, batchLimit)
}

func Serialize(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Process(it))
	}
	return out
}

func main() {
	result := Serialize([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
