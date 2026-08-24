I can pass secret value to kubernates using .env file and pass the env to configMap and then pass it to deployment.

```
kubectl create configmap go-api-env --from-env-file=.env
```

In CI/CD pipelines (like GitHub Actions), secrets are injected dynamically into your cluster as Kubernetes Secrets during deployment.

1. Define the Secret in GitHub Actions

Go to your repository Settings > Secrets and variables > Actions and create secrets (e.g., DB_PASSWORD, KUBECONFIG).

2. Pass Secrets via Pipeline Workflow

In .github/workflows/deploy.yml, create or update the Kubernetes Secret directly from the pipeline environment:
YAML

name: Deploy to Kubernetes

on:
  push:
    branches: [ "main" ]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Set up Kubeconfig
        run: |
          mkdir -p $HOME/.kube
          echo "${{ secrets.KUBECONFIG }}" > $HOME/.kube/config

      # Create or update the K8s Secret dynamically using pipeline secrets
      - name: Create K8s Secret
        run: |
          kubectl create secret generic go-api-secret \
            --from-literal=DB_PASSWORD="${{ secrets.DB_PASSWORD }}" \
            --dry-run=client -o yaml | kubectl apply -f -

      # Apply your manifests
      - name: Deploy Manifests
        run: |
          kubectl apply -f k8s/
          kubectl rollout restart deployment/go-api-development

3. Consume the Secret in Deployment (k8s/deployment.yml)

Use secretRef under envFrom to load all pipeline-generated keys:
YAML

spec:
  containers:
  - name: go-api-container
    image: my-registry/k8s-demo-app:latest
    envFrom:
    - secretRef:
        name: go-api-secret

Alternative Production Tools

For managing pipeline secrets at scale without direct CLI generation:

    HashiCorp Vault / External Secrets Operator (ESO): Syncs secrets directly from cloud secret managers (AWS Secrets Manager, GCP Secret Manager, Vault) into K8s Secrets.

    Sealed Secrets (Bitnami): Encrypts secrets with an asymmetric key so you can safely commit them to Git.

Two main reasons dictate using secret generic:

1. Secret vs. ConfigMap (Security & Etcd Storage)

    Sensitive Data Isolation: Secrets are designed for passwords, tokens, and API keys. ConfigMaps are intended solely for non-sensitive, plain-text configuration.

    RBAC Controls: Cluster admins can restrict access so developers or CI/CD pipelines cannot view or decode Secret objects, even if they have read access to ConfigMaps.

    Memory Protection: Mounted Secrets are written to in-memory filesystems (tmpfs) in the Pod and never flushed to disk on the host node. They can also be encrypted at rest in etcd.

2. Why the Subcommand is Called generic
In the CLI syntax kubectl create secret generic, the word generic specifies the type of Secret.

Kubernetes provides built-in templates for different Secret types:

    generic (Type Opaque): Custom key-value pairs (passwords, API tokens, connection strings).

    docker-registry: Credentials used to authenticate with private container registries.

    tls: Public certificates and private keys for HTTPS/TLS termination.

For general application credentials from pipelines or .env files, generic (Opaque) is the standard type.