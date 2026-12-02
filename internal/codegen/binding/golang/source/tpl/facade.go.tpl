package {{ $.PackageName }}

import {{ if $.PubImport.Alias }}{{ $.PubImport.Alias }} {{ end }}"{{ $.PubImport.Path }}"

{{ if $.Enums -}}
{{ range $e := $.Enums -}}
type {{ $e.Name }} = {{ $.PubPackageName }}.{{ $e.Name }}

const (
	{{ $e.UnspecifiedItem.Name }} = {{ $.PubPackageName }}.{{ $e.UnspecifiedItem.Name }}
{{- range $ei := $e.Items }}
	{{ $ei.Name }} = {{ $.PubPackageName }}.{{ $ei.Name }}
{{- end }}
)
{{ end -}}
{{ end }}
{{ if $.Data -}}
{{ range $s := $.Data -}}
type {{ $s.FullName }} = {{ $.PubPackageName }}.{{ $s.ReceiverType }}
{{ end -}}
{{ end }}
{{ if $.Configs -}}
{{ range $s := $.Configs -}}
type {{ $s.FullName }} = {{ $.PubPackageName }}.{{ $s.ReceiverType }}
{{ end -}}
{{ end }}
{{ if or $.AuthCredentialData $.AuthServices -}}
{{ range $s := $.AuthCredentialData -}}
type {{ $s.FullName }} = {{ $.PubPackageName }}.{{ $s.ReceiverType }}
{{ end -}}
{{ range $service := $.AuthServices -}}
type {{ $service.ServerName }} = {{ $.PubPackageName }}.{{ $service.ServerName }}
type {{ $service.ERServerName }} = {{ $.PubPackageName }}.{{ $service.ERServerName }}
type {{ $service.DefaultServerName }} = {{ $.PubPackageName }}.{{ $service.DefaultServerName }}
type {{ $service.DefaultERServerName }} = {{ $.PubPackageName }}.{{ $service.DefaultERServerName }}
{{ end -}}
{{ end }}
{{ if $.Resources -}}
{{ range $resource := $.Resources -}}
{{ if $resource.Actions -}}
const (
{{- range $action := $resource.Actions }}
	{{ $action.PermissionName }} = {{ $.PubPackageName }}.{{ $action.PermissionName }}
{{- end }}
)

{{ end -}}
{{ end -}}
{{ end }}
{{ if $.Services -}}
{{ range $service := $.Services -}}
{{ if $service.Ext }}
type {{ $service.ServerName }} = {{ $.PubPackageName }}.{{ $service.ServerName }}
type {{ $service.ERServerName }} = {{ $.PubPackageName }}.{{ $service.ERServerName }}
type {{ $service.DefaultServerName }} = {{ $.PubPackageName }}.{{ $service.DefaultServerName }}
type {{ $service.DefaultERServerName }} = {{ $.PubPackageName }}.{{ $service.DefaultERServerName }}

{{ else }}
type {{ $service.ClientName }} = {{ $.PubPackageName }}.{{ $service.ClientName }}
type {{ $service.ERClientName }} = {{ $.PubPackageName }}.{{ $service.ERClientName }}

var {{ $service.ClientCtorName }} = {{ $.PubPackageName }}.{{ $service.ClientCtorName }}
var {{ $service.ERClientCtorName }} = {{ $.PubPackageName }}.{{ $service.ERClientCtorName }}
{{ end }}
{{ end -}}
{{ end }}
{{ if $.Events -}}
{{ range $event := $.Events -}}
type {{ $event.Name }} = {{ $.PubPackageName }}.{{ $event.Name }}
{{ if $event.Ext }}
type {{ $event.EmitterName }} = {{ $.PubPackageName }}.{{ $event.EmitterName }}
var {{ $event.EmitterCtorName }} = {{ $.PubPackageName }}.{{ $event.EmitterCtorName }}
{{ else }}
type {{ $event.ListenerName }} = {{ $.PubPackageName }}.{{ $event.ListenerName }}
type {{ $event.DefaultListenerName }} = {{ $.PubPackageName }}.{{ $event.DefaultListenerName }}
type {{ $event.ERListenerName }} = {{ $.PubPackageName }}.{{ $event.ERListenerName }}
type {{ $event.DefaultERListenerName }} = {{ $.PubPackageName }}.{{ $event.DefaultERListenerName }}
{{ end }}
{{ end -}}
{{ end -}}
