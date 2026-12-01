package typescript

import (
	"fmt"

	"go.yorun.ai/skel/internal/util/nameutil"
	"go.yorun.ai/skel/schema"
)

type _DistSymbol struct {
	skel string
	pos  schema.Position
}

type _DistSymbols map[string]_DistSymbol

func (s _DistSymbols) add(name, skel string, pos schema.Position) error {
	if previous, ok := s[name]; ok {
		return fmt.Errorf("%s: TypeScript dist name %q for %s conflicts with %s at %s", pos, name, skel, previous.skel, previous.pos)
	}
	s[name] = _DistSymbol{skel: skel, pos: pos}
	return nil
}

// The selected domain owns the types and values exported from this module.
// Imported types use their peer package namespace.
func (g *_Gen) validateDistNames() error {
	types := _DistSymbols{}
	for _, d := range g.apiView.Data {
		if err := types.add(d.Domain+"."+transDataName(d), "data "+d.Domain+"."+d.Name, d.Pos); err != nil {
			return err
		}
	}
	for _, e := range g.apiView.Enums {
		if err := types.add(e.Domain+"."+transEnumName(e), "enum "+e.Domain+"."+e.Name, e.Pos); err != nil {
			return err
		}
	}

	values := _DistSymbols{}
	for _, service := range g.apiView.Services {
		fullName := g.domain.Name() + "." + service.Name
		names := buildServiceNames(service.Name)
		for _, name := range []string{names.SpecName, names.FactoryName} {
			if err := values.add(name, fullName, service.Pos); err != nil {
				return err
			}
		}
		methods := _DistSymbols{}
		for _, method := range service.Methods {
			methodName := fullName + "." + method.Name
			if err := methods.add(nameutil.ToLowerCamel(method.Name), methodName, method.Pos); err != nil {
				return err
			}
		}
	}

	return nil
}
