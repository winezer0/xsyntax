using System;

public interface IGreeter
{
    void Greet(string name);
}

public class Greeter : IGreeter
{
    public string Greeting { get; set; }

    public Greeter()
    {
        Greeting = "Hello";
    }

    public void Greet(string name)
    {
        Console.WriteLine($"{Greeting}, {name}");
    }
}
