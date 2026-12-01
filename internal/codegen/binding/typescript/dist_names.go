package typescript

import (
	"fmt"

	"go.yorun.ai/skel/internal/codegen"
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
		// A recursive or shared type can be reached from several API roots.
		if previous.skel == skel {
			return nil
		}
		return fmt.Errorf("%s: TypeScript dist name %q for %s conflicts with %s at %s", pos, name, skel, previous.skel, previous.pos)
	}
	s[name] = _DistSymbol{skel: skel, pos: pos}
	return nil
}

// Only the selected API and the declarations embedded from its dependencies
// share names in the dist. Type and value exports have separate namespaces.
func (g *_Gen) validateDistNames() error {
	types := _DistSymbols{}
	addData := func(d *schema.Data) error {
		return types.add(d.Domain+"."+transDataName(d), "data "+d.Domain+"."+d.Name, d.Pos)
	}
	addEnum := func(e *schema.Enum) error {
		return types.add(e.Domain+"."+transEnumName(e), "enum "+e.Domain+"."+e.Name, e.Pos)
	}
	for _, d := range g.apiView.Data {
		if err := addData(d); err != nil {
			return err
		}
	}
	for _, e := range g.apiView.Enums {
		if err := addEnum(e); err != nil {
			return err
		}
	}
	roots := append(codegen.ApiTypeRoots(g.apiView.Data, nil), serviceTypeRoots(g.apiView.Services)...)
	if err := codegen.WalkTypeGraphs(roots, func(t *schema.Type) error {
		switch t.Kind {
		case schema.TypeKindData:
			return addData(t.Data)
		case schema.TypeKindEnum:
			return addEnum(t.Enum)
		}
		return nil
	}); err != nil {
		return err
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
			params := _DistSymbols{}
			for _, arg := range method.Arguments {
				if err := params.add(nameutil.ToLowerCamel(arg.Name), methodName+"."+arg.Name, arg.Pos); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
