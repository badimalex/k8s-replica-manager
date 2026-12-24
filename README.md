# Teleport API

## Overview

`GET /deployments/{name}` returns the name and desired replica count of a Kubernetes Deployment in the `default` namespace. The `replicas` field comes from `spec.replicas` and can be zero.

`PUT /deployments/{name}` updates the desired replica count of a Kubernetes Deployment in the `default` namespace. The request body must contain a non-negative integer `replicas`. Setting `replicas` to zero scales the Deployment down to zero replicas.

## Prerequisites

Run the commands from the repository root.

- Go compatible with the version specified in `go.mod`
- Docker with the daemon running
- `kind` to create the local Kubernetes cluster
- `kubectl` to deploy the API and forward its port
- `curl` to send the example requests

## Testing

```bash
go test -v ./...
```

The unit tests use a fake Kubernetes client and run without a cluster. They check that the API returns the desired replica count for an existing Deployment, returns HTTP 404 for a missing Deployment, and rejects invalid replica counts with HTTP 400 without calling the Kubernetes API.

## Build

Use the image tag specified in `deployment.yaml`.

```bash
docker build -t teleport-api:v3 .
```

## Deployment

### 1. Create a local cluster

```bash
kind create cluster --name teleport-lab
kubectl config current-context
```

Check that the active context is `kind-teleport-lab` before continuing.

### 2. Load the image

```bash
kind load docker-image teleport-api:v3 --name teleport-lab
```

### 3. Configure access

The API runs as the `teleport-api` ServiceAccount in the `default` namespace. The `deployment-reader` Role grants only `get` on Deployments in that namespace. The RoleBinding assigns this Role to the ServiceAccount.

The `deployment-scaler` Role grants `get` and `update` on the `deployments/scale` subresource. The API can update the desired replica count without permission to modify the entire Deployment.

```bash
kubectl create serviceaccount teleport-api -n default

kubectl create role deployment-reader \
  --verb=get \
  --resource=deployments.apps \
  -n default

kubectl create rolebinding teleport-api-binding \
  --role=deployment-reader \
  --serviceaccount=default:teleport-api \
  -n default

kubectl create role deployment-scaler \
  --verb=get,update \
  --resource=deployments.apps/scale \
  -n default

kubectl create rolebinding teleport-api-scaler-binding \
  --role=deployment-scaler \
  --serviceaccount=default:teleport-api \
  -n default
```

Verify that the API can read a Deployment by name. The expected result is `yes`.

```bash
kubectl auth can-i get deployments \
  --as=system:serviceaccount:default:teleport-api \
  -n default
```

### 4. Deploy the API

Apply the manifest and wait up to 90 seconds for the rollout to finish.

```bash
kubectl apply -f deployment.yaml
kubectl rollout status deployment/teleport-api --timeout=90s
```

## Usage

### Terminal 1 — Forward the API port

Forward local port `18081` to port `8080` on a Pod managed by `teleport-api`. Keep this command running while you try the examples in a second terminal.

```bash
kubectl port-forward deployment/teleport-api 18081:8080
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

{"name":"teleport-api","replicas":1}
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
  -d '{"replicas":1}'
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

{"name":"payments","replicas":1}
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
## Integration Testing

The integration test requires a running Kubernetes cluster, a deployed API, and a Deployment named `payments` in the `default` namespace.

Complete the Deployment and Usage steps above before running the test. Keep the API port-forward running on local port `18081`.

```bash
go test -v -tags=integration ./...
```

The test scales the Deployment down to zero, verifies the desired replica count through the API, and restores the original replica count during cleanup.