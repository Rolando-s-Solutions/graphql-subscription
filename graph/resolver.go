package graph

import (
	"sync"

	"graphql-subscription-server/graph/model"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	mensajes []*model.Mensaje
	mu       sync.RWMutex
}

// NewResolver crea un nuevo resolver con almacenamiento en memoria
func NewResolver() *Resolver {
	return &Resolver{
		mensajes: make([]*model.Mensaje, 0),
	}
}

// AgregarMensaje agrega un mensaje al almacenamiento
func (r *Resolver) AgregarMensaje(mensaje *model.Mensaje) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mensajes = append(r.mensajes, mensaje)
}

// ObtenerMensajes retorna todos los mensajes
func (r *Resolver) ObtenerMensajes() []*model.Mensaje {
	r.mu.RLock()
	defer r.mu.RUnlock()
	// Retornar una copia para evitar problemas de concurrencia
	result := make([]*model.Mensaje, len(r.mensajes))
	copy(result, r.mensajes)
	return result
}

// ObtenerMensajePorID retorna un mensaje por su ID
func (r *Resolver) ObtenerMensajePorID(id string) *model.Mensaje {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, msg := range r.mensajes {
		if msg.ID == id {
			return msg
		}
	}
	return nil
}
