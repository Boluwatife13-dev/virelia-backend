const themeButton = document.getElementById("theme");

if (localStorage.getItem("theme") === "dark") {
  document.body.classList.add("dark");
}

if (themeButton) {
  themeButton.addEventListener("click", () => {
    document.body.classList.toggle("dark");

    const dark = document.body.classList.contains("dark");
    localStorage.setItem("theme", dark ? "dark" : "light");
  });
}