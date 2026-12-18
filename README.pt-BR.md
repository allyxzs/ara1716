# ARA 1716 — Yoga Flow Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1716 logo">

> Uma fita de respiração da primeira postura ao savasana.

## O que faz

Planeja sequências de yoga por nível (1–3), foco (força, flexibilidade, equilíbrio ou calma) e duração. Aquecimento e relaxamento final sempre entram, as posturas principais favorecem seu foco e nunca repetem a mesma categoria em seguida, as permanências são ritmadas pela respiração (1 respiração ≈ 8 segundos, com transições de 10 segundos completando a duração pedida), e a página traz um orbe de ritmo respiratório 4s inspira / 4s expira.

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

## Como rodar

```console
./bin/ara1716 serve        # http://127.0.0.1:17160
./bin/ara1716 plan exemplo/yoga.json
./bin/ara1716 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17160`. Sem rede, sem telemetria, sem dependências — só a biblioteca padrão do Go. A interface web é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês por padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1716","porta":17160}` · `GET /api/demo` · `POST /api/plan` with the example JSON.

## Testes

`make check` roda a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Os dados da demo determinística são fictícios. A biblioteca de posturas é um conjunto pequeno embutido com permanências genéricas, não uma prática personalizada; o tempo total exibido é a soma das permanências (as transições completam o restante).

⚠️ Isto é uma ajuda de planejamento, não orientação médica. Mova-se com suavidade, nunca force uma postura e pare se sentir dor ou tontura; se estiver grávida, lesionado(a) ou tiver alguma condição de saúde, fale antes com um profissional qualificado.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
