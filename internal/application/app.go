package application

import (
    "fmt"
    "log"
    "net/http"
    "hr/internal/config"
    "hr/internal/db"
)

type App struct {
    mux *http.ServeMux
}

func NewApp() *App {
    app := &App{
        mux: http.NewServeMux(),
    }
    app.Routes()
    return app
}

func (a *App) Run() {
    cfg := config.LoadConfig()
    addr := fmt.Sprintf(":%s", cfg.ServerPort)
    
    _, err := db.NewPool(cfg.DSN())
    if err != nil {
        log.Fatalf("Faild to create db pool %w", err)
    }
    
    fmt.Println("db connection successfully!")
    
    fmt.Printf("Server Running On : %s\n", cfg.ServerPort)
    if err := http.ListenAndServe(
        addr,
        a.mux,
    ); err != nil {
        log.Fatalf("Faild to start server : %w", err)
    }
}

func (a *App) Routes() {
    a.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
        fmt.Fprint(w, "Test Function!")
    })
}
