package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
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

func TestUpdateDeploymentInvalidReplicas(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "empty JSON object",
			body:           `{}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "replicas is null",
			body:           `{"replicas":null}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "negative replicas",
			body:           `{"replicas":-1}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "replicas is string",
			body:           `{"replicas":"abc"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "malformed JSON",
			body:           `{"replicas":`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Инициализируем чистый фейковый клиент Kubernetes для каждого подтеста
			fakeClient := fake.NewSimpleClientset()

			// Инициализируем ваш обработчик с фейковым клиентом
			// TODO: замените NewHandler(fakeClient) на ваш конструктор или структуру
			// handler := NewHandler(fakeClient)
			mux := http.NewServeMux()

			mux.HandleFunc("PUT /deployments/{name}", updateDeploymentHandler(fakeClient, "default"))
			// 2. Формируем PUT-запрос
			req := httptest.NewRequest(http.MethodPut, "/deployments/my-app", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// 3. Вызываем тестируемый HTTP-хендлер
			// TODO: замените UpdateDeployment на имя вашего метода
			// handler.updateDeploymentHandler(rec, req)
			mux.ServeHTTP(rec, req)

			// 4. Проверяем HTTP-статус
			if rec.Code != tc.expectedStatus {
				t.Errorf("ожидался статус %d, получен %d", tc.expectedStatus, rec.Code)
			}

			// 5. Проверяем заголовок Content-Type
			contentType := rec.Header().Get("Content-Type")
			if !strings.HasPrefix(contentType, "application/json") {
				t.Errorf("ожидался Content-Type application/json, получен %q", contentType)
			}

			// 6. Проверяем наличие непустого поля error в JSON-ответе
			var respBody map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &respBody); err != nil {
				t.Fatalf("не удалось распарсить тело ответа как JSON (%q): %v", rec.Body.String(), err)
			}

			errMsg, exists := respBody["error"]
			if !exists {
				t.Errorf("в ответе отсутствует поле 'error': %s", rec.Body.String())
			} else if strErr, ok := errMsg.(string); !ok || strings.TrimSpace(strErr) == "" {
				t.Errorf("поле 'error' должно быть непустой строкой, получено: %v", errMsg)
			}

			// 7. Гарантируем, что Kubernetes-клиент ни разу не вызывался
			if actions := fakeClient.Actions(); len(actions) > 0 {
				t.Errorf("ожидалось 0 вызовов Kubernetes-клиента, но было выполнено %d: %+v", len(actions), actions)
			}
		})
	}
}

func TestHandlers(t *testing.T) {
	// Вспомогательная функция для создания тестовых объектов Deployment
	makeDeployment := func(name string) *appsv1.Deployment {
		return &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: "default",
			},
		}
	}

	tests := []struct {
		name           string
		method         string
		path           string
		initialObjects []runtime.Object
		injectK8sError bool
		expectedStatus int
		expectedBody   string // Ожидаемая подстрока или точный JSON
		checkJSONArray bool   // Флаг для проверки длины JSON-массива
		expectedCount  int
	}{
		// --- List Deployments ---
		{
			name:   "List Deployments: Два Deployment",
			method: http.MethodGet,
			path:   "/deployments", // Замените на ваш реальный путь
			initialObjects: []runtime.Object{
				makeDeployment("nginx-deployment"),
				makeDeployment("redis-deployment"),
			},
			injectK8sError: false,
			expectedStatus: http.StatusOK,
			checkJSONArray: true,
			expectedCount:  2,
		},
		{
			name:           "List Deployments: Пустой список",
			method:         http.MethodGet,
			path:           "/deployments",
			initialObjects: []runtime.Object{},
			injectK8sError: false,
			expectedStatus: http.StatusOK,
			expectedBody:   "[]",
		},
		{
			name:           "List Deployments: Ошибка Kubernetes",
			method:         http.MethodGet,
			path:           "/deployments",
			initialObjects: []runtime.Object{},
			injectK8sError: true,
			expectedStatus: http.StatusInternalServerError,
		},

		// --- Health Check ---
		{
			name:           "Health Check: Kubernetes доступен",
			method:         http.MethodGet,
			path:           "/healthz", // Замените на ваш реальный путь
			initialObjects: []runtime.Object{},
			injectK8sError: false,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Health Check: Kubernetes недоступен",
			method:         http.MethodGet,
			path:           "/healthz",
			initialObjects: []runtime.Object{},
			injectK8sError: true,
			expectedStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Инициализируем фейковый клиент K8s с начальными объектами
			clientset := fake.NewSimpleClientset(tc.initialObjects...)

			// 2. Если сценарий требует ошибки API, добавляем Reactor
			if tc.injectK8sError {
				clientset.PrependReactor("*", "*", func(action k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, errors.New("kubernetes api unavailable")
				})
			}

			// 3. Инициализируем ваш сервер/роутер с фейковым клиентом
			// ЗАМЕНИТЕ на вашу функцию инициализации обработчиков!
			mux := http.NewServeMux()

			mux.HandleFunc("GET /deployments", handleListDeployments(clientset, "default"))

			mux.HandleFunc("/healthz", handleHealth(clientset, "default"))

			// 4. Формируем и выполняем HTTP-запрос
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			// 5. Проверяем HTTP-статус
			if rec.Code != tc.expectedStatus {
				t.Errorf("ожидался статус %d, получен %d (тело ответа: %s)", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			// 6. Проверяем тело ответа (если задано)
			body := strings.TrimSpace(rec.Body.String())

			if tc.expectedBody != "" && body != tc.expectedBody {
				t.Errorf("ожидалось тело %q, получено %q", tc.expectedBody, body)
			}

			if tc.checkJSONArray {
				var items []any
				if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
					t.Fatalf("ошибка парсинга JSON: %v", err)
				}
				if len(items) != tc.expectedCount {
					t.Errorf("ожидалось элементов в JSON: %d, получено: %d", tc.expectedCount, len(items))
				}
			}
		})
	}
}
