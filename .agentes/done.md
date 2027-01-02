# Concluído

Uma entrada por etapa fechada: o que ficou pronto, os números medidos e o que ficou de fora.

## S1 — Servidor de pé (2026-12-28)

O servidor lê a configuração, atende `/health` e desliga com calma. Go 1.27.5 e `coder/websocket`
v1.8.17.

**Medido no contêiner, com 0,1 CPU e 512 MB, no PC do dono:**

| | |
|---|---|
| Tamanho da imagem | 9,7 MB |
| Memória parado | 4,9 MB |
| Tempo do `docker compose stop` | 0,4 s, código de saída 0 |

**Conferido:** roda como usuário 65532, com disco em somente leitura; porta inválida e segredo curto
impedem de subir, e o segredo não aparece no erro. A biblioteca de WebSocket aceita cliente sem
`Origin` e recusa página de outro site.

**De fora:** a dependência de WebSocket só é usada em teste até a S2. Nada foi testado no Render.

## S2 — Salas e lista (2026-12-28)

O anfitrião cria a sala por `WS /host`, ganha ID e chave de dono, e aparece em `/hostings`.

**Medido no contêiner, com 0,1 CPU e 512 MB, no PC do dono, com 50 salas abertas:**

| | |
|---|---|
| Memória | 5,3 MB |
| Tamanho da lista | 4,9 KB |
| Reinício do servidor | 50 de 50 avisadas (`1001`) e de volta com o mesmo ID |

**Conferido em teste:** sala escondida fora da lista; chave de outra sala ou de outro servidor recusada;
anfitrião que some sem se despedir sai da lista; conexão nova toma o lugar da antiga; `304` quando nada
mudou. A suíte passou 15 vezes seguidas com `-race`.

**De fora:** nenhum limite por IP ou total ainda (S4). `people` é sempre 1 até a S3. As 50 salas estavam
paradas: isto não mede desenho passando.

## S3 — Repasse (2026-12-28)

O convidado entra por `WS /join`, o anfitrião abre um `WS /channel` com o ingresso, e os bytes passam
nos dois sentidos sem fila crescente.

**Medido no contêiner, com 0,1 CPU e 512 MB, no PC do dono, uma sala com 7 convidados:**

| Cenário | Atraso somado pelo servidor | CPU | Memória |
|---|---|---|---|
| Cursor: 100 B, 30 vezes por segundo, cada um | 0,1 ms (pior: 0,4) | 0,4 a 0,6% | 6 a 9 MB |
| Desenho suposto: 0,5 Mbit/s para cada um | 0,1 ms (pior: 0,6) | 0,4 a 0,9% | 9 MB |
| No limite: 1 GB o mais rápido possível | não medido | tudo o que havia | 34 MB de pico |

No limite passaram cerca de 1.900 Mbit/s. A CPU é a deste PC, sem internet nem o intermediário do
Render no meio; lá será menos. A porcentagem de CPU é de um núcleo; o teto é 10%.

**Conferido em teste:** 20 MB aleatórios chegam iguais nos dois sentidos ao mesmo tempo; convidado parado
segura só o próprio canal; os últimos bytes chegam antes da despedida; ingresso vale uma vez; nenhuma
goroutine sobra. A suíte passou 12 vezes seguidas com `-race`.

**Conclusão:** o gargalo será o tráfego de 100 GB por mês, e não a CPU nem a memória.

**De fora:** o tráfego real do DRAW ainda é um palpite (S5). Se o anfitrião parar de ler, o convidado que
saiu ainda conta na lista por até 5 segundos.

## S4 — Limites (2026-12-28)

Limites por casa e totais, IP real atrás de intermediário, remoção de sala e resumo no log.

**Ataque de propósito ao contêiner, com 0,1 CPU e 512 MB, no PC do dono:**

| Ataque | Resultado |
|---|---|
| 25 salas do mesmo IP | 3 criadas, 22 recusadas |
| 100 salas de 100 IPs | parou no total de 50 |
| 25 chutes de convite | 10 respondidos, 15 bloqueados |
| 500 consultas à lista | 60 respondidas, 440 com `429` |
| 2.000 conexões mudas ao mesmo tempo | parou no total de 500; vagas de volta em 11 s |

Durante tudo isso, uma sala normal continuou trocando dados em menos de 1 ms. Pico de 46 MB. Nenhum IP nem
convite apareceu no log.

**Conferido em teste:** cada limite tem um teste que o estoura, e nenhum derruba quem já estava dentro.

**De fora:**
- Os limites por IP só protegem de verdade depois de conferir o cabeçalho do Render (S7).
- Muitos IPs juntos ainda conseguem ocupar as 50 salas ou as 500 conexões. O serviço fica cheio, mas não
  cai.
- Não há teto de tráfego por sala, que depende dos números da S5.

## `/status` (2026-12-28)

Totais do servidor numa página aberta: salas, pessoas, tráfego, CPU e memória. Pedido fora das etapas.

**Medido no contêiner, com 0,1 CPU e 512 MB,** uma sala trocando dados e outra parada:

| | `/status` | Medido por fora |
|---|---|---|
| CPU | 0,21% | 0,20% (kernel) |
| Memória | 10,88 MB | 10,88 MB (kernel) |
| Tráfego | 22 MB | 22 MB enviados |

**De fora:** o total do mês. O servidor não guarda nada em disco, então reiniciar zera a conta.

## Problemas achados no Render (2027-01-02)

O mesmo roteiro, com um cliente que mostra os quadros crus, rodou no contêiner e no Render.

| Relato | O que era | O que foi feito |
|---|---|---|
| Close não chega, `1006` após 20 s | o servidor manda; **o intermediário do Render engole** | despedida em texto para quem pede `goodbye` |
| 65.537 bytes passavam | a biblioteca lê um byte além do teto, e repassávamos aos pedaços | teto exato, nada entregue pela metade, `1009` |
| Texto acima de 4 KiB sem explicação | a biblioteca fechava antes de nós | `bad_request` |
| Cabeçalhos de segurança | faltavam | HSTS, `nosniff` e proibição de embutir, em toda resposta |
| `Origin: http://` aceito em HTTPS | a biblioteca só compara o endereço | `403` |
| `listed` contava sala sem anfitrião | contava toda sala não escondida | conta só o que a lista mostra |
| `429` sem `Retry-After` | faltava | incluído |

**Não mudou, de propósito:** sala com mais canais que a lotação (quem recusa é o anfitrião); o dono reabrir
a sala dele; sala sem anfitrião contar na cota por 2 minutos (senão criar e cair renderia salas sem fim).
**Fora do alcance:** `x-render-origin-server`, que o Render acrescenta.
