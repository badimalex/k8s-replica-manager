package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DeploymentInfo — структура ответа для клиента
type DeploymentResponse struct {
	Name     string `json:"name"`
	Replicas int32  `json:"replicas"`
}

func handleGetDeployment(client kubernetes.Interface, namespace string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.PathValue("name"))
		if name == "" {
			writeJSONError(w, http.StatusBadRequest, "deployment name is required")
			return
		}

		deploy, err := client.AppsV1().Deployments(namespace).Get(
			r.Context(),
			name,
			metav1.GetOptions{},
		)
		if err != nil {
			// status, message := mapK8sError(err)
			// writeJSONError(w, status, message)
			// return
			switch {
			case apierrors.IsNotFound(err):
				writeJSONError(w, http.StatusNotFound, "Deployment not found")
			case apierrors.IsServiceUnavailable(err):
				writeJSONError(w, http.StatusServiceUnavailable, "Kubernetes cluster is unavailable")
			case apierrors.IsTimeout(err):
				writeJSONError(w, http.StatusGatewayTimeout, "kubernetes api timeout")
			default:
				// Логируем реальную ошибку внутри, клиенту отдаем безопасный 500
				log.Printf("internal error for %q: %v", name, err)
				writeJSONError(w, http.StatusInternalServerError, "Internal server error")
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(DeploymentResponse{
			Name:     deploy.Name,
			Replicas: *deploy.Spec.Replicas,
		})
	}
}

func handleHealth(client kubernetes.Interface, namespace string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		_, err := client.AppsV1().Deployments(namespace).List(
			ctx,
			metav1.ListOptions{},
		)

		if err != nil {
			log.Printf("internal error for: %v", err)
			writeJSONError(w, http.StatusServiceUnavailable, "Internal server error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode("OK")
	}
}

func handleListDeployments(client kubernetes.Interface, namespace string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := client.AppsV1().Deployments(namespace).List(
			r.Context(),
			metav1.ListOptions{},
		)
		if err != nil {
			switch {
			case apierrors.IsNotFound(err):
				writeJSONError(w, http.StatusNotFound, "Deployment not found")
			case apierrors.IsServiceUnavailable(err):
				writeJSONError(w, http.StatusServiceUnavailable, "Kubernetes cluster is unavailable")
			case apierrors.IsTimeout(err):
				writeJSONError(w, http.StatusGatewayTimeout, "kubernetes api timeout")
			default:
				// Логируем реальную ошибку внутри, клиенту отдаем безопасный 500
				log.Printf("internal error for: %v", err)
				writeJSONError(w, http.StatusInternalServerError, "Internal server error")
			}
			return
		}

		// Инициализируем пустой срез, чтобы при отсутствии деплойментов вернуть [], а не null.
		result := make([]DeploymentResponse, 0, len(list.Items))
		for _, d := range list.Items {
			var replicas int32
			if d.Spec.Replicas != nil {
				replicas = *d.Spec.Replicas
			}
			result = append(result, DeploymentResponse{
				Name:     d.Name,
				Replicas: replicas,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(result); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func getKubeClient() (*kubernetes.Clientset, string, error) {
	config, err := rest.InClusterConfig()
	if err == nil {
		clientset, err := kubernetes.NewForConfig(config)
		return clientset, "in-cluster", err
	}

	if !errors.Is(err, rest.ErrNotInCluster) {
		return nil, "", fmt.Errorf("error reading InClusterConfig %w", err)
	}

	// 2. Если мы вне кластера, ищем kubeconfig в домашней директории или переменной KUBECONFIG
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		if home := homedir.HomeDir(); home != "" {
			kubeconfigPath = filepath.Join(home, ".kube", "config")
		}
	}

	// use the current context in kubeconfig
	config, err = clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, "", fmt.Errorf("error loading kubeconfig %w", err)
	}

	// create the clientset
	clientset, err := kubernetes.NewForConfig(config)

	return clientset, "out-of-cluster", err
}

func getListenAddr(mode string) string {
	switch mode {
	case "in-cluster":
		return ":8080"
	case "out-of-cluster", "":
		return "127.0.0.1:8080"
	default:
		log.Printf("Неизвестный режим %q, используется out-of-cluster", mode)
		return "127.0.0.1:8080"
	}
}

type UpdateDeploymentRequest struct {
	Replicas *int32 `json:"replicas"` // Используем указатель, чтобы отличить 0 от отсутствующего поля
}

func updateDeploymentHandler(client kubernetes.Interface, namespace string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if name == "" {
			writeJSONError(w, http.StatusBadRequest, "deployment name is required")
			return
		}

		// Декодируем JSON-тело запроса
		var req UpdateDeploymentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid")
			return
		}
		defer r.Body.Close()

		// Проверяем, что поле replicas было передано (даже если оно равно 0)
		if req.Replicas == nil || *req.Replicas < 0 {
			writeJSONError(w, http.StatusBadRequest, "reeplicas invali")
			return
		}

		// TODO: Здесь ваша логика обновления состояния (в БД, в памяти или в Kubernetes)

		deploymentClient := client.AppsV1().Deployments(namespace)

		scale, err := deploymentClient.GetScale(
			r.Context(),
			name,
			metav1.GetOptions{},
		)
		if err != nil {
			switch {
			case apierrors.IsNotFound(err):
				writeJSONError(w, http.StatusNotFound, "Deployment not found")
			case apierrors.IsServiceUnavailable(err):
				writeJSONError(w, http.StatusServiceUnavailable, "Kubernetes cluster is unavailable")
			case apierrors.IsTimeout(err):
				writeJSONError(w, http.StatusGatewayTimeout, "kubernetes api timeout")
			default:
				// Логируем реальную ошибку внутри, клиенту отдаем безопасный 500
				log.Printf("internal error for %q: %v", name, err)
				writeJSONError(w, http.StatusInternalServerError, "Internal server error")
			}
			return
		}

		scale.Spec.Replicas = *req.Replicas
		upatedScale, err := deploymentClient.UpdateScale(
			r.Context(),
			name,
			scale,
			metav1.UpdateOptions{},
		)
		if err != nil {
			log.Printf("internal error for %q: %v", name, err)
			writeJSONError(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(DeploymentResponse{
			Name:     name,
			Replicas: upatedScale.Spec.Replicas,
		})
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	clientset, source, err := getKubeClient()

	if err != nil {
		panic(err.Error())
	}

	fmt.Println("Source: ", source)
	addr := getListenAddr(source)

	namespace := "default"

	mux := http.NewServeMux()

	mux.HandleFunc("GET /deployments/{name}", handleGetDeployment(clientset, namespace))
	mux.HandleFunc("PUT /deployments/{name}", updateDeploymentHandler(clientset, namespace))
	mux.HandleFunc("GET /deployments", handleListDeployments(clientset, namespace))

	mux.HandleFunc("/healthz", handleHealth(clientset, namespace))

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Println("Сервер запущен на " + addr)
	// if err := http.ListenAndServe(addr, mux); err != nil {
	// 	log.Fatal(err)
	// }
	go func() {
		log.Println("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Listen error: %v", err)
		}
	}()

	// 4. Блокируемся до получения сигнала завершения
	<-ctx.Done()
	log.Println("Shutting down gracefully...")

	// 5. Даем активным запросам время (например, 10 секунд) на завершение
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Forced shutdown: %v", err)
	}

	// 6. Здесь закрываем пулы соединений (БД, Redis, брокеры сообщений)
	// db.Close()

	log.Println("Server exited properly")
}
