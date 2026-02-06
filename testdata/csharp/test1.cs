using System;
using System.Collections.Generic;

namespace TestNamespace
{
    public class Calculator
    {
        private static int Total = 0;
        private int lastResult;

        static Calculator()
        {
            Total = 1;
        }

        public int Add(int a, int b)
        {
            lastResult = a + b;
            Total++;
            return lastResult;
        }

        private void Log(string message)
        {
            Console.WriteLine(message);
        }

        public List<int> BuildList(int value)
        {
            var list = new List<int>();
            list.Add(value);
            return list;
        }
    }
}
