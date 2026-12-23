type Animal = { name: string };
type Dog = Animal & { bark(): string };
const formatAnimal = (animal: Animal) => animal.name.toUpperCase();
const formatDog: (dog: Dog) => string = formatAnimal;
const dog: Dog = { name: "Rex", bark: () => "woof" };
console.log(formatDog(dog));
