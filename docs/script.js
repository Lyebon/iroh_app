const texto = document.getElementById("frases"); // busca el elemento por su id
const nuevoTexto = document.getElementById("agregar_frases")
const boton1 = document.getElementById("boton1");
const boton2 = document.getElementById("boton2");

async function pedirFrase() {
  const response = await fetch("/api/frases");
  const data = await response.json(); // convierte el JSON en un objeto
  texto.textContent = data["frases"]/* 2. ¿qué campo de data? */;
}

async function agregarFrase() {
  const response = await fetch("/api/agregar_frases", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ frase: nuevoTexto.value }),
  });

  if (!response.ok) {
    texto.textContent = "No se pudo guardar la frase";
    return;
  }

  nuevoTexto.value = "";
  texto.textContent = "¡Frase agregada!";
}

boton1.addEventListener("click", pedirFrase); // al hacer click, ejecuta la función
boton2.addEventListener("click", agregarFrase);