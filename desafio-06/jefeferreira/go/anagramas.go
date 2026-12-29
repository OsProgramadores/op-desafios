package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

type candidateWord struct {
	word   string
	freqs  [26]int
	length int
}

type normalizedInput struct {
	letters string
}

/* Ponto de entrada do programa, recebe a expressão e opcionalmente o caminho do dicionário via terminal */
func main() {
	dictPath := flag.String("dict", "words.txt", "caminho para o arquivo de dicionário")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "erro de uso: informe a \"expressão\" (opcional: -dict caminho/words.txt)")
		os.Exit(1)
	}

	expr := strings.Join(flag.Args(), " ")

	parsedInput, err := parseAnagramInput(expr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "entrada inválida (%q): %v\n", expr, err)
		os.Exit(1)
	}

	letterBudget := countLetterFrequencies(parsedInput.letters)

	candidates, err := loadCandidateWords(*dictPath, letterBudget)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao carregar dicionário %q: %v\n", *dictPath, err)
		os.Exit(1)
	}

	current := make([]string, 0, len(parsedInput.letters))
	generateAnagrams(candidates, 0, letterBudget, len(parsedInput.letters), current)
}

/* parseAnagramInput valida e normaliza a entrada do usuário, convertendo para maiúsculas e rejeitando caracteres inválidos */
func parseAnagramInput(input string) (normalizedInput, error) {
	var normalized strings.Builder
	var invalidChars []string
	seenInvalid := make(map[rune]struct{})

	for _, r := range input {
		switch {
		case r == ' ' || r == '\t':
		case r >= 'a' && r <= 'z':
			normalized.WriteByte(byte(r - 'a' + 'A'))
		case r >= 'A' && r <= 'Z':
			normalized.WriteByte(byte(r))
		default:
			if _, exists := seenInvalid[r]; !exists {
				seenInvalid[r] = struct{}{}
				invalidChars = append(invalidChars, fmt.Sprintf("%q", r))
			}
		}
	}

	if len(invalidChars) > 0 {
		return normalizedInput{}, fmt.Errorf("caracteres inválidos (%s): apenas letras e espaços são permitidos", strings.Join(invalidChars, ", "))
	}

	clean := normalized.String()
	if clean == "" {
		return normalizedInput{}, errors.New("a expressão precisa conter ao menos uma letra para gerar anagramas")
	}

	return normalizedInput{letters: clean}, nil
}

/* normalizeDictionaryWord valida e normaliza cada palavra do dicionário */
func normalizeDictionaryWord(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("linha vazia")
	}

	var normalized strings.Builder
	for i, r := range trimmed {
		switch {
		case r >= 'a' && r <= 'z':
			normalized.WriteByte(byte(r - 'a' + 'A'))
		case r >= 'A' && r <= 'Z':
			normalized.WriteByte(byte(r))
		default:
			return "", fmt.Errorf("caractere %q fora de A-Z na posição %d", r, i)
		}
	}

	return normalized.String(), nil
}

/* countLetterFrequencies conta a frequência de cada letra */
func countLetterFrequencies(letters string) [26]int {
	var counts [26]int
	for i := 0; i < len(letters); i++ {
		counts[letters[i]-'A']++
	}
	return counts
}

/* isSubset verifica se as frequências de wordCounts não excedem as frequências disponíveis em availableCounts */
func isSubset(wordCounts, availableCounts [26]int) bool {
	for i := 0; i < 26; i++ {
		if wordCounts[i] > availableCounts[i] {
			return false
		}
	}
	return true
}

/* subtractFrequencies subtrai as frequências utilizadas das disponíveis e retorna as quantidades restantes */
func subtractFrequencies(availableCounts, usedCounts [26]int) [26]int {
	var remaining [26]int
	for i := 0; i < 26; i++ {
		remaining[i] = availableCounts[i] - usedCounts[i]
	}
	return remaining
}

/* loadCandidateWords carrega o dicionário, remove palavras inválidas e duplicadas, filtra as combinações possíveis e ordena alfabeticamente */
func loadCandidateWords(path string, availableCounts [26]int) ([]candidateWord, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("não foi possível abrir o arquivo: %w", err)
	}
	defer file.Close()

	seenWords := make(map[string]struct{})
	var entries []candidateWord

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		candidate, err := normalizeDictionaryWord(scanner.Text())
		if err != nil {
			continue
		}
		if _, exists := seenWords[candidate]; exists {
			continue
		}

		letterCounts := countLetterFrequencies(candidate)
		if !isSubset(letterCounts, availableCounts) {
			continue
		}

		seenWords[candidate] = struct{}{}
		entries = append(entries, candidateWord{
			word:   candidate,
			freqs:  letterCounts,
			length: len(candidate),
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("erro de I/O na linha %d de %q: %w", lineNum, path, err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].word < entries[j].word
	})

	return entries, nil
}

/* generateAnagrams gera e imprime recursivamente as combinações de palavras que utilizam todas as letras disponíveis, utilizando backtracking in-place */
func generateAnagrams(
	candidates []candidateWord,
	startIdx int,
	remCounts [26]int,
	remLen int,
	current []string,
) {
	if remLen == 0 {
		fmt.Println(strings.Join(current, " "))
		return
	}

	for i := startIdx; i < len(candidates); i++ {
		candidate := candidates[i]
		if candidate.length > remLen {
			continue
		}
		if !isSubset(candidate.freqs, remCounts) {
			continue
		}

		nextCounts := subtractFrequencies(remCounts, candidate.freqs)
		current = append(current, candidate.word)
		generateAnagrams(candidates, i+1, nextCounts, remLen-candidate.length, current)
		current = current[:len(current)-1]
	}
}
