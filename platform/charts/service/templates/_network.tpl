{{/* Pods of a workload, in any namespace of ours. Takes a dict with name and namespace. */}}
{{- define "service.peer" -}}
namespaceSelector:
  matchLabels: { kubernetes.io/metadata.name: {{ .namespace }} }
podSelector:
  matchLabels: { app.kubernetes.io/name: {{ .name }} }
{{- end }}

{{- define "service.dnsEgress" -}}
- to:
    - namespaceSelector:
        matchLabels: { kubernetes.io/metadata.name: kube-system }
      podSelector:
        matchLabels: { k8s-app: kube-dns }
  ports:
    - { port: 53, protocol: UDP }
    - { port: 53, protocol: TCP }
{{- end }}
