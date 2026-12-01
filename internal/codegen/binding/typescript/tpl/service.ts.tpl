{{- if $.Services }}
{{- if not $.JavaScript }}
import type {
  VrpcClient,
  VrpcRequestOptions,
} from '@yorun-ai/vrpc';
import {
{{- range $service := $.Services }}
  {{ $service.SpecName }},
{{- end }}
} from './spec';
{{- if $.TypeImports }}
import type {
{{- range $typeName := $.TypeImports }}
  {{ $typeName }},
{{- end }}
} from './data';
{{- end }}
{{- range $import := $.ExternalTypeImports }}
import type * as {{ $import.Alias }} from '{{ $import.Path }}';
{{- end }}

{{- end }}
{{- range $serviceIndex, $service := $.Services }}
{{- if gt $serviceIndex 0 }}

{{- end }}
{{- if and (not $.JavaScript) $service.CommentLines }}
{{- if eq (len $service.CommentLines) 1 }}
/** {{ index $service.CommentLines 0 }} */
{{- else }}
/**
{{- range $line := $service.CommentLines }}
 * {{ $line }}
{{- end }}
 */
{{- end }}
{{- end }}
export function {{ $service.FactoryName }}(client{{ if not $.JavaScript }}: VrpcClient{{ end }}) {
  return {
  {{- range $methodIndex, $method := $service.Methods }}
    {{- if gt $methodIndex 0 }}

    {{- end }}
    {{- if and (not $.JavaScript) (or $method.SummaryLines $method.ParamDocs $method.ReturnDoc) }}
    {{- if and (eq (len $method.SummaryLines) 1) (not $method.ParamDocs) (not $method.ReturnDoc) }}
    /** {{ index $method.SummaryLines 0 }} */
    {{- else }}
    /**
    {{- range $line := $method.SummaryLines }}
     * {{ $line }}
    {{- end }}
    {{- range $paramDoc := $method.ParamDocs }}
     * @param {{ $paramDoc.Name }} - {{ $paramDoc.Description }}
    {{- end }}
    {{- if $method.ReturnDoc }}
     * @returns {{ $method.ReturnDoc.TypeName }} - {{ $method.ReturnDoc.Description }}
    {{- end }}
     */
    {{- end }}
    {{- end }}
    {{ $method.Name }}({{ if $.JavaScript }}params, options{{ else }}
      params: {{- if $method.HasParams }} {
      {{- range $argument := $method.Arguments }}
        {{- if $argument.DeprecatedLines }}
        /**
        {{- range $line := $argument.DeprecatedLines }}
         * {{ $line }}
        {{- end }}
         */
        {{- end }}
        {{ $argument.Name }}: {{ $argument.Type.Plain }};
      {{- end }}
      }{{- else }} null{{- end }},
      options?: VrpcRequestOptions,
    {{ end }}) {
      return client.invoke{{ if not $.JavaScript }}<{{ $method.ReturnType }}>{{ end }}({
        serviceName: {{ $service.SpecName }}.serviceName,
        methodName: {{ $service.SpecName }}.methods.{{ $method.Name }},
        {{- if $method.RenameParams }}
        params: {
          {{- range $argument := $method.Arguments }}
          {{ $argument.SkelName }}: params.{{ $argument.Name }},
          {{- end }}
        },
        {{- else }}
        params,
        {{- end }}
        {{- if $method.HasWire }}
        options: {
          ...options,
          wire: {{ $service.SpecName }}.wire.{{ $method.Name }},
        },
        {{- else }}
        options,
        {{- end }}
      });
    },
  {{- end }}
  };
}
{{- end }}
{{- else }}
export {};
{{- end }}
