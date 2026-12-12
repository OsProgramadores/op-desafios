public class Main {
  public static void main(String[] args) {
    int lim = 10000;
    boolean[] composto = new boolean[lim + 1];
    for (int i = 2; i * i <= lim; i++) {
      if (!composto[i]) {
        for (int j = i * i; j <= lim; j += i) {
          composto[j] = true;
        }
      }
    }
    for (int i = 2; i <= lim; i++) {
      if (!composto[i]) {
        System.out.println(i);
      }
    }
  }
}
