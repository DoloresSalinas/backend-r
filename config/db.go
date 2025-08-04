package config

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var Conn *pgxpool.Pool

func InitDB() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ No se pudo cargar .env, usando entorno actual")
	}

	user := os.Getenv("user")
	pass := os.Getenv("password")
	host := os.Getenv("host")
	port := os.Getenv("port")
	dbname := os.Getenv("dbname")

	if user == "" || pass == "" || host == "" || port == "" || dbname == "" {
		log.Fatal("❌ Faltan variables de entorno requeridas para la conexión a la base de datos")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, dbname)

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("❌ Error al parsear DSN: %v", err)
	}

	// ✅ Aquí se desactiva el uso de prepared statements en pgxpool
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatalf("❌ No se pudo conectar a Supabase: %v", err)
	}

	Conn = pool
	log.Println("✅ Conectado a la base de datos Supabase")
}
