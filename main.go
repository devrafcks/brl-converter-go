package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	taxas := map[string]float64{
		"USD": 0.1883, 
		"EUR": 0.1608,  
		"GBP": 0.1397,  
		"JPY": 28.3370, 
	}


	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== Conversor de Moeda (BRL) ===")

	fmt.Print("Digite o valor em Reais (BRL): ")
	scanner.Scan()
	inputValor := strings.TrimSpace(scanner.Text())
	valorBRL, err := strconv.ParseFloat(inputValor, 64)
	if err != nil {
		fmt.Println("Valor inválido. Use números, ex: 100.50")
		return
	}

	fmt.Print("Digite a moeda de destino (USD, EUR, GBP, JPY): ")
	scanner.Scan()
	moeda := strings.ToUpper(strings.TrimSpace(scanner.Text()))

	taxa, existe := taxas[moeda]
	if !existe {
		fmt.Println("Moeda não suportada.")
		return
	}
	valorConvertido := valorBRL * taxa
	fmt.Printf("%.2f BRL = %.2f %s\n", valorBRL, valorConvertido, moeda)
}
