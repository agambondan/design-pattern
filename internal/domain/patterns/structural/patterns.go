package structural

import "fmt"

var builders = map[string]func(string) string{
	"Adapter": func(input string) string { return fmt.Sprintf("adapter translates legacy contract for %s", input) },
	"Bridge": func(input string) string {
		return fmt.Sprintf("bridge decouples abstraction and implementation for %s", input)
	},
	"Composite": func(input string) string { return fmt.Sprintf("composite treats tree nodes uniformly for %s", input) },
	"Decorator": func(input string) string { return fmt.Sprintf("decorator adds runtime behavior layers for %s", input) },
	"Facade":    func(input string) string { return fmt.Sprintf("facade exposes simplified subsystem API for %s", input) },
	"Flyweight": func(input string) string { return fmt.Sprintf("flyweight reuses shared intrinsic state for %s", input) },
	"Proxy": func(input string) string {
		return fmt.Sprintf("proxy controls access to expensive object for %s", input)
	},
}

func Run(name, input string) (string, bool) {
	fn, ok := builders[name]
	if !ok {
		return "", false
	}
	return fn(input), true
}
