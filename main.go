package main

import (
	"errors"
	"fmt"
	"strings"
)

type Productos struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p *Productos) SetID(id int) error {
	if id <= 0 {
		return errors.New("el ID debe ser un número positivo")
	}
	p.ID = id
	return nil
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) (Productos, error) {
	p := Productos{}
	if err := p.SetID(id); err != nil {
		return p, err
	}
	if err := p.SetNombre(nombre); err != nil {
		return p, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return p, err
	}
	if err := p.SetCantidad(cantidad); err != nil {
		return p, err
	}
	if err := p.SetGarantia(garantia); err != nil {
		return p, err
	}
	return p, nil
}
func (p *Productos) SetGarantia(garantia int) error {
	if garantia < 0 {
		return errors.New("la garantía no puede ser negativa")
	}

	return nil
}
func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) (Productos, error) {
	p := Productos{}
	if err := p.SetID(id); err != nil {
		return p, err
	}
	if err := p.SetNombre(nombre); err != nil {
		return p, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return p, err
	}
	if err := p.SetCantidad(cantidad); err != nil {
		return p, err
	}
	if err := p.SetFechaExp(fechaExp); err != nil {
		return p, err
	}
	return p, nil
}
func (p *Productos) SetFechaExp(fechaExp string) error {
	if strings.TrimSpace(fechaExp) == "" {
		return errors.New("la fecha de expiración no puede estar vacía")
	}
	return nil
}

func (p *Productos) SetNombre(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("el nombre no puede estar vacío")
	}
	p.Nombre = nombre
	return nil
}

func (p *Productos) SetPrecio(precio float64) error {
	if precio < 0 {
		return errors.New("el precio no puede ser negativo")
	}
	p.Precio = precio
	return nil
}

func (p *Productos) SetCantidad(cantidad int) error {
	if cantidad < 0 {
		return errors.New("la cantidad no puede ser negativa")
	}
	p.Cantidad = cantidad
	return nil
}
func (p *Productos) MostrarInfo() string {
	return fmt.Sprintf("ID: %d, Nombre: %s, Precio: %.2f, Cantidad: %d", p.ID, p.Nombre, p.Precio, p.Cantidad)
}
func main() {
	producto1, err := NuevoProductoElectronico(1, "Laptop", 999.99, 10, 24)
	if err != nil {
		fmt.Println("Error al crear producto electrónico:", err)
	} else {
		fmt.Println("Producto electrónico creado:", producto1.MostrarInfo())
	}
	producto2, err := NuevoProductoAlimento(2, "Manzanas", 3.99, 50, "2024-12-31")
	if err != nil {
		fmt.Println("Error al crear producto alimenticio:", err)
	} else {
		fmt.Println("Producto alimenticio creado:", producto2.MostrarInfo())
	}
}
