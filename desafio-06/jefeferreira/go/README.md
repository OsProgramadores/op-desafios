# Desafio #6 - Anagramas

Um anagrama é uma palavra ou frase formada pela reorganização das letras de outra palavra ou frase, usando exatamente as mesmas letras e na mesma quantidade, sem adicionar nem remover nenhuma.

O programa utiliza o arquivo **words.txt** para encontrar palavras que, combinadas, utilizam exatamente todas as letras da expressão original.

## Lógica utilizada para solucionar o desafio

### Backtracking
A geração dos anagramas utiliza **backtracking**, uma técnica que explora diferentes possibilidades de combinação e descarta caminhos que não atendem às restrições.

Para cada palavra candidata, o programa verifica:

- Se a palavra possui tamanho compatível com a quantidade de letras restantes.
- Se todas as letras da palavra estão disponíveis na expressão.
- Se a subtração das frequências mantém uma combinação válida.
- A recursão termina quando todas as letras da expressão são utilizadas.

### Como funciona
O algoritmo é dividido em algumas etapas:

- **Leitura da entrada**: recebe os argumentos da linha de comando e os transforma em uma única expressão.
- **Validação e normalização**: remove os espaços, converte letras minúsculas para maiúsculas e rejeita caracteres inválidos.
- **Contagem de letras**: calcula a frequência de cada letra da expressão utilizando um array de 26 posições.
- **Carregamento do dicionário**: lê o arquivo words.txt, normaliza as palavras, elimina duplicatas e descarta palavras que não podem ser formadas com as letras disponíveis.
- **Ordenação**: organiza as palavras alfabeticamente.
- **Geração dos anagramas**: utiliza recursão e backtracking para construir combinações de palavras, subtraindo as frequências das letras utilizadas em cada etapa.
- **Exibição**: quando todas as letras são utilizadas, imprime a combinação encontrada.

## Validações
- O programa considera exclusivamente letras do alfabeto inglês (A-Z).
- Não são aceitos acentos, números ou caracteres especiais.
- A busca depende das palavras disponíveis no arquivo words.txt.
- O programa pode gerar uma grande quantidade de combinações dependendo do tamanho da expressão e do conteúdo do dicionário.

## Como rodar o código
1. Ter o Go instalado.
2. Ter o arquivo **words.txt** no diretório.
3. Compilar o projeto e gerar o executável.
4. Executar o programa informando a expressão e o caminho do dicionário através do parâmetro -dict.

##### Compilar o projeto e gerar o build
```bash
go build -o anagrama anagramas.go
```

##### Executar o build
```bash
./anagrama -dict words.txt "barco"
```

##### Expressão com espaços
```bash
./anagrama -dict words.txt "sol e mar"
```

##### Expressão com 16 caracteres em menos de 60 segundos
```bash
time ./anagrama -dict words.txt "EXTRATERRESTRIAL"
```

##### Utilizando um dicionário em outro diretório

```bash
./anagrama -dict caminho/para/words.txt "barco"
```

**Importante**: a ordem dos argumentos está correta: as flags (-dict) devem vir antes da expressão, pois o código utiliza o pacote flag do Go.