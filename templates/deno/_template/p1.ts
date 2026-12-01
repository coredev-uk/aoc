// Advent of Code @YEAR@, day @DAY@, part 1: https://adventofcode.com/@YEAR@/day/@DAY@
const file = Deno.args.includes("--example") ? "example.txt" : "input.txt";
const lines = (await Deno.readTextFile(file)).trimEnd().split("\n");

console.log(lines.length);
