const texto = document.getElementById("frase"); // busca el elemento por su id
const boton = document.getElementById("boton");

async function pedirFrase() {
  const response = await fetch("/api/frase");
  const data = await response.json(); // convierte el JSON en un objeto
  texto.textContent = data["frase"]/* 2. ¿qué campo de data? */;
}

boton.addEventListener("click", pedirFrase); // al hacer click, ejecuta la función