package typescript

// genDistJavaScript emits the runtime exports of the generated TS package. The
// service and spec templates share the same method calls and lazy wire schemas
// across both outputs. Data, including data from another domain, is type-only.
func (g *_Gen) genDistJavaScript() {
	if len(g.apiView.Services) == 0 {
		g.renderer.Write("dist/index.js", "export {};")
		return
	}
	payload := g.buildSpecPayload(true)
	g.renderTs("dist/index.js", specTsTemplate+"\n"+serviceTsTemplate, payload)
}
