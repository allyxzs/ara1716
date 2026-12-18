# ARA 1716 — Yoga Flow Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1716 logo">

> Una cinta de respiración de la primera postura a savasana.

## Qué hace

Planifica secuencias de yoga por nivel (1–3), enfoque (fuerza, flexibilidad, equilibrio o calma) y duración. El calentamiento y la relajación final siempre entran, las posturas principales favorecen tu enfoque y nunca repiten la misma categoría seguida, las permanencias siguen el ritmo de la respiración (1 respiración ≈ 8 segundos, con transiciones de 10 segundos que completan la duración pedida), y la página incluye un orbe de ritmo respiratorio 4s inhala / 4s exhala.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

```console
$ ./bin/ara1716 demo
yoga flow | level 2 | focus balance | total 26:00 | 28 poses | 187 breaths | intensity 4.7/10
 1. easy_breath        breath    hold 1:00
 2. cat_cow            mobility  hold 1:00
 3. tree               balance   hold 0:50
 4. bridge             backbend  hold 0:50
 5. eagle              balance   hold 0:50
 6. cobra              backbend  hold 0:50
 7. half_moon          balance   hold 0:50
 8. locust             backbend  hold 0:50
 9. plank              core      hold 0:50
10. seated_forward     forward   hold 0:50
11. side_plank         core      hold 0:50
12. standing_forward   forward   hold 0:50
13. boat               core      hold 0:50
14. pigeon             hip       hold 0:50
15. mountain           standing  hold 0:50
16. lizard             hip       hold 0:50
17. warrior2           standing  hold 0:50
18. happy_baby         hip       hold 0:50
19. chair              standing  hold 0:50
20. legs_up_wall       hip       hold 0:50
21. triangle           standing  hold 0:50
22. thread_needle      twist     hold 0:50
23. tree               balance   hold 0:50
24. revolved_chair     twist     hold 0:50
25. eagle              balance   hold 0:50
26. bridge             backbend  hold 0:50
27. supine_twist       twist     hold 1:00
28. savasana           rest      hold 3:00
```

## Cómo ejecutarlo

```console
./bin/ara1716 serve        # http://127.0.0.1:17160
./bin/ara1716 plan exemplo/yoga.json
./bin/ara1716 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17160`. Sin red, sin telemetría, sin dependencias — solo la biblioteca estándar de Go. La interfaz web es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1716","porta":17160}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la cobertura trilingüe de UI/READMEs), regenera el gráfico y lo compara byte a byte, y corre la demo y el comando principal en el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Los datos de la demo determinística son ficticios. La biblioteca de posturas es un conjunto pequeño integrado con permanencias genéricas, no una práctica personalizada; el tiempo total mostrado es la suma de permanencias (las transiciones completan el resto).

⚠️ Esto es una ayuda de planificación, no consejo médico. Muévete con suavidad, nunca fuerces una postura y detente si sientes dolor o mareo; si estás embarazada, lesionado/a o tienes alguna condición de salud, habla antes con un profesional cualificado.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
