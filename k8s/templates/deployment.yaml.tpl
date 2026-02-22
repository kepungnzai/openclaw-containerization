apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.DeploymentName}}
  namespace: {{.Namespace}}
  labels:
    app: openclaw
    deployment: {{.DeploymentName}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: openclaw
      deployment: {{.DeploymentName}}
  template:
    metadata:
      labels:
        app: openclaw
        deployment: {{.DeploymentName}}
      annotations:
        openclaw/model-provider: {{.ModelProvider}}
        openclaw/created-at: "{{.CreatedAt}}"
    spec:
      containers:
      - name: openclaw
        image: {{.ImageName}}
        imagePullPolicy: Always
        ports:
        - containerPort: 18789
          name: gateway
          protocol: TCP
        volumeMounts:
        - name: config
          mountPath: /root/.openclaw/openclaw.json
          subPath: openclaw.json
          readOnly: true
        - name: workspace
          mountPath: /root/.openclaw/workspace
          readOnly: true
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
        livenessProbe:
          httpGet:
            path: /health
            port: 18789
          initialDelaySeconds: 30
          periodSeconds: 30
          timeoutSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 18789
          initialDelaySeconds: 10
          periodSeconds: 10
          timeoutSeconds: 5
      volumes:
      - name: config
        configMap:
          name: {{.DeploymentName}}-config
          items:
          - key: openclaw.json
            path: openclaw.json
      - name: workspace
        configMap:
          name: {{.DeploymentName}}-workspace
---
apiVersion: v1
kind: Service
metadata:
  name: {{.DeploymentName}}-service
  namespace: {{.Namespace}}
  labels:
    app: openclaw
    deployment: {{.DeploymentName}}
  annotations:
    openclaw/model-provider: {{.ModelProvider}}
spec:
  selector:
    app: openclaw
    deployment: {{.DeploymentName}}
  ports:
  - name: http
    port: 80
    targetPort: 18789
    protocol: TCP
  type: ClusterIP
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: {{.DeploymentName}}-ingress
  namespace: {{.Namespace}}
  labels:
    app: openclaw
    deployment: {{.DeploymentName}}
spec:
  rules:
  - host: {{.DeploymentName}}.openclaw.local
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: {{.DeploymentName}}-service
            port:
              number: 80
