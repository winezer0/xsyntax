interface Point {
    x: number;
    y: number;
}

class Shape {
    area: number;
    constructor(area: number) {
        this.area = area;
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
