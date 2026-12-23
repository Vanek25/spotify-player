package spotify

import (
    "context"
    "fmt"
    "net"
    "net/http"
    "time"
)

func WaitForCallback(expectedState string) (string, error) {
    codeChan := make(chan string, 1)
    errChan := make(chan error, 1)

    mux := http.NewServeMux()

    mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
        query := r.URL.Query()

        if query.Get("state") != expectedState {
            http.Error(w, "Invalid state", http.StatusBadRequest)
            return
        }

        if authErr := query.Get("error"); authErr != "" {
            http.Error(w, "Authorization failed", http.StatusBadRequest)

            select {
            case errChan <- fmt.Errorf("spotify: %s", authErr):
            default:
            }

            return
        }

        code := query.Get("code")

        if code == "" {
            http.Error(w, "Missing authorization code", http.StatusBadRequest)
            return
        }

        fmt.Fprintln(w, "Authorization successful! You can close this page.")

        select {
        case codeChan <- code:
        default:
        }
    })

    listener, err := net.Listen("tcp", "127.0.0.1:8080")
    if err != nil {
        return "", err
    }

    server := &http.Server{
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }

    defer server.Close()

    go func() {
        err := server.Serve(listener)
        if err != nil && err != http.ErrServerClosed {
            select {
            case errChan <- err:
            default:
            }
        }
    }()

    timer := time.NewTimer(5 * time.Minute)
    defer timer.Stop()

    select {
    case code := <-codeChan:
        ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
        defer cancel()

        server.Shutdown(ctx)
        return code, nil

    case err := <-errChan:
        return "", err

    case <-timer.C:
        return "", fmt.Errorf("authorization timeout")
    }
}