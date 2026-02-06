import math

def add(a, b):
    if a < 0:
        return b
    return a + b

def greet(name):
    print(f"Hello, {name}")

def area(radius):
    return math.pi * radius * radius

x = 10
y = 20
result = add(x, y)
radius = 3
value = area(radius)
if value > 0:
    greet("User")
