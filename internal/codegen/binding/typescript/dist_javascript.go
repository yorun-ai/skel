package typescript

import (
	"strings"

	"go.yorun.ai/skel/internal/codegen"
	"go.yorun.ai/skel/internal/codegen/binding"
)

// genDistJavaScript emits the runtime exports of the generated TS package. The
// service and spec templates share the same method calls and lazy wire schemas
// across both outputs. Data, including data from another domain, is type-only.
func (g *_Gen) genDistJavaScript() {
	content := "export {};"
	if len(g.apiView.Services) > 0 {
		var err error
		content, err = binding.RenderTemplate(specTsTemplate+"\n"+serviceTsTemplate, g.buildSpecPayload(true))
		if err != nil {
			g.renderer.Fail(err)
			return
		}
		content = strings.TrimLeft(trimTrailingWhitespace(content), "\n")
	}
	g.renderer.Write("dist/index.js", "// "+codegen.GeneratedFileMarker+"\n\n"+content)
}
