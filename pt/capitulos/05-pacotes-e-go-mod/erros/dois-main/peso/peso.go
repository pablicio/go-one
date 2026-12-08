// Package peso faz as contas do ticket em quilos inteiros.
package peso

// Liquido devolve o peso da carga: o bruto menos a tara.
func Liquido(bruto, tara int) int {
	return bruto - tara
}

func toneladas(kg int) int {
	return kg / 1000
}

// Toneladas divide os quilos em toneladas inteiras
// e nos quilos que sobram.
func Toneladas(kg int) (int, int) {
	return kg / 1000, kg % 1000
}
