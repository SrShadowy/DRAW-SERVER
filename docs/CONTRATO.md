# Contrato entre o DRAW e o servidor

**Versão 1 — rascunho.** Pode mudar à vontade até o primeiro DRAW publicado com salas online. Depois
disso, valem as regras de [`03-sem-regressao.md`](../.agentes/regras/03-sem-regressao.md).

## Regras gerais

- Em produção, só `https://` e `wss://`.
- Mensagem de **texto** é JSON deste contrato. Mensagem **binária** é conteúdo do coop.
- Campo desconhecido é ignorado. Campo obrigatório ausente ou inválido é `bad_request`.
- Segredo e ID viajam na mensagem, nunca no endereço: endereço costuma parar em log.
- A primeira mensagem precisa chegar em até 10 segundos; depois disso a conexão cai sem aviso.
- O servidor manda um ping de WebSocket a cada 30 segundos e derruba quem não responde em 10. O Qt
  responde sozinho.
- Mensagem de texto tem no máximo 4 KiB; acima disso é `bad_request`. Binária, 64 KiB; acima disso as
  duas pontas fecham com `1009`, e nada daquela mensagem é entregue.
- Página aberta por `http://` não abre WebSocket num servidor em HTTPS: recebe `403`. O DRAW não manda
  `Origin`, então nada muda para ele.

## Despedida em texto

O intermediário do Render **engole o Close do servidor**: o cliente só vê a conexão cair uns 20 segundos
depois, com `1006`. Medido em 2027-01-02. Texto ele entrega na hora. Por isso, quem puser
`"goodbye": true` na primeira mensagem (`create`, `channel` ou `join`) recebe antes do Close:

```json
{"type": "goodbye", "code": 1001}
```

- `code` é o mesmo do Close. Quem recebe deve fechar na hora, sem esperar o servidor.
- Chega depois de todo o binário já repassado, e **pode vir grudado nele**: entregue o que falta ler
  antes de fechar.
- É o único texto possível depois do `ready`.
- Depois de um `error` não vem `goodbye`: o erro já é a despedida, e o cliente também deve fechar na hora.
- É opcional. Sem o pedido nada muda, e um servidor antigo ignora o campo.

## ID da sala

Oito caracteres de `23456789ABCDEFGHJKMNPQRSTUVWXYZ` (sem `0`, `1`, `I`, `L` e `O`), sorteados pelo
servidor. No fio vai sem traço: `KXPT7M2Q`. O DRAW mostra no convite como `KXPT-7M2Q` e aceita colar
com traço, espaço ou minúsculas.

O ID é o convite. Ele não aparece na lista da interface, só em "Copiar convite". O ID de uma sala
listada não é segredo, porque vai em `/hostings`; quem protege a sala é a senha.

## `GET /health`

Responde `200` e um texto curto, com menos de 1 KiB:

```
SERVER: Clube de ilustração
HEALTH: OK
```

Serve para a hospedagem e o DRAW saberem que está vivo. **Quem decide é o `200`**; o texto é para gente
ler e pode mudar sem trocar a versão. O nome vem de `DRAW_SERVER_NAME`; sem ela, é `draw_server`.

## `GET /status`

Totais do servidor em JSON: salas, pessoas, tráfego, CPU e memória. É para gente ler; o DRAW não depende
dele, e os campos podem mudar sem trocar a versão do contrato. O significado de cada um está no
[`README.md`](../README.md). Divide com o `/hostings` o limite de consultas.

## `GET /hostings`

As salas abertas e visíveis, da mais antiga para a mais nova.

```json
{
  "version": 1,
  "rooms": [
    {
      "id": "KXPT7M2Q",
      "name": "Desenho livre",
      "host": "Shadowy",
      "people": 3,
      "capacity": 8,
      "locked": false,
      "protocol": 15
    }
  ]
}
```

- `people` conta o anfitrião e os canais ligados, sem passar de `capacity`. Alguém errando a senha pode
  contar por instantes.
- Quem faz valer a `capacity` é o **anfitrião**, que sabe distinguir gente nova de quem caiu e está
  voltando. O servidor só tem um teto de canais por sala, maior que a lotação.
- `locked` diz se há senha.
- `protocol` é o `kProtocolVersion` do anfitrião. Se for outro, o DRAW mostra a sala apagada.
- Sala escondida **não** aparece, nem como contagem.
- A resposta leva `ETag`. O DRAW manda `If-None-Match` e recebe `304` se nada mudou.
- O DRAW só consulta com a janela aberta, a cada 30 segundos ou no botão Atualizar.

## `WS /host` — controle do anfitrião

**Criar:**

```json
{"type": "create", "version": 1, "name": "Desenho livre", "host": "Shadowy",
 "capacity": 8, "locked": false, "listed": true, "protocol": 15}
```

`name` tem até 64 bytes, `host` até 32 e `capacity` vai de 2 a 8, os mesmos limites do DRAW. Todos os
campos são obrigatórios.

O servidor limpa os dois nomes antes de mostrar: junta espaços e tira caracteres de controle,
invisíveis e os que invertem a direção do texto. Se não sobrar nada, é `bad_request`.

**Resposta:**

```json
{"type": "created", "id": "KXPT7M2Q", "owner_key": "..."}
```

**Voltar depois de uma queda:** a mesma mensagem `create`, com `id` e `owner_key`. O servidor devolve a
mesma sala. Se a conexão antiga ainda parecer viva, a nova toma o lugar dela, e a antiga fecha com `1008`.

**Alguém chegou** (servidor para anfitrião):

```json
{"type": "knock", "ticket": "...", "visitor": "9f2c61d0a4b7e835"}
```

`ticket` vale uma vez, por 10 segundos. `visitor` é o mesmo para a mesma internet na mesma sala, e
não revela o IP.

**Sinal de vida** (anfitrião para servidor), a cada 60 segundos:

```json
{"type": "alive"}
```

Existe porque o Render dorme após 15 minutos sem mensagem chegando, e um anfitrião sozinho na sala não
manda mais nada.

**Encerrar:** `{"type": "close"}`. O convite deixa de valer. Só o dono, com a `owner_key`, consegue abrir de
novo uma sala com o mesmo ID.

## `WS /channel` — canal do anfitrião

O anfitrião manda `{"type": "channel", "ticket": "..."}` e recebe `{"type": "ready"}`.

## `WS /join` — convidado

O convidado manda `{"type": "join", "version": 1, "id": "KXPT7M2Q"}`, espera o anfitrião e recebe
`{"type": "ready"}`.

## Depois do `ready`

- Só mensagens binárias, nos dois sentidos, sem alteração.
- Vale como um fio contínuo de bytes: **a divisão em mensagens não significa nada**. Um quadro do coop
  pode vir em vários pedaços, e um pedaço pode trazer mais de um quadro.
- Não mande dados antes do `ready`. O servidor não os lê até lá.
- Cada ponta manda algo pelo menos a cada 2 minutos, ou é dada como sumida. O ping do coop, a cada 5
  segundos, já cuida disso.
- Quem passa 30 segundos sem ler nada perde a conexão.
- Mensagem de texto aqui dentro fecha as duas pontas com `1008`.
- Quando uma ponta fecha, o servidor entrega o que ela já mandou e fecha a outra.
- Se o controle do anfitrião cair, os canais abertos continuam. Se a sala fechar, eles fecham.
- A entrada do coop (versão, senha, apelido) acontece aqui dentro, como em rede local.

## Recusa antes do WebSocket

Com conexões demais, a resposta é HTTP e o WebSocket nem chega a abrir: `429` se o excesso é daquela
internet, `503` se é do servidor inteiro. O DRAW trata como `rate_limited` e `server_full`. O
`/hostings` também responde `429` a quem consulta mais de 60 vezes por minuto. As duas respostas trazem
`Retry-After`, em segundos.

## Erros

Antes do `ready`, o servidor manda a mensagem abaixo e fecha:

```json
{"type": "error", "code": "room_not_found", "message": "Essa sala não existe ou já fechou."}
```

| Código | Quando | O que o DRAW faz |
|---|---|---|
| `bad_request` | mensagem inválida ou fora de hora | mostra falha e registra no log |
| `unsupported_version` | versão do contrato não atendida | pede para atualizar o programa |
| `room_not_found` | ID errado ou sala fechada | diz que o convite não vale mais |
| `room_full` | sem canal livre | diz que está cheia |
| `host_unavailable` | anfitrião caiu ou não respondeu | oferece tentar de novo |
| `owner_key_invalid` | chave não bate com o ID | cria uma sala nova |
| `ticket_invalid` | ingresso usado, vencido ou falso | descarta aquele canal |
| `room_removed` | o administrador removeu a sala | avisa e não reconecta |
| `rate_limited` | tentativas demais, ou salas demais da mesma internet | espera antes de repetir |
| `server_full` | limite total atingido | sugere tentar mais tarde |

Depois do `ready` não há mensagem de erro, só o fechamento. Os códigos de WebSocket usados são `1000`
(fim normal), `1001` (servidor reiniciando: vale reconectar), `1008` (recusado: não vale repetir na
hora) e `1009` (mensagem grande demais). Atrás do Render eles só chegam pela despedida em texto.
