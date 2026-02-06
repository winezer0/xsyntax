import { readFileSync } from "fs";

function greeter(person: string): string {
    return "Hello, " + person;
}

class UserProfile {
    name: string;
    score: number;
    constructor(name: string, score: number) {
        this.name = name;
        this.score = score;
    }

    greet(): string {
        if (this.score > 0) {
            return greeter(this.name);
        }
        return "Hello, Guest";
    }
}

let user = "Jane User";
const profile = new UserProfile(user, 1);
const content = readFileSync("input.txt", "utf8");
console.log(profile.greet(), content.length);
