class Car {
    constructor(brand) {
        this.brand = brand;
        this.speed = 0;
    }

    drive() {
        console.log("Vroom");
    }

    setSpeed(speed) {
        if (speed < 0) {
            this.speed = 0;
            return;
        }
        this.speed = speed;
    }

    static createDefault() {
        return new Car("Default");
    }
}

function logBrand(car) {
    return car.brand;
}

const myCar = new Car("Toyota");
myCar.setSpeed(30);
const backupCar = Car.createDefault();
if (myCar.speed > 0) {
    console.log(logBrand(backupCar));
}
myCar.drive();
