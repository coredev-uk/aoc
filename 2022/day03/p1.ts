const listOfStrings = (await Deno.readTextFile("input.txt")).split("\n");

function calculateSumOfStrings(listOfChars: Array<string>): number {
    console.log(listOfChars)
    let alphabet = "abcdefghijklmnopqrstuvwxyz".split("")
    alphabet = alphabet.concat(alphabet.map((letter) => letter.toUpperCase()))
    let sum = 0
    listOfChars.forEach((char) => {
        if (alphabet.includes(char)) {
            sum += alphabet.indexOf(char) + 1
        }
    });
    return sum
}


function processPart1(stringToProcess: string): number {
    const compartments = stringToProcess.split("")
    const compartment1 = compartments.splice(0, compartments.length / 2)
    const compartment2 = compartments
    const commonLetters: Array<string> = []

    // Process Compartment 1
    compartment1.forEach((letter: string) => {
        if (compartment2.includes(letter) && !commonLetters.includes(letter)) {
            commonLetters.push(letter)
        }
    })

    if (commonLetters.length === 0) {
        return 0
    } else {
        return calculateSumOfStrings(commonLetters)
    }
}

let currentTotal = 0
listOfStrings.forEach((stringToProcess: string) => {
    currentTotal += processPart1(stringToProcess)
})
console.log(`Total Score: ${currentTotal}`)
