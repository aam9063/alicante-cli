Puedo dejarlo preparado. Todavía no he creado nada; esto es lo que propongo:

- **Qué vigila:** convocatorias nuevas del Ayuntamiento de Alicante (solo del Ayuntamiento) con el texto «administrativo».
- **Cada cuánto:** cada 6 horas, que es el mínimo para este tipo.
- **Canal:** Telegram. El aviso trae solo el título recortado y el enlace oficial.

**Para que te lleguen los avisos tienes que hacer dos cosas:**

1. Crear un bot con @BotFather en Telegram, escribirle un mensaje y definir en tu equipo estas dos variables de entorno. No me pegues sus valores aquí.
   - `ALICANTE_WATCH_TELEGRAM_TOKEN`: el token del bot.
   - `ALICANTE_WATCH_TELEGRAM_CHAT`: el identificador de tu chat.
2. Programar `alicante vigilar run` cada 6 horas (en Windows, con el Programador de tareas), porque la vigilancia no se ejecuta sola. El equipo tiene que estar encendido.

Ahora mismo, en esta sesión, no veo definida ninguna de las dos variables.

**Cómo está hoy (23/12/2026):** en la lista de convocatorias solo encuentro una con «Administrativo» en el título: la 2024/37, grupo C1, de estabilización, 1 plaza, en estado de listas definitivas. No aparece ninguna de administrativo con el plazo de instancias abierto. Fuente: [Ayuntamiento de Alicante](https://w3.alicante.es/rrhh/oposiciones/).

¿Creo la vigilancia así?
