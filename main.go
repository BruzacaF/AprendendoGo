package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func adicionarNumero(nums []int, n int) ([]int, error) {
	if n < 0 {
		return nums, errors.New("números negativos não são permitidos")
	}

	return append(nums, n), nil
}

func listarNumeros(nums []int) {
	if len(nums) == 0 {
		fmt.Println("Lista vazia.")
		return
	}

	for i, v := range nums {
		fmt.Printf("[%d] %d\n", i, v)
	}
}

func removerPorIndice(nums []int, indice int) ([]int, error) {
	if indice < 0 || indice >= len(nums) {
		return nums, errors.New("índice inválido")
	}

	nums = append(nums[:indice], nums[indice+1:]...)
	return nums, nil
}

func estatisticas(nums []int) (int, int, float64, error) {
	if len(nums) == 0 {
		return 0, 0, 0, errors.New("lista vazia")
	}

	minimo := nums[0]
	maximo := nums[0]
	soma := 0

	for _, v := range nums {
		minimo = min(minimo, v)
		maximo = max(maximo, v)
		soma += v
	}

	media := float64(soma) / float64(len(nums))
	return minimo, maximo, media, nil
}

func divisaoSegura(a int, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return float64(a) / float64(b), nil
}

func limparLista() []int {
	return []int{}
}

func lerInt(reader *bufio.Reader) (int, error) {
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	input = strings.TrimSpace(input)
	valor, err := strconv.Atoi(input)
	if err != nil {
		return 0, errors.New("entrada inválida")
	}

	return valor, nil
}

func ordenarCrescente(nums []int) {
	sort.Ints(nums)
}

func ordenarDecrescente(nums []int) {
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
}

func listarPares(nums []int) {
	if len(nums) == 0 {
		fmt.Println("Lista vazia")
		return
	}

	for _, v := range nums {
		if v%2 == 0 {
			fmt.Printf("[%d] ", v)
		}
	}
}

func exportarParaArquivo(nums []int) error {

	arquivo, err := os.Create("./numeros.txt")
	if err != nil {
		return err
	}

	defer arquivo.Close()

	for _, v := range nums {
		linha := fmt.Sprintf("%d\n", v)
		arquivo.WriteString(linha)
	}

	return nil
}

func main() {

	reader := bufio.NewReader(os.Stdin)
	var numeros []int

	for {
		fmt.Println("\n===== Gerenciador de Números =====")
		fmt.Println("1) Adicionar número")
		fmt.Println("2) Listar números")
		fmt.Println("3) Remover por índice")
		fmt.Println("4) Estatísticas")
		fmt.Println("5) Divisão segura")
		fmt.Println("6) Limpar lista")
		fmt.Println("7) Lista crescente")
		fmt.Println("8) Listar decrescente")
		fmt.Println("9) Lista pares")
		fmt.Println("10) Exportar Lista")
		fmt.Println("0) Sair")
		fmt.Print("Escolha: ")

		opcao, err := lerInt(reader)
		if err != nil {
			fmt.Println("Erro:", "Selecione uma opção valída!!")
			continue
		}

		switch opcao {

		case 1:
			fmt.Print("Digite um número: ")
			n, err := lerInt(reader)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			_, err = adicionarNumero(numeros, n)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

		case 2:
			listarNumeros(numeros)

		case 3:
			fmt.Print("Digite o índice para remover: ")
			indice, err := lerInt(reader)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			numeros, err = removerPorIndice(numeros, indice)
			if err != nil {
				fmt.Println("Erro:", err)
			}

		case 4:
			minimo, maximo, media, err := estatisticas(numeros)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			fmt.Println(numeros)
			fmt.Println(minimo)
			fmt.Println("Máximo:", maximo)
			fmt.Println("Média:", media)

		case 5:
			fmt.Print("Digite o primeiro número: ")
			a, err := lerInt(reader)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			fmt.Print("Digite o segundo número: ")
			b, err := lerInt(reader)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			resultado, err := divisaoSegura(a, b)
			if err != nil {
				fmt.Println("Erro:", err)
				continue
			}

			fmt.Println("Resultado:", resultado)

		case 6:
			numeros = limparLista()
			fmt.Println("Lista limpa.")

		case 7:
			ordenarCrescente(numeros)

		case 8:
			ordenarDecrescente(numeros)

		case 9:
			listarPares(numeros)
		case 10:
			err := exportarParaArquivo(numeros)
			if err != nil {
				fmt.Println("Erro ao exportar", err)
			} else {
				fmt.Println("Arquivo numeros.txt criado")
			}

		case 0:
			fmt.Println("Encerrando...")
			return

		default:
			fmt.Println("Opção inválida.")
		}
	}
}
