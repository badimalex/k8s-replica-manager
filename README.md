# Teleport API

## Overview

`GET /deployments/{name}` returns the name and desired replica count of a Kubernetes Deployment in the `default` namespace. The `replicas` field comes from `spec.replicas` and can be zero.

`PUT /deployments/{name}` updates the desired replica count of a Kubernetes Deployment in the `default` namespace. The request body must contain a non-negative integer `replicas`. Setting `replicas` to zero scales the Deployment down to zero replicas.

`GET /deployments` returns a list of Deployments
in the `default` namespace.

`GET /healthz` verifies connectivity to the
Kubernetes API and returns HTTP 200 on success
or HTTP 503 on failure.
## Prerequisites

Run the commands from the repository root.

- Go compatible with the version specified in `go.mod`
- Docker with the daemon running
- `kind` to create the local Kubernetes cluster
- `kubectl` to deploy the API and forward its port
- `curl` to send the example requests
- Helm to install and upgrade the API

## Testing

```bash
go test -v ./...
```

The unit tests use a fake Kubernetes client and run without a cluster. They check that the API returns the desired replica count for an existing Deployment, returns HTTP 404 for a missing Deployment, and rejects invalid replica counts with HTTP 400 without calling the Kubernetes API.

## Build

Use the image tag specified in `charts/teleport-api/values.yaml`.

```bash
docker build -t teleport-api:v10 .
```

## Deployment

### 1. Create a local cluster

```bash
kind create cluster --name teleport-check
kubectl config use-context kind-teleport-check
```

### 2. Load the image

```bash
kind load docker-image teleport-api:v10 --name teleport-check
```

### 3. Deploy the API

```bash
helm upgrade --install teleport-api ./charts/teleport-api \
  --namespace default \
  --wait \
  --timeout 120s
```

The Helm chart creates the Deployment, Service,
ServiceAccount, Role and RoleBinding.

### 4. Verify deployment

```bash
kubectl get pods -l app=teleport-api
kubectl get svc teleport-api
```

The expected result is three running and ready API pods.

## Usage

### Terminal 1 — Forward the API port

Forward local port `18081` to port `8080` on a Pod managed by `teleport-api`. Keep this command running while you try the examples in a second terminal.

```bash
kubectl port-forward svc/teleport-api 18081:80
```

### Terminal 2 — Query the API

#### Read the API's own Deployment

This request works on a fresh cluster after the steps above. The manifest sets the desired replica count to one.

```bash
curl -i http://localhost:18081/deployments/teleport-api
```

Expected response (selected headers)

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"name":"teleport-api","replicas":3}
```

#### Scale a Deployment

Create a separate Deployment to test scaling.

```bash
kubectl create deployment payments --image=nginx:alpine --replicas=3
```

Update its desired replica count:

```bash
curl -i -X PUT http://localhost:18081/deployments/payments \
  -H "Content-Type: application/json" \
  -d '{"replicas":3}'
```

Expected status: HTTP 200 OK.

Verify the updated replica count:

```bash
curl -i http://localhost:18081/deployments/payments
```

Expected response (selected headers):

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"name":"payments","replicas":3}
```

Restore the original replica count:

```bash
curl -i -X PUT http://localhost:18081/deployments/payments \
  -H "Content-Type: application/json" \
  -d '{"replicas":3}'
```

#### Request a missing Deployment

```bash
curl -i http://localhost:18081/deployments/teleport-unknown
```

Expected response (selected headers)

```http
HTTP/1.1 404 Not Found
Content-Type: application/json

{"error":"Deployment not found"}
```

#### Optional — Read a second Deployment

If you already have a Deployment named `teleport-demo` in the `default` namespace, query it through the same API.

```bash
curl -i http://localhost:18081/deployments/teleport-demo
```

Example response when `spec.replicas` is `2` (selected headers)

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"name":"teleport-demo","replicas":2}
```

#### List Deployments

```bash
curl -i http://localhost:18081/deployments
```

Expected status: HTTP 200 OK.

#### Health Check

```bash
curl -i http://localhost:18081/healthz
```

Expected status: HTTP 200 OK.

## Integration Testing

The integration test requires a running Kubernetes cluster, a deployed API, and a Deployment named `payments` in the `default` namespace.

Complete the Deployment and Usage steps above before running the test. Keep the API port-forward running on local port `18081`.

```bash
go test -v -tags=integration ./...
```

The test scales the Deployment down to zero, verifies the desired replica count through the API, and restores the original replica count during cleanup.