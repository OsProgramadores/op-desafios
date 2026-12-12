# Desafio 02 - Números Primos

## Objetivo

Listar todos os números primos de 1 a 10.000.

## Implementação

O programa utiliza o algoritmo Crivo de Eratóstenes para identificar números primos de forma eficiente.

A implementação utiliza um array booleano, laços de repetição e estruturas condicionais para marcar os múltiplos dos números primos como compostos.

O algoritmo realiza a eliminação dos múltiplos utilizando fatores até a raiz quadrada do limite máximo.

Após essa etapa, os números não marcados como compostos, a partir de 2, são exibidos no terminal.

## Complexidade

- Complexidade de tempo: O(n log log n).
- Complexidade de espaço: O(n).

## Requisitos

- Java 17 ou superior.

## Como executar

Compile o programa:

```bash
javac Main.java
```

Execute o programa:

```bash
java Main
```

## Resultado esperado

O programa exibe os 1229 números primos existentes entre 1 e 10.000.

## Autor

Murilo Bueno de Lima