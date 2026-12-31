package dragonball.app;
import dragonball.app.Callback;

/**
 * Callback nhận 1 giá trị. Thay thế {@code java.util.function.Consumer}
 * (Java 8) để biên dịch được trên runtime MobiVM (Java 7) cho iOS.
 *
 * @param <T> kiểu giá trị được truyền vào.
 */
public interface Callback<T> {
    void onResult(T value);
}
