using System;
using System.Text;

public interface IGreeter
{
    void Greet(string name);
}

public class Greeter : IGreeter
{
    public string Greeting { get; set; }
    public static int Total { get; private set; }

    public Greeter()
    {
        Greeting = "Hello";
        Total++;
    }

    public void Greet(string name)
    {
        Console.WriteLine($"{Greeting}, {name}");
        var builder = new StringBuilder();
        builder.Append(Greeting);
        builder.Append(", ");
        builder.Append(name);
        Console.WriteLine(builder.ToString());
    }
}
