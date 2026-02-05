package creational

import "fmt"

var builders = map[string]func(string) string{
	"AbstractFactory": func(input string) string {
		return fmt.Sprintf("select adapter family (native/gorm, cache) for tenant %s", input)
	},
	"Builder":       func(input string) string { return fmt.Sprintf("compose journal draft from command payload %s", input) },
	"FactoryMethod": func(input string) string { return fmt.Sprintf("instantiate validator/posting strategy for %s", input) },
	"Prototype":     func(input string) string { return fmt.Sprintf("clone recurring journal template %s", input) },
	"Singleton":     func(input string) string { return fmt.Sprintf("reuse account metadata registry for %s", input) },
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
