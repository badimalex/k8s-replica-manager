//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const (
	baseURL     = "http://localhost:18081"
	endpointURL = baseURL + "/deployments/payments" // поправь путь, если используется префикс /api/...
)

type scalePayload struct {
	Replicas int32 `json:"replicas"`
}

func TestScaleDeploymentIntegration(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	getReplicas := func() int32 {
		t.Helper()
		resp, err := client.Get(endpointURL)
		if err != nil {
			t.Fatalf("GET %s failed: %v", endpointURL, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s unexpected status: %d", endpointURL, resp.StatusCode)
		}

		var data scalePayload
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			t.Fatalf("failed to decode GET response: %v", err)
		}
		return data.Replicas
	}

	setReplicas := func(count int32) error {
		body, err := json.Marshal(scalePayload{Replicas: count})
		if err != nil {
			return fmt.Errorf("marshal payload: %w", err)
		}

		req, err := http.NewRequest(http.MethodPut, endpointURL, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create PUT request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("execute PUT: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected PUT status: %d", resp.StatusCode)
		}
		return nil
	}

	// 1. Получаем текущее количество реплик
	initialReplicas := getReplicas()
	t.Logf("Initial replicas for payments: %d", initialReplicas)

	// 4. Гарантируем откат состояния в конце теста
	t.Cleanup(func() {
		t.Logf("Restoring replicas to %d...", initialReplicas)
		if err := setReplicas(initialReplicas); err != nil {
			t.Errorf("cleanup failed to restore replicas: %v", err)
		}
	})

	// 2. Устанавливаем 0 реплик
	if err := setReplicas(0); err != nil {
		t.Fatalf("failed to scale down to 0: %v", err)
	}

	// 3. Проверяем, что стало 0
	// Если твой PUT обновляет только Spec.Replicas в K8s API, он меняется мгновенно.
	// Если GET читает Status.ReadyReplicas — потребуется небольшой polling вместо мгновенного GET.
	currentReplicas := getReplicas()
	if currentReplicas != 0 {
		t.Fatalf("expected 0 replicas after PUT, got %d", currentReplicas)
	}
}
