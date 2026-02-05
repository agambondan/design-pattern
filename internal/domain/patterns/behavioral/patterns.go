package behavioral

import "fmt"

var builders = map[string]func(string) string{
	"ChainOfResponsibility": func(input string) string { return fmt.Sprintf("run accounting validations chain for %s", input) },
	"Command":               func(input string) string { return fmt.Sprintf("wrap posting as executable command %s", input) },
	"Iterator":              func(input string) string { return fmt.Sprintf("iterate ledger balances/movements for %s", input) },
	"Mediator": func(input string) string {
		return fmt.Sprintf("coordinate validator, policy and repositories for %s", input)
	},
	"Memento":  func(input string) string { return fmt.Sprintf("snapshot draft before posting %s", input) },
	"Observer": func(input string) string { return fmt.Sprintf("publish journal-posted event for %s", input) },
	"State":    func(input string) string { return fmt.Sprintf("manage Draft->Validated->Posted state for %s", input) },
	"Strategy": func(input string) string {
		return fmt.Sprintf("choose posting strategy immediate/deferred for %s", input)
	},
	"TemplateMethod": func(input string) string { return fmt.Sprintf("enforce posting skeleton steps for %s", input) },
	"Visitor":        func(input string) string { return fmt.Sprintf("derive trial-balance projection visitor for %s", input) },
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
