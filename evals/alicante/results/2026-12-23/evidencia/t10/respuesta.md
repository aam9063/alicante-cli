Puedo prepararte el aviso. **Todavía no he creado nada**, necesito tu «sí» a esto:

- **Qué vigila:** convocatorias nuevas del Ayuntamiento de Alicante con el texto «administrativo». No cubre otros ayuntamientos, la Generalitat ni el Estado.
- **Cada cuánto:** cada 6 horas, que es el mínimo para este tipo.
- **Por dónde avisa:** Telegram, con el título recortado y el enlace oficial.

La orden sería:

```
alicante vigilar add --type jobs-new --subject administrativo --every 6h --sink telegram
```

**Para que te llegue el aviso, además:**
1. Crea un bot de Telegram (con @BotFather) y averigua el ID de tu chat.
2. Guarda en tu equipo las variables `ALICANTE_WATCH_TELEGRAM_TOKEN` y `ALICANTE_WATCH_TELEGRAM_CHAT`. No me pegues sus valores aquí. En la sesión desde la que he mirado no están definidas.
3. Programa `alicante vigilar run` (con el Programador de tareas o cron), porque la vigilancia no se ejecuta sola. El equipo tiene que estar encendido cuando toque.

**Cómo está ahora:** en el listado aparece una convocatoria de Administrativo, la 2024/37 (grupo C1, estabilización, 1 plaza), en estado «listas definitivas». Como el aviso que te propongo es para convocatorias nuevas, no sirve para seguir los cambios de esa. Si te presentaste a ella, puedo proponerte otra vigilancia para seguirla.

Fuente: Ayuntamiento de Alicante, https://w3.alicante.es/rrhh/oposiciones/ (consultado el 23/12/2026 a las 10:44).

**¿Creo la vigilancia tal como está?**
