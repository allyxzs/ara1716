# ARA 1716 — Yoga Flow Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1716 logo">

> A ribbon of breath from first pose to savasana.

## What it does

Plans yoga sequences by level (1–3), focus (strength, flexibility, balance or calm) and duration. Warm-up and cool-down are always included, main poses favour your focus and never repeat the same category back to back, holds are paced by breath (1 breath ≈ 8 seconds, with 10-second transitions filling the requested duration), and the page includes a 4s-in / 4s-out breath pacer orb.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, deterministic)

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

## Run it

```console
./bin/ara1716 serve        # http://127.0.0.1:17160
./bin/ara1716 plan exemplo/yoga.json
./bin/ara1716 grafico assets/grafico.svg
make check
```

Local only: the server binds to `127.0.0.1:17160`. No network calls, no telemetry, no dependencies — Go standard library only. The web UI is fully trilingual (EN/PT/ES selector, preference saved in your browser, English by default).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1716","porta":17160}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Tests

`make check` runs the test suite (including trilingual UI/README coverage), regenerates the chart and diffs it byte-for-byte, and runs the demo plus the main command on the bundled example.

## Privacy

Everything runs on your machine. Your data never leaves `127.0.0.1`; the only stored preference is the UI language in localStorage.

## Honest limits

Deterministic demo data is fictional. The pose library is a small built-in set with generic holds, not a personalised practice; total time shown is the sum of holds (transitions add the rest).

⚠️ This is a planning aid, not medical advice. Move gently, never force a pose, and stop if you feel pain or dizziness; if you are pregnant, injured or have a health condition, talk to a qualified professional first.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
