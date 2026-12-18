{{/* 组件工作负载名：<release>-<component> */}}
{{- define "interview-demo.componentName" -}}
{{- printf "%s-%s" .Release.Name .component.name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* Service 名：<release>-<serviceName> */}}
{{- define "interview-demo.serviceName" -}}
{{- printf "%s-%s" .Release.Name .component.serviceName | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* ConfigMap 名：<release>-<configmap.name> */}}
{{- define "interview-demo.configmapName" -}}
{{- printf "%s-%s" .Release.Name .Values.configmap.name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* 认证 Secret 名：优先使用外部 Secret */}}
{{- define "interview-demo.authSecretName" -}}
{{- default (printf "%s-backend-auth" .Release.Name) .Values.auth.existingSecret -}}
{{- end -}}

{{/* 完整镜像引用：<registry>/<repository>:<tag>，tag 为空时回退到 Chart.AppVersion */}}
{{- define "interview-demo.image" -}}
{{- printf "%s/%s:%s" (trimSuffix "/" .Values.global.imageRegistry) .component.image.repository (default .Chart.AppVersion .component.image.tag) -}}
{{- end -}}

{{/* 通用标签（所有资源） */}}
{{- define "interview-demo.labels" -}}
app.kubernetes.io/managed-by: {{ default "Helm" (index .Values.global.labels "managed-by") | quote }}
app.kubernetes.io/part-of: {{ default .Chart.Name (index .Values.global.labels "part-of") | quote }}
app.kubernetes.io/version: {{ default .Chart.AppVersion .Values.global.appVersion | quote }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name (.Chart.Version | replace "+" "_") | quote }}
{{- end -}}

{{/* 选择器标签（不可变，使用标准推荐键，避免多 release 冲突） */}}
{{- define "interview-demo.selectorLabels" -}}
app.kubernetes.io/name: {{ .component.name | quote }}
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}
