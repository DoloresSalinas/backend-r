package models

import "time"

type Book struct {
	LibroID                int       `json:"id" db:"libro_id"`
	Titulo           string    `json:"titulo" db:"titulo"`
	Genero           string    `json:"genero" db:"genero"`
	FechaPublicacion time.Time `json:"fecha_publicacion"`
	Sinopsis         string    `json:"sinopsis" db:"sinopsis"`
	EstadoL          string    `json:"estado_l" db:"estado_l"`
	AutorID          int       `json:"autor_id" db:"autor_id"`
	ImagenUrl        *string    `json:"imagen_url" db:"imagen_url"`
}


type BookInput struct {
	Titulo           string    `json:"titulo" db:"titulo"`
	Genero           string    `json:"genero" db:"genero"`
	FechaPublicacion string `json:"fecha_publicacion"`
	Sinopsis         string    `json:"sinopsis" db:"sinopsis"`
	EstadoL          string    `json:"estado_l" db:"estado_l"`
	AutorID          int       `json:"autor_id" db:"autor_id"`
	ImagenUrl        *string    `json:"imagen_url" db:"imagen_url"`
}
