{{- if and $.HasWire (not $.JavaScript) }}
import type { VrpcWireSchema } from '@yorun-ai/vrpc';
{{ end -}}
{{- range $factory := $.WireFactories }}
{{ $factory.Code }}
{{ end -}}
{{- range $service := $.Services }}
export const {{ $service.SpecName }} = {
  serviceName: '{{ $service.SkelName }}',
  methods: {
  {{- range $method := $service.Methods }}
    {{ $method.Name }}: '{{ $method.SkelName }}',
  {{- end }}
  },
  {{- if $service.WireMethods }}
  wire: {
    {{- range $method := $service.WireMethods }}
    {{ $method.Name }}: {
      {{- if $method.ArgumentsSchema }}
      arguments: {{ $method.ArgumentsSchema }}{{ if not $.JavaScript }} satisfies VrpcWireSchema{{ end }},
      {{- end }}
      {{- if $method.ResultSchema }}
      result: {{ $method.ResultSchema }}{{ if not $.JavaScript }} satisfies VrpcWireSchema{{ end }},
      {{- end }}
    },
    {{- end }}
  },
  {{- end }}
}{{ if not $.JavaScript }} as const{{ end }};
{{ end -}}
{{- if and (not $.Services) (not $.HasWire) }}
export {};
{{- end }}
