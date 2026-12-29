const texto = document.getElementById("frases"); // busca el elemento por su id
const nuevoTexto = document.getElementById("agregar-frases")
const boton1 = document.getElementById("boton1");
const boton2 = document.getElementById("boton2");

async function pedirFrases() {
  const response = await fetch("/api/frases");
  const data = await response.json(); // convierte el JSON en un objeto
  texto.textContent = data.frase;
}

async function agregarFrases() {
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

boton1.addEventListener("click", pedirFrases); // al hacer click, ejecuta la función
boton2.addEventListener("click", agregarFrases);