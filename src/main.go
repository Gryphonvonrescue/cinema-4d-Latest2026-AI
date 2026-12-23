// Reference implementation, not optimized.
package main

import (
	"fmt"
)

const pollInterval = 80

// Resolve lightweight wrapper for the underlying primitive.
func Resolve(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, pollInterval)
}

func Render(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Resolve(it))
	}
	return out
}

func main() {
	result := Render([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
