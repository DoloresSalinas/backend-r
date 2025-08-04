package models

import "time"

type User struct {
	UsuarioID        int       `json:"usuario_id"`
	Nombre           string    `json:"nombre"`
	App              string    `json:"app"`
	Apm              string    `json:"apm"`
	Email            string    `json:"email"`
	Password         string    `json:"password"`
	Telefono         string    `json:"telefono"`
	Direccion        string    `json:"direccion"`
	FechaNacimiento  time.Time `json:"fecha_nacimiento"`
	Nacionalidad     string    `json:"nacionalidad"`
	RolID     	int    `json:"rol_id"`
	FechaRegistro    time.Time `json:"fecha_registro"` 
	EstadoUs        string    `json:"estado_us"` 
}


type UserInput struct {
	Nombre            string `json:"nombre"`
	App               string `json:"app"`
	Apm               string `json:"apm"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	Telefono          string `json:"telefono"`
	Direccion         string `json:"direccion"`
	FechaNacimiento   string `json:"fecha_nacimiento"`  
	Nacionalidad     string    `json:"nacionalidad"`
	RolID     	int    `json:"rol_id"`
	FechaRegistro   string `json:"fecha_registro"` 
	EstadoUs         string `json:"estado_us"` 
}
