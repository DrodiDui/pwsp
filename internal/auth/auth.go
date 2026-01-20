package auth

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type RequestBody struct {
	DeviceToken string `json:"deviceToken"`
}

// DeviceAuthResponse - ответ от сервера авторизации устройства
type DeviceAuthResponse struct {
	DeviceToken string `json:"deviceToken"`
}

// OpenBrowser - открывает браузер с указанным URL
func OpenBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		return fmt.Errorf("неподдерживаемая операционная система: %s", runtime.GOOS)
	}

	return cmd.Run()
}

// StartCallbackServer - запускает HTTP сервер для получения callback
func StartCallbackServer(port string) (string, chan string, error) {
	tokenChan := make(chan string, 1)

	// Находим свободный порт, если не указан
	if port == "" {
		port = "0" // 0 означает, что система выберет свободный порт
	}

	listener, err := net.Listen("tcp", "localhost:"+port)
	if err != nil {
		return "", nil, fmt.Errorf("не удалось запустить сервер: %w", err)
	}

	actualPort := listener.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		// Разрешаем CORS для локальных запросов
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		//deviceToken := r.URL.Query().Get("device_token")

		var data RequestBody

		err := json.NewDecoder(r.Body).Decode(&data)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		deviceToken := data.DeviceToken

		if deviceToken != "" {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`
                <html>
                    <head>
                        <title>Устройство авторизовано</title>
                        <style>
                            body {
                                font-family: Arial, sans-serif;
                                display: flex;
                                justify-content: center;
                                align-items: center;
                                height: 100vh;
                                margin: 0;
                                background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                            }
                            .message {
                                background: white;
                                padding: 40px;
                                border-radius: 10px;
                                box-shadow: 0 10px 40px rgba(0,0,0,0.1);
                                text-align: center;
                            }
                            .checkmark {
                                color: #10b981;
                                font-size: 48px;
                                margin-bottom: 20px;
                            }
                            h1 {
                                color: #1f2937;
                                margin-bottom: 10px;
                            }
                            p {
                                color: #6b7280;
                                margin: 0;
                            }
                        </style>
                    </head>
                    <body>
                        <div class="message">
                            <div class="checkmark">✓</div>
                            <h1>Устройство авторизовано!</h1>
                            <p>Вы можете закрыть это окно и вернуться в терминал.</p>
                        </div>
                        <script>
                            // Закрываем окно через 3 секунды
                            setTimeout(() => {
                                window.close();
                            }, 3000);
                        </script>
                    </body>
                </html>
            `))
			tokenChan <- deviceToken
		} else {
			http.Error(w, "Device token not found", http.StatusBadRequest)
		}
	})

	server := &http.Server{
		Handler: mux,
	}

	// Запускаем сервер в горутине
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Ошибка сервера: %v\n", err)
		}
	}()

	callbackURL := fmt.Sprintf("http://localhost:%d/callback", actualPort)

	return callbackURL, tokenChan, nil
}

// InitializeDevice - инициализирует устройство (открывает браузер и получает токен)
func InitializeDevice(serverURL string) (string, error) {
	// Запускаем сервер для callback
	callbackURL, tokenChan, err := StartCallbackServer("10023")
	if err != nil {
		return "", fmt.Errorf("не удалось запустить сервер для callback: %w", err)
	}

	// Формируем URL для открытия в браузере
	authURL := fmt.Sprintf("%s/devices?callback_url=%s", serverURL, callbackURL)

	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("Открываю браузер для авторизации устройства...")
	fmt.Println("Пожалуйста, выполните следующие действия в браузере:")
	fmt.Println("1. Войдите в систему, если вы еще не авторизованы")
	fmt.Println("2. Нажмите кнопку 'Authorize Device'")
	fmt.Println("3. Дождитесь подтверждения авторизации")
	fmt.Println(strings.Repeat("=", 50) + "\n")

	if err := OpenBrowser(authURL); err != nil {
		return "", fmt.Errorf("не удалось открыть браузер: %w", err)
	}

	fmt.Println("Ожидание авторизации устройства...")
	fmt.Println("(Это окно закроется автоматически после авторизации)")

	// Ожидаем получения токена
	select {
	case token := <-tokenChan:
		fmt.Println("\n✓ Устройство успешно авторизовано!")
		return token, nil
	case <-time.After(5 * time.Minute):
		return "", fmt.Errorf("превышено время ожидания авторизации (5 минут)")
	}
}
