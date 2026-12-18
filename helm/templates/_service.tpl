{{/* 统一 Service 模板：调用方传入 dict（Values / Release / Chart / component） */}}
{{- define "interview-demo.service" -}}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "interview-demo.serviceName" . }}
  labels:
    {{- include "interview-demo.labels" . | nindent 4 }}
    {{- include "interview-demo.selectorLabels" . | nindent 4 }}
spec:
  type: {{ .component.service.type }}
  ports:
    - name: http
      protocol: TCP
      port: {{ .component.port }}
      targetPort: http
  selector:
    {{- include "interview-demo.selectorLabels" . | nindent 4 }}
{{- end -}}
