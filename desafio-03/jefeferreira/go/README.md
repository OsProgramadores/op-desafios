# Desafio #3 - Números palindrômicos

Um palíndromo é uma palavra ou expressão que pode ser lida da esquerda para a direita ou da direita para a esquerda mantendo o mesmo significado.

## Lógica utilizada para solucionar o desafio

O código foi dividido em 3 funções principais.

### 1. isPalindrome(n uint64) bool

A função é responsável por verificar se um número é palíndromo. Ela recebe um número inteiro sem sinal **uint64**.

- Convertemos o número para uma string utilizando **strconv.FormatUint()**, permitindo acessar individualmente seus caracteres.
- Utilizamos o algoritmo **two pointers** para verificar se um número é palíndromo.
  - **Left**: ponteiro que inicia no primeiro índice.
  - **Right**: ponteiro que inicia no último caractere.
  - Ambos os ponteiros avançam em direção ao centro, comparando os caracteres até se encontrarem ou identificarem uma diferença.
  - Caso todas as comparações sejam iguais, retorna **true**; caso contrário, retorna **false**.

### 2. findPalindromes(start, end uint64) []uint64

A função é responsável por encontrar todos os números palíndromos dentro do intervalo informado.

- A função percorre os números do início até o fim, verificando cada um com **isPalindrome()**.
- Quando encontra um número palíndromo, adiciona o valor ao slice result.
- Ao final, retorna a lista de números encontrados.

### 3. parseNumber(value string) (uint64, error)

A função é responsável por validar e converter os argumentos recebidos pelo terminal.

- Utiliza **strconv.ParseUint()** para converter uma string em um número inteiro sem sinal de 64 bits.
- Também verifica se o número informado é maior que zero.
- Caso o valor seja inválido ou igual a zero, retorna um erro.

### Validações

O programa possui algumas validações para evitar entradas inválidas:

- Precisa ter dois argumentos.
- Não permite números iguais a zero.
- Não aceita valores que não possam ser convertidos para uint64.
- Não permite que o número inicial seja maior que o número final.

### Como rodar o código

1. Ter o Go instalado.
2. Executar o comando no terminal, informando o início e o fim do intervalo.

```bash
go run palindrome.go 1 20
```