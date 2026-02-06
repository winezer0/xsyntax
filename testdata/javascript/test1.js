import { join } from "path";

function add(a, b) {
    if (a < 0) {
        return b;
    }
    return a + b;
}

const multiply = (a, b) => a * b;

function formatName(name) {
    return name.trim().toUpperCase();
}

class MathHelper {
    constructor(factor) {
        this.factor = factor;
    }

    calcTotal(value) {
        return value * this.factor;
    }
}

MathHelper.defaultFactor = 2;

var x = 10;
let y = 20;
const globalCount = 1;
const filePath = join("root", "file.txt");
const helper = new MathHelper(MathHelper.defaultFactor);
const total = helper.calcTotal(add(x, y));
if (globalCount > 0) {
    console.log(formatName(filePath), total, multiply(x, y));
}
