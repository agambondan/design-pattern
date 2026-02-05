package creational

import "fmt"

var builders = map[string]func(string) string{
	"AbstractFactory": func(input string) string { return fmt.Sprintf("abstract factory builds coherent family for %s", input) },
	"Builder":         func(input string) string { return fmt.Sprintf("builder assembles step-by-step artifact for %s", input) },
	"FactoryMethod": func(input string) string {
		return fmt.Sprintf("factory method instantiates concrete product for %s", input)
	},
	"Prototype": func(input string) string { return fmt.Sprintf("prototype clones seed object for %s", input) },
	"Singleton": func(input string) string { return fmt.Sprintf("singleton shares global instance for %s", input) },
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
