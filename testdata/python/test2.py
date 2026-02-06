class Person:
    species = "Human"

    def __init__(self, name):
        self.name = name
        self.age = 0

    def say_hello(self):
        if self.age > 0:
            return f"Hi, I'm {self.name}"
        return f"Hi, I'm {self.name}"

    def set_age(self, age):
        if age < 0:
            self.age = 0
            return
        self.age = age

global_flag = True
p = Person("Bob")
p.set_age(2)
if global_flag:
    print(p.say_hello())
