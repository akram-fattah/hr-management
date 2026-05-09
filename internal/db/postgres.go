package db

import (
    "fmt"
    "time"
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(dsn string) (*pgxpool.Pool, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second) 
    defer cancel()
    
    cfg, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("Faild to set config of database : %w", err)
    }
    
    cfg.MaxConns = 20
    cfg.MinConns = 5 
    cfg.MaxConnLifetime = 30 * time.Minute
    cfg.MaxConnIdleTime = 5 * time.Minute
    cfg.HealthCheckPeriod = 5 * time.Second
    
    pool, err := pgxpool.NewWithConfig(ctx, cfg)
    if err != nil {
        return nil, fmt.Errorf("Faild start pool db connection %v", err)
    }
    if err := pool.Ping(ctx); err != nil {
        return nil, fmt.Errorf("Faild to ping check %w", err)
    }
    
    return pool, nil
}