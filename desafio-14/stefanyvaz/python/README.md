# Desafio 14 - Expressões Numéricas

Solução em Python 3, sem bibliotecas externas de expressões: o parser é
recursivo descendente, escrito à mão, e a avaliação usa `Fraction` da
biblioteca padrão para não perder precisão nas divisões.

Precedência implementada: `^` (associativo à direita) > `*` e `/` >
`+` e `-`, com parênteses e menos unário. Divisão por zero imprime
`ERR DIVBYZERO`; qualquer erro de sintaxe imprime `ERR SYNTAX`.

## Como executar

Com o arquivo de dados como argumento:

```
python3 desafio14.py d14.txt
```

Ou pela entrada padrão:

```
python3 desafio14.py < d14.txt
```
