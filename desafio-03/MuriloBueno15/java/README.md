# Desafio 03 - Números palindrômicos

Imprime todos os números palindrômicos entre dois limites inteiros positivos,
incluindo os próprios limites, até o máximo de 2^64 - 1 (18446744073709551615).

## Como executar

Requer Java 21.

```
javac Main.java
java Main <inicio> <fim>
```

Exemplos:

```
java Main 1 20
java Main 3000 3010
java Main 101 121
```

Saídas, uma por linha:

- `1 20`: 1, 2, 3, 4, 5, 6, 7, 8, 9, 11
- `3000 3010`: 3003
- `101 121`: 101, 111, 121

## Entrada inválida

O programa confere os argumentos antes de processar. Em caso de problema,
mostra uma mensagem e termina, sem exibir erro:

- quantidade de argumentos diferente de 2: mostra o modo de uso;
- limite que não seja um inteiro positivo (texto, número negativo, zero ou
  decimal) ou que passe de 18446744073709551615: mostra uma mensagem;
- início maior que o fim: mostra uma mensagem.

## Como funciona

O programa não testa os números do intervalo um a um. Um palíndromo fica
definido pela sua metade da esquerda: de `12` saem `1221` (tamanho par) e
`121` (tamanho ímpar). Então ele percorre apenas as metades e monta cada
palíndromo espelhando-a.

1. Para cada quantidade de dígitos entre a de `inicio` e a de `fim`, o método
   `gerar` percorre as metades possíveis em ordem crescente. Por isso a
   saída já sai ordenada.
2. O método `montar` espelha a metade. No tamanho ímpar, o dígito do meio
   não é repetido.
3. Quando o `inicio` tem a mesma quantidade de dígitos do tamanho, o laço
   começa na metade formada pelos primeiros dígitos do `inicio`, e não na
   menor metade possível.
4. Como os palíndromos crescem junto com as metades, o laço termina assim
   que um deles passa do `fim`.
5. Os palíndromos de 20 dígitos podem ultrapassar 2^64 - 1. Antes de
   converter o texto em número, ele é comparado como texto com o `fim`
   (os dois têm 20 dígitos), e o laço para se o palíndromo já o ultrapassou.
6. O método `ehLimiteValido` confere se cada argumento é um inteiro positivo
   que cabe em 64 bits sem sinal.

## Observações

- Os valores são lidos e comparados como inteiros de 64 bits sem sinal
  (`parseUnsignedLong`, `compareUnsigned` e `toUnsignedString`).
- O bônus (precisão arbitrária) não foi implementado.
- Com limites muito distantes, como `1` e `18446744073709551615`, o programa
  é correto, mas imprimiria mais de 10 bilhões de linhas, pois essa é a
  quantidade real de palíndromos no intervalo.