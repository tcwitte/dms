{{- define "dms.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "dms.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "dms.labels" -}}
app.kubernetes.io/name: {{ include "dms.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{- end -}}

{{- define "dms.selectorLabels" -}}
app.kubernetes.io/name: {{ include "dms.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "dms.image" -}}
{{- printf "%s:%s" .Values.image.repository (default .Chart.AppVersion .Values.image.tag) -}}
{{- end -}}

{{- define "dms.credentialsSecretName" -}}
{{- if .Values.credentials.create -}}
{{- printf "%s-credentials" (include "dms.fullname" .) -}}
{{- else -}}
{{- required "credentials.secretName must name a pre-created Secret when credentials.create is false" .Values.credentials.secretName -}}
{{- end -}}
{{- end -}}

{{- define "dms.backendEnv" -}}
- name: MONGO_URI
  valueFrom:
    secretKeyRef:
      name: {{ include "dms.credentialsSecretName" . }}
      key: {{ .Values.credentials.mongoURIKey }}
- name: MONGO_DATABASE
  value: {{ .Values.env.mongoDatabase | quote }}
- name: S3_BUCKET
  value: {{ .Values.env.s3Bucket | quote }}
- name: AWS_REGION
  value: {{ .Values.env.awsRegion | quote }}
{{- if .Values.env.s3Endpoint }}
- name: S3_ENDPOINT
  value: {{ .Values.env.s3Endpoint | quote }}
{{- end }}
{{- if or .Values.credentials.create .Values.credentials.secretName }}
- name: AWS_ACCESS_KEY_ID
  valueFrom:
    secretKeyRef:
      name: {{ include "dms.credentialsSecretName" . }}
      key: {{ .Values.credentials.awsAccessKeyIDKey }}
      optional: true
- name: AWS_SECRET_ACCESS_KEY
  valueFrom:
    secretKeyRef:
      name: {{ include "dms.credentialsSecretName" . }}
      key: {{ .Values.credentials.awsSecretAccessKeyKey }}
      optional: true
{{- end }}
{{- end -}}
