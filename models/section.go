package models

import "time"

type Section struct {
    ApartadoID     int       `json:"apartado_id" db:"apartado_id"`
    LectorID      int       `json:"lector_id" db:"lector_id"`
    LibroID       int       `json:"libro_id" db:"libro_id"`
    FechaApartado time.Time `json:"fecha_apartado" db:"fecha_apartado"`
    FechaDevolucion *time.Time `json:"fecha_devolucion,omitempty" db:"fecha_devolucion"` // puntero para permitir null
    EstadoA       string    `json:"estado_a" db:"estado_a"`
}


type SectionInput struct { 
    LectorID      int       `json:"lector_id" db:"lector_id"`
    LibroID       int       `json:"libro_id" db:"libro_id"` 
    FechaDevolucion string `json:"fecha_devolucion,omitempty"` 
    EstadoA       string    `json:"estado_a" db:"estado_a"`
}
