package environment

import "slices"

type Environment string

const (
	Development = "development"
	Production  = "prod"
	Sandbox     = "sandbox"
	Test        = "test"
)

func IsValid(env string) bool {
	valid := []string{Development, Production, Sandbox, Test}
	return slices.Contains(valid, env)
}

func (e Environment) String() string {
	return string(e)
}

func (e Environment) IsProduction() bool {
	return e == Production
}

func (e Environment) IsSandbox() bool {
	return e == Sandbox
}

func (e Environment) IsDevelopment() bool {
	return e == Development
}

func (e Environment) IsTest() bool {
	return e == Test
}

func FromString(env string) Environment {
	switch env {
	case "prod":
		return Production
	case "sandbox":
		return Sandbox
	case "test":
		return Test
	}
	return Development
}
