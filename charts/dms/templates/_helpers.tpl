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

{{- define "dms.serviceAccountName" -}}
{{- if .Values.serviceAccount.name -}}
{{- .Values.serviceAccount.name -}}
{{- else if .Values.serviceAccount.create -}}
{{- include "dms.fullname" . -}}
{{- else -}}
default
{{- end -}}
{{- end -}}

{{- define "dms.podLabels" -}}
{{- $root := .root -}}
{{- $labels := deepCopy (default dict $root.Values.podLabels) -}}
{{- $_ := mergeOverwrite $labels (include "dms.selectorLabels" $root | fromYaml) -}}
{{- $_ := set $labels "app.kubernetes.io/component" .component -}}
{{- toYaml $labels -}}
{{- end -}}

{{- define "dms.backendEnv" -}}
- name: MONGO_URI
  valueFrom:
    secretKeyRef:
      name: {{ include "dms.credentialsSecretName" . }}
      key: {{ .Values.credentials.mongoURIKey }}
- name: MONGO_DATABASE
  value: {{ .Values.env.mongoDatabase | quote }}
- name: OBJECT_STORAGE_PROVIDER
  value: {{ .Values.objectStorage.provider | quote }}
- name: OBJECT_STORAGE_BUCKET
  value: {{ default .Values.env.s3Bucket .Values.objectStorage.bucket | quote }}
- name: OBJECT_STORAGE_REGION
  value: {{ default .Values.env.awsRegion .Values.objectStorage.region | quote }}
- name: OBJECT_STORAGE_S3_FORCE_PATH_STYLE
  value: {{ .Values.objectStorage.s3.forcePathStyle | quote }}
- name: AZURE_STORAGE_CONTAINER
  value: {{ default (default .Values.env.s3Bucket .Values.objectStorage.bucket) .Values.objectStorage.azure.container | quote }}
{{- $endpoint := default .Values.env.s3Endpoint .Values.objectStorage.endpoint }}
{{- if $endpoint }}
- name: OBJECT_STORAGE_ENDPOINT
  value: {{ $endpoint | quote }}
{{- end }}
{{- if .Values.objectStorage.azure.accountURL }}
- name: AZURE_STORAGE_ACCOUNT_URL
  value: {{ .Values.objectStorage.azure.accountURL | quote }}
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
- name: AZURE_STORAGE_CONNECTION_STRING
  valueFrom:
    secretKeyRef:
      name: {{ include "dms.credentialsSecretName" . }}
      key: {{ .Values.credentials.azureConnectionStringKey }}
      optional: true
{{- end }}
{{- end -}}
