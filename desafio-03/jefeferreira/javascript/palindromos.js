// verifica se um número é palíndromo
function ehPalindromo(numero) {
    const original = numero;
    let invertido = 0;

    while (numero > 0) {
        invertido = invertido * 10 + (numero % 10);
        numero = Math.floor(numero / 10);
    }

    return original === invertido;
}

// busca todos os números palíndromos em um intervalo
function buscarPalindromos(inicio, fim) {
    const resultado = [];
    for (let i = inicio; i <= fim; i++) {
        if (ehPalindromo(i)) {
            resultado.push(i);
        }
    }
    return resultado;
}

const inicio = Number(process.argv[2]);
const fim = Number(process.argv[3]);

console.log(buscarPalindromos(inicio, fim));
