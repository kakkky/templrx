let count = 0;
const button = document.createElement("button");
button.id = "counter";
button.type = "button";
button.textContent = "Clicked 0 times";
button.addEventListener("click", () => (button.textContent = `Clicked ${++count} times`));
document.getElementById("main").append(button);
