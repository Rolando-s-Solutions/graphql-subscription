# GraphQL Subscription Server con gqlgen

Servidor GraphQL sencillo con soporte para subscriptions usando **gqlgen** y el framework **Chi** de Go.

## Características

- ✅ Servidor HTTP con Chi
- ✅ GraphQL con **gqlgen** (generación de código automática)
- ✅ GraphQL Playground integrado
- ✅ Subscription con soporte WebSocket nativo
- ✅ Recibe un mensaje y retorna una serie de mensajes
- ✅ Schema definido en GraphQL SDL

## Estructura del Proyecto

```
graphql-subscription-server/
├── main.go                    # Servidor principal
├── go.mod                     # Dependencias
├── gqlgen.yml                 # Configuración de gqlgen
├── graph/
│   ├── schema.graphqls        # Schema GraphQL (SDL)
│   ├── generated.go           # Código generado por gqlgen
│   ├── resolver.go            # Resolver base
│   ├── schema.resolvers.go    # Implementación de resolvers
│   └── model/
│       └── models_gen.go      # Modelos generados
├── README.md                  # Este archivo
└── client-example.html        # Ejemplo de cliente WebSocket (legacy)
```

## Instalación

1. Asegúrate de tener Go 1.21 o superior instalado.

2. Navega al directorio del proyecto:
```bash
cd graphql-subscription-server
```

3. Descarga las dependencias:
```bash
go mod download
```

4. Si necesitas regenerar el código GraphQL (después de modificar `schema.graphqls`):
```bash
go run github.com/99designs/gqlgen generate
```

## Ejecución

Para iniciar el servidor:

```bash
go run main.go
```

El servidor estará disponible en:
- **GraphQL Playground**: http://localhost:8080/ (interfaz gráfica interactiva)
- **GraphQL endpoint**: http://localhost:8080/graphql
- **Health check**: http://localhost:8080/health

## Uso

### GraphQL Queries

Puedes usar GraphQL Playground en http://localhost:8080/ para probar queries:

**Query simple:**
```graphql
query {
  hello
}
```

**Obtener todos los mensajes:**
```graphql
query {
  mensajes {
    id
    texto
    fecha
    usuario
  }
}
```

**Obtener un mensaje por ID:**
```graphql
query {
  mensaje(id: "msg-1234567890") {
    id
    texto
    fecha
    usuario
  }
}
```

### GraphQL Mutations

**Crear un nuevo mensaje:**
```graphql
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
```

**Crear mensajes con respuestas (comportamiento igual a subscription):**
Esta mutation tiene el mismo comportamiento que la subscription `recibirMensajes`, pero retorna todos los mensajes de forma síncrona en una lista:

```graphql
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
```

**Comportamiento:**
1. Recibe el mensaje inicial con `texto` y `usuario`
2. Genera 5 mensajes adicionales con intervalo de 1 segundo cada uno
3. Retorna todos los mensajes (1 inicial + 5 respuestas) en una lista
4. Cada mensaje adicional tiene el formato: "Respuesta N a: [texto original]"
5. El usuario de los mensajes adicionales es "Sistema"
6. Todos los mensajes se almacenan automáticamente

**Diferencia con Subscription:**
- **Mutation**: Retorna todos los mensajes de una vez (síncrono, espera ~5 segundos)
- **Subscription**: Envía mensajes uno por uno en tiempo real (asíncrono, WebSocket)

### Subscription

Las subscriptions funcionan nativamente con gqlgen a través de WebSocket. Puedes probarlas directamente en GraphQL Playground:

```graphql
subscription {
  recibirMensajes(input: { 
    texto: "Hola mundo", 
    usuario: "Juan" 
  }) {
    id
    texto
    fecha
    usuario
  }
}
```

**Comportamiento:**
1. El servidor recibe el mensaje inicial con `texto` y `usuario`
2. Retorna inmediatamente el mensaje recibido
3. Genera y envía 5 mensajes adicionales con intervalo de 1 segundo cada uno
4. Cada mensaje adicional tiene el formato: "Respuesta N a: [texto original]"
5. El usuario de los mensajes adicionales es "Sistema"

### Ejemplo de Respuesta

Cuando ejecutas la subscription, recibirás una serie de mensajes:

```json
{
  "data": {
    "recibirMensajes": {
      "id": "msg-1234567890",
      "texto": "Hola mundo",
      "fecha": "2024-01-01T12:00:00Z",
      "usuario": "Juan"
    }
  }
}
```

Seguido de:

```json
{
  "data": {
    "recibirMensajes": {
      "id": "msg-1234567891-1",
      "texto": "Respuesta 1 a: Hola mundo",
      "fecha": "2024-01-01T12:00:01Z",
      "usuario": "Sistema"
    }
  }
}
```

Y así sucesivamente hasta 5 mensajes adicionales.

## Tecnologías Utilizadas

- **Go 1.21+**: Lenguaje de programación
- **Chi v5**: Framework HTTP router
- **gqlgen v0.17+**: Generador de código GraphQL para Go
- **GraphQL Playground**: Interfaz gráfica para probar GraphQL

## Endpoints

| Endpoint | Método | Descripción |
|----------|--------|-------------|
| `/` | GET | GraphQL Playground (interfaz gráfica) |
| `/graphql` | POST | Endpoint GraphQL (soporta queries, mutations y subscriptions) |
| `/health` | GET | Health check del servidor |

## Desarrollo con gqlgen

### Modificar el Schema

1. Edita `graph/schema.graphqls`
2. Regenera el código:
```bash
go run github.com/99designs/gqlgen generate
```

### Implementar Resolvers

Los resolvers se implementan en `graph/schema.resolvers.go`. Este archivo se regenera automáticamente, pero tus implementaciones se preservan.

### Configuración

La configuración de gqlgen está en `gqlgen.yml`. Puedes personalizar:
- Ubicación de modelos generados
- Estructura de resolvers
- Paquetes y nombres

## Notas

- El servidor genera 5 mensajes adicionales después del mensaje inicial
- Cada mensaje adicional se envía con un intervalo de 1 segundo
- Las subscriptions usan WebSocket automáticamente (gqlgen lo maneja)
- GraphQL Playground soporta subscriptions directamente en el navegador

## Ventajas de gqlgen

- ✅ **Type-safe**: Código generado con tipos seguros
- ✅ **Schema-first**: Define el schema en GraphQL SDL
- ✅ **Auto-generación**: Resolvers y modelos generados automáticamente
- ✅ **Subscriptions nativas**: Soporte completo para subscriptions con WebSocket
- ✅ **Playground integrado**: Interfaz gráfica para desarrollo
