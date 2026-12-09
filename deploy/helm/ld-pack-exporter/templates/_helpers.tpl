{{- define "ldpe.name" -}}{{ .Release.Name }}-ld-pack-exporter{{- end }}
{{- define "ldpe.labels" -}}
app.kubernetes.io/name: ld-pack-exporter
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
