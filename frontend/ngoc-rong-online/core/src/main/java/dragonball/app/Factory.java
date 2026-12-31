package dragonball.app;
import dragonball.app.Factory;

/**
 * Factory tạo 1 đối tượng khi được gọi. Thay thế
 * {@code java.util.function.Supplier} (Java 8) để biên dịch được trên
 * runtime MobiVM (Java 7) cho iOS.
 *
 * @param <T> kiểu đối tượng được tạo.
 */
public interface Factory<T> {
    T create();
}
