class Car {
    constructor(brand) {
        this.brand = brand;
    }

    drive() {
        console.log("Vroom");
    }
}

const myCar = new Car("Toyota");
myCar.drive();
