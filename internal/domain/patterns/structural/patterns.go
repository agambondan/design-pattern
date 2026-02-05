package structural

import "fmt"

var builders = map[string]func(string) string{
	"Adapter": func(input string) string {
		return fmt.Sprintf("normalize external document into journal draft %s", input)
	},
	"Bridge": func(input string) string {
		return fmt.Sprintf("bridge posting usecase with storage implementation %s", input)
	},
	"Composite": func(input string) string { return fmt.Sprintf("treat journal lines batch as aggregate tree %s", input) },
	"Decorator": func(input string) string {
		return fmt.Sprintf("decorate posting pipeline with audit/metrics for %s", input)
	},
	"Facade": func(input string) string {
		return fmt.Sprintf("expose simple draft-validate-post facade for %s", input)
	},
	"Flyweight": func(input string) string { return fmt.Sprintf("share immutable account attributes for %s", input) },
	"Proxy":     func(input string) string { return fmt.Sprintf("guard ledger read/write by tenant policy %s", input) },
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
