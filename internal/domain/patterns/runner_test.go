package patterns

import "testing"

func TestRunAllPatterns(t *testing.T) {
	names := []string{
		"AbstractFactory", "Builder", "FactoryMethod", "Prototype", "Singleton",
		"Adapter", "Bridge", "Composite", "Decorator", "Facade", "Flyweight", "Proxy",
		"ChainOfResponsibility", "Command", "Iterator", "Mediator", "Memento", "Observer", "State", "Strategy", "TemplateMethod", "Visitor",
	}

	for _, name := range names {
		category, result, err := Run(name, "demo")
		if err != nil {
			t.Fatalf("pattern %s failed: %v", name, err)
		}
		if category == "" || result == "" {
			t.Fatalf("pattern %s returned empty output", name)
		}
	}
}
