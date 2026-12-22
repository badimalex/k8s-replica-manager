package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

// Вспомогательная функция для получения указателя на int32
func int32Ptr(i int32) *int32 {
	return &i
}

func TestGetDeploymentSuccess(t *testing.T) {
	// 1. Подготавливаем тестовый Deployment с заданными параметрами
	testDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "payments",
			Namespace: "default",
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(5),
		},
		Status: appsv1.DeploymentStatus{
			Replicas:          4,
			ReadyReplicas:     3,
			AvailableReplicas: 2,
		},
	}

	// 2. Создаём фейковый клиент Kubernetes и передаём ему наш Deployment
	fakeClient := fake.NewSimpleClientset(testDeployment)

	mux := http.NewServeMux()
	// Предполагается, что у вас есть функция/метод инициализации хендлера.
	// Замените `getDeploymentHandler(fakeClientset)` на вызов вашего реального хендлера из main.go.
	// router.HandleFunc("/deployments/{name}", getDeploymentHandler(fakeClientset)).Methods(http.MethodGet)
	mux.HandleFunc("GET /deployments/{name}", handleGetDeployment(fakeClient, "default"))

	// 3. Инициализируем тестовый HTTP-запрос и рекордер ответа
	req := httptest.NewRequest(http.MethodGet, "/deployments/payments", nil)
	rr := httptest.NewRecorder()

	// 4. Вызываем ваш обработчик (замените на реальный вызов из main.go)
	// Например, если у вас есть функция или метод хендлера:
	// handler := handleGetDeployment(fakeClient, "default") // <-- замените на ваш конструктор/роутер
	// handler.ServeHTTP(rr, req)

	mux.ServeHTTP(rr, req)

	// 5. Проверяем HTTP-статус
	if rr.Code != http.StatusOK {
		t.Fatalf("ожидался статус %d, получен %d. Тело ответа: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	// Проверка заголовка Content-Type
	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("ожидался Content-Type 'application/json', получен %q", contentType)
	}

	// 6. Декодируем JSON-ответ и проверяем поля
	var resp DeploymentResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось распарсить JSON-ответ: %v", err)
	}

	if resp.Name != "payments" {
		t.Errorf("ожидалось имя 'payments', получено '%s'", resp.Name)
	}
	if resp.Replicas != 5 {
		t.Errorf("ожидалось Spec.Replicas = 5, получено %d", resp.Replicas)
	}
}

func TestGetDeploymentNotFound(t *testing.T) {
	// 1. Подготавливаем тестовый Deployment с заданными параметрами
	testDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "payments",
			Namespace: "default",
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(5),
		},
		Status: appsv1.DeploymentStatus{
			Replicas:          4,
			ReadyReplicas:     3,
			AvailableReplicas: 2,
		},
	}

	// 2. Создаём фейковый клиент Kubernetes и передаём ему наш Deployment
	fakeClient := fake.NewSimpleClientset(testDeployment)

	mux := http.NewServeMux()
	// Предполагается, что у вас есть функция/метод инициализации хендлера.
	// Замените `getDeploymentHandler(fakeClientset)` на вызов вашего реального хендлера из main.go.
	// router.HandleFunc("/deployments/{name}", getDeploymentHandler(fakeClientset)).Methods(http.MethodGet)
	mux.HandleFunc("GET /deployments/{name}", handleGetDeployment(fakeClient, "default"))

	// 3. Инициализируем тестовый HTTP-запрос и рекордер ответа
	req := httptest.NewRequest(http.MethodGet, "/deployments/non-exist-service", nil)
	rr := httptest.NewRecorder()

	// 4. Вызываем ваш обработчик (замените на реальный вызов из main.go)
	// Например, если у вас есть функция или метод хендлера:
	// handler := handleGetDeployment(fakeClient, "default") // <-- замените на ваш конструктор/роутер
	// handler.ServeHTTP(rr, req)

	mux.ServeHTTP(rr, req)

	// 5. Проверяем HTTP-статус
	if rr.Code != http.StatusNotFound {
		t.Fatalf("ожидался статус %d, получен %d. Тело ответа: %s", http.StatusNotFound, rr.Code, rr.Body.String())
	}

	// Проверка заголовка Content-Type
	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("ожидался Content-Type 'application/json', получен %q", contentType)
	}

	// 6. Декодируем JSON-ответ и проверяем поля
	var got map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("ошибка декодирования JSON ошибки: %v", err)
	}

	expectedErr := "Deployment not found"
	if got["error"] != expectedErr {
		t.Errorf("ожидалось сообщение об ошибке %q, получено %q", expectedErr, got["error"])
	}
}
