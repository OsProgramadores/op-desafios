public class Main {
    public static void main(String[] args) {
        for (int i = 2; i <= 10000; i++) {
            boolean ehPrimo = true;
            for (int j = 2; j < i; j++) {
                if (i % j == 0) {
                    ehPrimo = false;
                    break;
                }
            }
            if (ehPrimo) {
                System.out.println(i);
            }
        }
    }
}
