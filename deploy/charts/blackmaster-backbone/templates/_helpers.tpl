{{/* Uygulama adı etiket aracı */}}
{{- define "blackmaster-backbone.name" -}}
{{- .Chart.Name | truncate 63 | trimSuffix "-" -}}
{{- end -}}
