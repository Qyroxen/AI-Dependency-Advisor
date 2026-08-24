package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Dep struct {
	Name    string
	Version string
	Status  string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: dep-advisor <go.mod|package.json|requirements.txt>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	var deps []Dep
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			dep := Dep{Name: parts[0], Version: parts[1]}
			if strings.Contains(dep.Version, "latest") || strings.Contains(dep.Version, "*") {
				dep.Status = "UNPINNED"
			} else if strings.Contains(dep.Version, "^") || strings.Contains(dep.Version, "~") {
				dep.Status = "FLOATING"
			} else {
				dep.Status = "PINNED"
			}
			deps = append(deps, dep)
		}
	}
	fmt.Printf("Dependency Advisor\n")
	fmt.Printf("==================\n")
	fmt.Printf("Total dependencies: %d\n\n", len(deps))
	for _, d := range deps {
		icon := "OK"
		if d.Status != "PINNED" {
			icon = "!!"
		}
		fmt.Printf("  [%s] %-30s %s (%s)\n", icon, d.Name, d.Version, d.Status)
	}
}