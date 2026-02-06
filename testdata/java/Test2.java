import java.time.LocalDate;

public interface Animal {
    void makeSound();
}

public class Dog implements Animal {
    private static int total = 0;
    private String name;
    private LocalDate createdAt;

    static {
        total = 1;
    }

    public Dog() {
        this.name = "Dog";
        this.createdAt = LocalDate.now();
        total++;
    }

    @Override
    public void makeSound() {
        System.out.println("Bark");
    }

    public String getName() {
        return this.name;
    }
}
