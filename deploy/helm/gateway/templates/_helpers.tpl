{{- define "gateway.name" -}}
{{- default "blackmaster-backbone" .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
