{{/* The application's environment: standard OpenTelemetry variables, which the service's `env` can override. */}}
{{- define "service.env" -}}
{{- $telemetry := dict
  "OTEL_SERVICE_NAME" .Release.Name
  "OTEL_RESOURCE_ATTRIBUTES" (printf "service.version=%s,service.instance.id=$(POD_NAME)" .Values.image.tag)
  "OTEL_EXPORTER_OTLP_ENDPOINT" .Values.telemetry.collectorEndpoint
  "OTEL_EXPORTER_OTLP_LOGS_ENDPOINT" "http://127.0.0.1:4318/v1/logs" -}}
{{- toYaml (merge (deepCopy (.Values.env | default dict)) $telemetry) -}}
{{- end }}

{{/* Tells replicas apart, whose counters would overwrite each other. Kubernetes expands it in later variables. */}}
{{- define "service.podName" -}}
- name: POD_NAME
  valueFrom:
    fieldRef: { fieldPath: metadata.name }
{{- end }}

{{/* A native sidecar: an init container that keeps running. It stops after the application does.
     While it restarts, Kubernetes counts the pod as not ready, which is why its memory use is bounded. */}}
{{- define "service.loggerSidecar" -}}
- name: logger-sidecar
  image: "{{ .Values.loggerSidecar.image.repository }}:{{ .Values.loggerSidecar.image.tag }}"
  restartPolicy: Always
  env:
    {{- include "service.podName" . | nindent 4 }}
    # For its own metrics.
    - name: OTEL_SERVICE_NAME
      value: logger-sidecar
    - name: OTEL_RESOURCE_ATTRIBUTES
      value: "service.version={{ .Values.loggerSidecar.image.tag }},service.instance.id=$(POD_NAME)"
    - name: OTEL_EXPORTER_OTLP_METRICS_ENDPOINT
      value: {{ .Values.telemetry.collectorEndpoint }}/v1/metrics
    - name: LISTEN_ADDR
      value: 127.0.0.1:4318
    - name: GOMEMLIMIT
      value: 72MiB
    - name: DD_API_KEY
      valueFrom:
        secretKeyRef: { name: datadog, key: DD_API_KEY, optional: true }
    - name: DD_LOGS_ENDPOINT
      valueFrom:
        secretKeyRef: { name: datadog, key: DD_LOGS_ENDPOINT, optional: true }
  # Only restarted when it hangs. A startup or readiness probe would let it take the application down.
  # It listens on the loopback address, which an HTTP probe cannot reach.
  livenessProbe:
    exec: { command: [/logger-sidecar, healthcheck] }
    periodSeconds: 15
    timeoutSeconds: 3
  resources:
    {{- toYaml .Values.loggerSidecar.resources | nindent 4 }}
  securityContext:
    {{- include "service.containerSecurity" . | nindent 4 }}
{{- end }}
