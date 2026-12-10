const menuButton = document.getElementById("menu");
const navLinks = document.getElementById("links");

if (menuButton && navLinks) {
  menuButton.addEventListener("click", () => {
    navLinks.classList.toggle("open");
  });
}