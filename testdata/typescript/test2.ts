import { join } from "path";

interface Point {
    x: number;
    y: number;
}

class Shape {
    area: number;
    static shapeCount = 0;
    constructor(area: number) {
        this.area = area;
        Shape.shapeCount++;
    }

    scale(factor: number): number {
        let result = this.area;
        for (let i = 0; i < factor; i++) {
            result += this.area;
        }
        return result;
    }
}

class Square extends Shape implements Point {
    x: number;
    y: number;
    constructor(x: number, y: number, area: number) {
        super(area);
        this.x = x;
        this.y = y;
    }
}

const pathValue = join("root", "square.txt");
const square = new Square(1, 2, 3);
square.scale(2);
console.log(pathValue, Shape.shapeCount);
