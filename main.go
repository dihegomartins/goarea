package goarea

import "math"

// Pi é uma proporção numérica definica pela relação entre
// o perímetro de uma circunferência e seu diâmetro
const Pi = 3.1416

// Circ é responsável por calcular a área dea circunferência
func Circ(raio float64) float64 {
	return math.Pow(raio, 2) * Pi
}

// React é responsável por calcular a área de um retangulo
func Rect(base, altura float64) float64 {
	return base * altura
}

// Não é visível!
func _TrianguloEq(base, altura float64) float64 {
	return (base * altura) / 2
}
