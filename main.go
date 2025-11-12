package main

import (
	"log"
	"net/http"

	"graphql-subscription-server/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Crear el resolver con almacenamiento en memoria
	resolver := graph.NewResolver()

	// Crear el schema ejecutable
	cfg := graph.Config{Resolvers: resolver}
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(cfg))

	// Configurar router con chi
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// GraphQL Playground - Interfaz gráfica para interactuar con GraphQL
	// Disponible en: http://localhost:8080/ y http://localhost:8080/playground
	r.Handle("/", playground.Handler("GraphQL Playground", "/graphql"))
	r.Handle("/playground", playground.Handler("GraphQL Playground", "/graphql"))

	// Endpoint GraphQL
	r.Handle("/graphql", srv)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Iniciar servidor
	port := ":8080"
	log.Printf("🚀 Servidor GraphQL con gqlgen iniciado en http://localhost%s", port)
	log.Println("")
	log.Println("📊 GraphQL Playground disponible en:")
	log.Println("   - http://localhost:8080/")
	log.Println("   - http://localhost:8080/playground")
	log.Println("")
	log.Println("🔌 GraphQL endpoint: http://localhost:8080/graphql")
	log.Println("💚 Health check: http://localhost:8080/health")
	log.Println("")
	log.Println("💡 Ejemplos de uso en el Playground:")
	log.Println("")
	log.Println("📝 Query - Obtener todos los mensajes:")
	log.Println(`
query {
  mensajes {
    id
    texto
    fecha
    usuario
  }
}
	`)
	log.Println("")
	log.Println("✏️  Mutation - Crear un mensaje:")
	log.Println(`
mutation {
  crearMensaje(input: {
    texto: "Hola desde la mutation"
    usuario: "Usuario"
  }) {
    id
    texto
    fecha
    usuario
  }
}
	`)
	log.Println("")
	log.Println("🔄 Mutation - Crear mensajes con respuestas (igual que subscription):")
	log.Println(`
mutation {
  crearMensajesConRespuestas(input: {
    texto: "Hola mundo"
    usuario: "Usuario"
  }) {
    id
    texto
    fecha
    usuario
  }
}
	`)
	log.Println("")
	log.Println("🔔 Subscription - Recibir mensajes en tiempo real:")
	log.Println(`
subscription {
  recibirMensajes(input: { 
    texto: "Hola mundo", 
    usuario: "Usuario" 
  }) {
    id
    texto
    fecha
    usuario
  }
}
	`)

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
