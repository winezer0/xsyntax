import java.util.ArrayList;
import java.util.List;

public class Test1 {
    private static int total = 0;
    private int count;
    private List<String> names;

    static {
        total = 1;
    }

    public Test1() {
        this.count = 0;
        this.names = new ArrayList<>();
        total++;
    }

    public void increment() {
        this.count++;
    }

    public int getCount() {
        return this.count;
    }

    public void addName(String name) {
        if (name == null) {
            return;
        }
        this.names.add(name);
    }
}
