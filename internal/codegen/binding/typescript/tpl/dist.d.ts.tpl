{{template "data" .Types}}
{{ define "aliasParameters" }}{{if .}}<{{range $i, $p := .}}{{if $i}}, {{end}}{{$p}}{{end}}>{{end}}{{end -}}
{{ range .Exports -}}
{{ if .Merged -}}
export type {{.Public}}{{template "aliasParameters" .Parameters}} = {{.Name}}{{template "aliasParameters" .Parameters}};
{{ else -}}
export type { {{.Name}} as {{.Public}} };
{{ end -}}
{{ end }}
{{ if or .Embedded .WireAliases -}}
// These embedded types can be named in declarations emitted by consuming packages.
export declare namespace $Skel {
{{- if .Embedded }}
{{.Embedded}}
{{- end }}
{{- range .WireAliases }}
  export type {{.Name}} = {{.Body}};
{{- end }}
}
{{ end -}}
{{ if .Services -}}
// Each client supplies its own request option type.
type $Client<Options, Wire> = {
  invoke: <Result>(request: {
    serviceName: string;
    methodName: string;
    params: Record<string, unknown> | null;
    options?: Options | Wire;
  }) => Promise<Result>;
};
{{ end -}}
{{ range .Services }}
export declare const {{.SpecName}}: {
  readonly serviceName: '{{.SkelName}}';
  readonly methods: {
    {{- range .Methods }}
    readonly {{.Name}}: '{{.SkelName}}';
    {{- end }}
  };
  {{- if .WireMethods }}
  readonly wire: {
    {{- range .WireMethods }}
    readonly {{.Name}}: {
      {{- if .ArgumentsSchema }}
      readonly arguments: {{.ArgumentsSchema}};
      {{- end }}
      {{- if .ResultSchema }}
      readonly result: {{.ResultSchema}};
      {{- end }}
    };
    {{- end }}
  };
  {{- end }}
};
{{ if .CommentLines -}}
/**
{{- range .CommentLines }}
 * {{$.Types.CommentText .}}
{{- end }}
 */
{{ end -}}
export declare function {{.FactoryName}}<Options extends object>(
  client: $Client<Options, {{if .WireMethods}}{ wire: (typeof {{.SpecName}}.wire)[keyof typeof {{.SpecName}}.wire] }{{else}}never{{end}}>,
): {
  {{- range .Methods }}
  /**
    {{- range .SummaryLines }}
   * {{$.Types.CommentText .}}
    {{- end }}
    {{- range .ParamDocs }}
   * @param {{.Name}} - {{$.Types.CommentText .Description}}
    {{- end }}
    {{- if .ReturnDoc }}
   * @returns {{.ReturnDoc.TypeName}} - {{$.Types.CommentText .ReturnDoc.Description}}
    {{- end }}
   */
  {{.Name}}(params: {{if .HasParams}}{
    {{- range .Arguments }}
    {{- if .DeprecatedLines }}
    /**
      {{- range .DeprecatedLines }}
     * {{$.Types.CommentText .}}
      {{- end }}
     */
    {{- end }}
    {{.Name}}: {{.Type.Plain}};
    {{- end }}
  }{{else}}null{{end}}, options?: Options): Promise<{{.ReturnType}}>;
  {{- end }}
};
{{ end -}}
