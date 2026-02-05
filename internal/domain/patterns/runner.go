package patterns

import (
	"errors"

	"github.com/agambondan/design-pattern/internal/domain/patterns/behavioral"
	"github.com/agambondan/design-pattern/internal/domain/patterns/creational"
	"github.com/agambondan/design-pattern/internal/domain/patterns/structural"
)

func Run(patternName, input string) (category, result string, err error) {
	if out, ok := creational.Run(patternName, input); ok {
		return "creational", out, nil
	}
	if out, ok := structural.Run(patternName, input); ok {
		return "structural", out, nil
	}
	if out, ok := behavioral.Run(patternName, input); ok {
		return "behavioral", out, nil
	}
	return "", "", errors.New("unsupported pattern")
}
