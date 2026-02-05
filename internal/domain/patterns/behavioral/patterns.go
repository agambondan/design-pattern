package behavioral

import "fmt"

var builders = map[string]func(string) string{
	"ChainOfResponsibility": func(input string) string { return fmt.Sprintf("chain routes %s through ordered handlers", input) },
	"Command":               func(input string) string { return fmt.Sprintf("command encapsulates %s as executable request", input) },
	"Iterator":              func(input string) string { return fmt.Sprintf("iterator traverses aggregate for %s", input) },
	"Mediator": func(input string) string {
		return fmt.Sprintf("mediator coordinates colleague interactions for %s", input)
	},
	"Memento":  func(input string) string { return fmt.Sprintf("memento snapshots and restores state for %s", input) },
	"Observer": func(input string) string { return fmt.Sprintf("observer fan-outs update events for %s", input) },
	"State": func(input string) string {
		return fmt.Sprintf("state changes behavior by internal state for %s", input)
	},
	"Strategy":       func(input string) string { return fmt.Sprintf("strategy swaps algorithm policy for %s", input) },
	"TemplateMethod": func(input string) string { return fmt.Sprintf("template method fixes workflow skeleton for %s", input) },
	"Visitor": func(input string) string {
		return fmt.Sprintf("visitor applies operation across object graph for %s", input)
	},
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
