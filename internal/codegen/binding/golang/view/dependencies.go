package view

import (
	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/schema"
)

func (v *Domain) TypeRoots() []*schema.Type {
	events := v.Events
	if len(v.Reexports.Events) != 0 {
		events = without(events, v.Reexports.Events)
	}
	declarations := codegen.Declarations{
		Enums: v.Enums, Data: v.Data, Configs: v.Configs, Events: events,
		Actors: v.Actors, Resources: v.Resources, Webs: v.Webs, Services: v.Services, Tasks: v.Tasks,
	}
	return declarations.TypeRoots(v.mode == ModeApi)
}
