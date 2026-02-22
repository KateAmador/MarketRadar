package database

import (
	"testing"

	"github.com/joho/godotenv"
)

// TestConnect verifica la conexión con la base de datos CockroachDB.
func TestConnect(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Log("Advertencia: No se pudo cargar el archivo .env, usando variables de sistema")
	}

	db, err := Connect()
	if err != nil {
		t.Fatalf("Fallo crítico al conectar: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := db.Ping(); err != nil {
		t.Errorf("Ping a base de datos fallido: %v", err)
	} else {
		t.Log("Conexión con CockroachDB establecida correctamente")
	}
}
