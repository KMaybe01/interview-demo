{{/* 统一 Deployment 模板：调用方传入 dict（Values / Release / Chart / component / securityContext） */}}
{{- define "interview-demo.deployment" -}}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "interview-demo.componentName" . }}
  labels:
    {{- include "interview-demo.labels" . | nindent 4 }}
    {{- include "interview-demo.selectorLabels" . | nindent 4 }}
spec:
  replicas: {{ .component.replicas }}
  {{- with .component.minReadySeconds }}
  minReadySeconds: {{ . }}
  {{- end }}
  strategy:
    type: {{ .component.strategy.type }}
    {{- if eq .component.strategy.type "RollingUpdate" }}
    rollingUpdate:
      maxSurge: {{ .component.strategy.rollingUpdate.maxSurge }}
      maxUnavailable: {{ .component.strategy.rollingUpdate.maxUnavailable }}
    {{- end }}
  selector:
    matchLabels:
      {{- include "interview-demo.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "interview-demo.labels" . | nindent 8 }}
        {{- include "interview-demo.selectorLabels" . | nindent 8 }}
    spec:
      terminationGracePeriodSeconds: {{ .component.terminationGracePeriodSeconds }}
      {{- with .Values.imagePullSecrets }}
      imagePullSecrets:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .securityContext.pod }}
      securityContext:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .component.extraVolumes }}
      volumes:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      containers:
        - name: {{ .component.name }}
          image: {{ include "interview-demo.image" . | quote }}
          imagePullPolicy: {{ .component.image.pullPolicy }}
          {{- with .securityContext.container }}
          securityContext:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          ports:
            - name: http
              containerPort: {{ .component.port }}
          {{- if or (eq .component.name "backend") .component.extraEnvFrom }}
          envFrom:
            {{- if eq .component.name "backend" }}
            - configMapRef:
                name: {{ include "interview-demo.configmapName" . }}
            - secretRef:
                name: {{ include "interview-demo.authSecretName" . }}
            {{- end }}
            {{- with .component.extraEnvFrom }}
            {{- toYaml . | nindent 12 }}
            {{- end }}
          {{- end }}
          {{- with .component.resources }}
          resources:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          {{- with .component.extraVolumeMounts }}
          volumeMounts:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          livenessProbe:
            httpGet:
              path: {{ .component.livenessProbe.path }}
              port: {{ .component.livenessProbe.port }}
            initialDelaySeconds: {{ .component.livenessProbe.initialDelaySeconds }}
            periodSeconds: {{ .component.livenessProbe.periodSeconds }}
            timeoutSeconds: {{ .component.livenessProbe.timeoutSeconds }}
            failureThreshold: {{ .component.livenessProbe.failureThreshold }}
          readinessProbe:
            httpGet:
              path: {{ .component.readinessProbe.path }}
              port: {{ .component.readinessProbe.port }}
            initialDelaySeconds: {{ .component.readinessProbe.initialDelaySeconds }}
            periodSeconds: {{ .component.readinessProbe.periodSeconds }}
            timeoutSeconds: {{ .component.readinessProbe.timeoutSeconds }}
            failureThreshold: {{ .component.readinessProbe.failureThreshold }}
{{- end -}}
