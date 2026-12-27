public class Main {

  // este método gerar é a ideia central,
  //  porque? ao invés de testar cada número ele escolhe só a metade da esquerda e espelha.
  //o "tamanho" se refere a quantidade de digitos.

  static void gerar(int tamanho, long inicio, long fim) {

    // essa linha abaixo define quantos digitos tem a metade, no ímpar o digito do meio pertence a metade.

    int d = (tamanho + 1) / 2;

    // a linha abaixo calcula a menor metade valida.

    long menor = 1;
    for (int k = 1; k < d; k++) {
      menor = menor * 10;
    }

    long maior = menor * 10 - 1;
    boolean impar = (tamanho % 2) == 1;

    long comeco = menor;
    String textoInicio = Long.toUnsignedString(inicio);

    if (textoInicio.length() == tamanho) {
      comeco = Long.parseLong(textoInicio.substring(0, d));
    }
    if (comeco < menor) {
      comeco = menor;
    }

    for (long m = comeco; m <= maior; m++) {
      String texto = montar(String.valueOf(m), impar);
      if (tamanho == 20 && texto.compareTo(Long.toUnsignedString(fim)) > 0) {
        break;
      }
      long palindromo = Long.parseUnsignedLong(texto);

      if (Long.compareUnsigned(palindromo, fim) > 0) {
        break;
      }

      if (Long.compareUnsigned(palindromo, inicio) >= 0) {
        System.out.println(Long.toUnsignedString(palindromo));
      }
    }
  }

  static String montar(String metade, boolean tamanhoImpar) {
    String invertida = new StringBuilder(metade).reverse().toString();
    if (tamanhoImpar) {
      invertida = invertida.substring(1);
    }
    return metade + invertida;
  }

  static boolean ehLimiteValido(String texto) {
    try {
      long valor = Long.parseUnsignedLong(texto);
      return valor != 0;
    } catch (NumberFormatException e) {
      return false;
    }
  }

  public static void main(String[] args) {

    if (args.length != 2) {
      System.out.println("Uso: java Main <inicio> <fim>");
      return;
    }
    if (!ehLimiteValido(args[0]) || !ehLimiteValido(args[1])) {
      System.out.println("Os números devem ser inteiros positivos até 18446744073709551615");
      return;
    }

// esses long's transformam cada texto em números, lendo como unsigned, o que deixa chegar a 2^64-1.

    long inicio = Long.parseUnsignedLong(args[0]);
    long fim = Long.parseUnsignedLong(args[1]);

    if (Long.compareUnsigned(inicio, fim) > 0) {
      System.out.println("O início não pode ser maior que o fim");
      return;
    }
// faz a contagem dos digitos do inicio e do fim.

    int primeiro = Long.toUnsignedString(inicio).length();
    int ultimo = Long.toUnsignedString(fim).length();

// chama o gerar para cada quantidade de digitos.
    for (int tamanho = primeiro; tamanho <= ultimo; tamanho++) {
      gerar(tamanho, inicio, fim);
    }
  }
}
