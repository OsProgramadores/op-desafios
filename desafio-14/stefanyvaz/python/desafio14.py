#!/usr/bin/env python3
"""Desafio 14 - Expressoes Numericas (OsProgramadores).

Le expressoes (uma por linha) da entrada padrao ou de um arquivo passado
como argumento e imprime o resultado de cada uma. Divisao por zero imprime
"ERR DIVBYZERO" e erro de sintaxe imprime "ERR SYNTAX".

O parser e recursivo descendente, escrito a mao (sem bibliotecas externas
de expressoes). Precedencia: ^ (associativo a direita) > * e / > + e -,
com parenteses e menos unario.
"""

import sys
from fractions import Fraction


class SyntaxErr(Exception):
    """Erro de sintaxe na expressao."""


class DivByZeroErr(Exception):
    """Divisao por zero na expressao."""


def tokenize(text):
    """Quebra a expressao em tokens (numeros e simbolos)."""
    tokens = []
    pos = 0
    while pos < len(text):
        char = text[pos]
        if char.isspace():
            pos += 1
        elif char.isdigit():
            start = pos
            while pos < len(text) and text[pos].isdigit():
                pos += 1
            tokens.append(int(text[start:pos]))
        elif char in "+-*/^()":
            tokens.append(char)
            pos += 1
        else:
            raise SyntaxErr(char)
    return tokens


class Parser:
    """Parser recursivo descendente que monta a arvore da expressao."""

    def __init__(self, tokens):
        self.tokens = tokens
        self.pos = 0

    def peek(self):
        """Retorna o token atual, ou None no fim."""
        if self.pos < len(self.tokens):
            return self.tokens[self.pos]
        return None

    def advance(self):
        """Consome e retorna o token atual."""
        token = self.peek()
        self.pos += 1
        return token

    def parse(self):
        """Analisa a expressao inteira e exige consumir todos os tokens."""
        node = self.expr()
        if self.pos != len(self.tokens):
            raise SyntaxErr("tokens restantes")
        return node

    def expr(self):
        """expr := term (('+' | '-') term)*"""
        node = self.term()
        while self.peek() in ("+", "-"):
            oper = self.advance()
            node = (oper, node, self.term())
        return node

    def term(self):
        """term := factor (('*' | '/') factor)*"""
        node = self.factor()
        while self.peek() in ("*", "/"):
            oper = self.advance()
            node = (oper, node, self.factor())
        return node

    def factor(self):
        """factor := '-' factor | power"""
        if self.peek() == "-":
            self.advance()
            return ("neg", self.factor())
        return self.power()

    def power(self):
        """power := atom ('^' factor)?  (associativo a direita)"""
        node = self.atom()
        if self.peek() == "^":
            self.advance()
            node = ("^", node, self.factor())
        return node

    def atom(self):
        """atom := numero | '(' expr ')'"""
        token = self.advance()
        if isinstance(token, int):
            return token
        if token == "(":
            node = self.expr()
            if self.advance() != ")":
                raise SyntaxErr("parentese nao fechado")
            return node
        raise SyntaxErr("token inesperado")


def evaluate(node):
    """Avalia a arvore usando Fraction para nao perder precisao."""
    if isinstance(node, int):
        return Fraction(node)
    oper = node[0]
    if oper == "neg":
        return -evaluate(node[1])
    left = evaluate(node[1])
    right = evaluate(node[2])
    if oper == "+":
        return left + right
    if oper == "-":
        return left - right
    if oper == "*":
        return left * right
    if oper == "/":
        if right == 0:
            raise DivByZeroErr()
        return left / right
    if oper == "^":
        if right.denominator != 1:
            raise SyntaxErr("expoente nao inteiro")
        if left == 0 and right < 0:
            raise DivByZeroErr()
        return left ** int(right)
    raise SyntaxErr("operador desconhecido")


def format_result(value):
    """Formata o resultado: inteiro quando possivel, senao decimal."""
    if value.denominator == 1:
        return str(value.numerator)
    return str(float(value))


def solve_line(line):
    """Resolve uma linha e retorna a string de saida."""
    try:
        tokens = tokenize(line)
        if not tokens:
            raise SyntaxErr("linha vazia")
        tree = Parser(tokens).parse()
        return format_result(evaluate(tree))
    except DivByZeroErr:
        return "ERR DIVBYZERO"
    except SyntaxErr:
        return "ERR SYNTAX"


def main():
    """Le as expressoes e imprime um resultado por linha."""
    if len(sys.argv) > 1:
        with open(sys.argv[1], encoding="utf-8") as data_file:
            lines = data_file.read().splitlines()
    else:
        lines = sys.stdin.read().splitlines()
    for line in lines:
        if line.strip():
            print(solve_line(line))


if __name__ == "__main__":
    main()
