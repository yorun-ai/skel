{{- range $import := $.TypeImports }}
import type * as {{ $import.Alias }} from '{{ $import.Path }}';
{{- end }}
{{- if $.TypeImports }}

{{- end }}
{{- range $index, $e := $.Enums }}
{{- if gt $index 0 }}

{{- end }}
{{- if $e.CommentLines }}
{{- if eq (len $e.CommentLines) 1 }}
/** {{ $.CommentText (index $e.CommentLines 0) }} */
{{- else }}
/**
{{- range $line := $e.CommentLines }}
 * {{ $.CommentText $line }}
{{- end }}
 */
{{- end }}
{{- end }}
{{ if not $.Private }}export {{ end }}type {{ $e.Name }} =
{{- range $item := $e.Items }}
  {{- if $item.CommentLines }}
  {{- if eq (len $item.CommentLines) 1 }}
  /** {{ $.CommentText (index $item.CommentLines 0) }} */
  {{- else }}
  /**
  {{- range $line := $item.CommentLines }}
   * {{ $.CommentText $line }}
  {{- end }}
   */
  {{- end }}
  {{- end }}
  | {{ $item.Literal }}{{ $item.ValuePadding }}
{{- end }}
;
{{- end }}
{{- if and $.Enums $.Data }}

{{- end }}
{{- range $index, $s := $.Data }}
{{- if gt $index 0 }}

{{- end }}
{{- if $s.CommentLines }}
{{- if eq (len $s.CommentLines) 1 }}
/** {{ $.CommentText (index $s.CommentLines 0) }} */
{{- else }}
/**
{{- range $line := $s.CommentLines }}
 * {{ $.CommentText $line }}
{{- end }}
 */
{{- end }}
{{- end }}
{{ if not $s.Members -}}
{{ if not $.Private }}export {{ end }}type {{ $s.FullName }} = {}
{{- else -}}
{{ if not $.Private }}export {{ end }}type {{ $s.FullName }} = {{ "{" }}{{ range $sm := $s.Members }}
  {{- if $sm.CommentLines }}
  {{- if eq (len $sm.CommentLines) 1 }}
  /** {{ $.CommentText (index $sm.CommentLines 0) }} */
  {{- else }}
  /**
  {{- range $line := $sm.CommentLines }}
   * {{ $.CommentText $line }}
  {{- end }}
   */
  {{- end }}
  {{- end }}
  {{ $sm.Name }}:{{ $sm.NamePadding }} {{ $sm.Type.Plain }};{{ end }}
}
{{- end }}
{{- end }}
{{- if or $.Enums $.Data }}

{{- end }}
{{ if not .InNamespace -}}
export {};
{{- end }}
