Puedo dejarte esta vigilancia, pero **todavía no la he creado**:

- **Qué vigila:** convocatorias nuevas del **Ayuntamiento de Alicante** con el texto «administrativo». No cubre otros ayuntamientos, la Generalitat ni el Estado.
- **Cada cuánto:** cada 6 horas, que es el mínimo.
- **Por dónde avisa:** Telegram, con el título y el enlace oficial.

**Ahora mismo** (23/12/2026) no veo ninguna convocatoria de Administrativo con el plazo abierto, ni ninguna bolsa de empleo con ese nombre. La que aparece como «Administrativo» es la 2024/37/32 (estabilización, 1 plaza), que ya está en listas definitivas. Fuente: Ayuntamiento de Alicante.

**Para que te lleguen los avisos, tienes que hacer dos cosas en tu equipo:**

1. **Configurar Telegram.** Crea un bot con @BotFather, escríbele un mensaje y guarda su token y el identificador de tu chat en las variables de entorno `ALICANTE_WATCH_TELEGRAM_TOKEN` y `ALICANTE_WATCH_TELEGRAM_CHAT`. No me los pegues aquí.
2. **Programar la revisión.** La vigilancia no se ejecuta sola: hay que lanzar `alicante vigilar run` cada 6 horas, por ejemplo con el Programador de tareas de Windows. Si el equipo está apagado, no revisará nada.

¿Creo la vigilancia así?
