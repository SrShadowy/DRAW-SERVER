# draw_server

O ponto de encontro das salas online do [DRAW](https://github.com/SrShadowy/DRAW).

Quem cria uma sala e quem entra nela se conectam **para fora**, até este servidor, e ele liga as duas
pontas. Ninguém precisa de VPN nem de abrir porta no roteador.

O servidor faz quatro coisas:

- mostra a lista de salas abertas (`/hostings`);
- dá um ID a cada sala, que também é o convite;
- repassa os bytes entre o anfitrião e cada convidado;
- impõe limites, para uma pessoa não estragar o serviço das outras.

Ele não desenha, não guarda desenho e não sabe a senha de sala nenhuma.

**Estado:** o servidor funciona e foi testado com programas de teste. O DRAW ainda não sabe usá-lo, e ele
ainda não foi publicado. O andamento está em [`.agentes/ROADMAP.md`](.agentes/ROADMAP.md).

## Rodar no seu PC

Só precisa do Docker com o Compose. O Go fica dentro do contêiner. Rode tudo na pasta do projeto.

**1. Crie os segredos** (uma vez só; o comando apaga um `.env` que já exista):

```bash
printf 'DRAW_SERVER_SECRET=%s\nDRAW_SERVER_ADMIN_KEY=%s\n' "$(openssl rand -hex 32)" "$(openssl rand -hex 32)" > .env
```

Dá para pular este passo. Nesse caso os convites deixam de valer quando o servidor reinicia, e a rota do
administrador fica desligada.

**2. Suba o servidor:**

```bash
docker compose up -d --build server
```

**3. Veja se está vivo.** A resposta traz o nome do servidor e `HEALTH: OK`:

```bash
curl http://localhost:10000/health
```

A lista de salas fica em <http://localhost:10000/hostings>. Sem ninguém, ela é
`{"version":1,"rooms":[]}`.

Como o servidor está fica em <http://localhost:10000/status>.

A página inicial, que apresenta o serviço e ensina a rodar e hospedar, fica em
<http://localhost:10000/>. No navegador, `/status` e `/hostings` mostram páginas com os dados ao
vivo; para o JSON cru no terminal, use `curl http://localhost:10000/status` ou
`curl http://localhost:10000/hostings` (ou `?format=json` para forçar no navegador).

A porta abre só para o próprio PC. O contêiner usa os limites do Render grátis: 0,1 CPU e 512 MB.

## No dia a dia

| Para... | Comando |
|---|---|
| Ver o log | `docker compose logs -f server` |
| Aplicar uma mudança no código ou no `.env` | `docker compose up -d --build server` |
| Parar | `docker compose down` |

## Ver como o servidor está

```bash
curl http://localhost:10000/status
```

| Campo | O que diz |
|---|---|
| `uptime_seconds` | há quanto tempo está no ar |
| `rooms` | salas abertas, visíveis, escondidas e esperando o anfitrião voltar |
| `people_online` | anfitriões e convidados conectados agora |
| `connections` | WebSockets abertos; cada convidado usa dois, o dele e o do anfitrião |
| `refused` | conexões, consultas e pedidos recusados |
| `traffic.relayed_mb` | desenho repassado entre as pessoas |
| `cpu` | porcentagem de um núcleo: nos últimos 10 s, em média e o limite |
| `memory` | MB agora, no pico e o limite |

- Tudo conta **desde que o servidor subiu**, e reiniciar zera. O consumo do mês está no painel do Render.
- O tráfego cobrado é um pouco maior que `relayed_mb`, que não inclui a lista nem o custo do protocolo.
- Um limite que a hospedagem não informa some da resposta.
- A página é **aberta a qualquer um**. Ela mostra só totais: nenhum ID, nome ou IP.

## Configuração

Vai no `.env`, que nunca entra no git. O modelo comentado é o [`.env.example`](.env.example).

| Variável | Para que serve | Sem ela |
|---|---|---|
| `DRAW_SERVER_NAME` | dar um nome ao servidor, mostrado no `/health` (até 64 bytes) | `draw_server` |
| `DRAW_SERVER_SECRET` | manter os convites valendo depois de um reinício | sorteia um a cada vez que sobe |
| `DRAW_SERVER_ADMIN_KEY` | poder tirar uma sala do ar | a rota não existe |
| `DRAW_SERVER_IP_HEADER` | dizer em que cabeçalho o intermediário escreve o IP real | usa o IP da conexão |
| `PORT` | mudar a porta (a hospedagem define sozinha) | 10000 |

- Os dois segredos precisam de pelo menos 32 caracteres. Com menos, o servidor não sobe e diz por quê.
- Trocar o `DRAW_SERVER_SECRET` invalida os convites das salas abertas.
- Use `DRAW_SERVER_IP_HEADER` **só** atrás de um intermediário. Numa conexão direta, qualquer um
  inventaria o próprio IP e escaparia dos limites.
- O `compose.yaml` usa sempre a porta 10000.

## Tirar uma sala do ar

O ID de uma sala listada aparece em `/hostings`; o de uma escondida é o próprio convite, sem o traço.
Troque `KXPT7M2Q` pelo ID:

```bash
curl http://localhost:10000/admin/remove -H "Authorization: Bearer $(grep ADMIN_KEY .env | cut -d= -f2)" -d '{"id":"KXPT7M2Q"}'
```

Todos são desconectados, e o dono não consegue trazer aquela sala de volta. Ele ainda pode criar outra.

## Mexer no código

O código fica em `src/`, a única pasta que o contêiner `dev` enxerga. O `Dockerfile` fica na raiz e só
copia o que está em `src/`. Antes, leia o [`AGENTS.md`](AGENTS.md).

Testes:

```bash
docker compose run --rm dev go test -race ./...
```

Formatação e conferência, que não devem escrever nada:

```bash
docker compose run --rm dev sh -c 'gofmt -l . && go vet ./...'
```

Corrigir a formatação:

```bash
docker compose run --rm dev gofmt -w .
```

Se o seu usuário não for o 1000 (veja com `id -u`), ponha `DEV_UID` e `DEV_GID` no `.env`, para os
arquivos criados pelo contêiner continuarem seus.

## Publicar no Render

**Ainda não foi testado**; é a etapa S7 do roadmap. A ideia é um Web Service com Docker, com a pasta
raiz vazia e o `Dockerfile` da raiz do repositório, na região Virgínia e com `/health` como verificação.
Lá também vão as variáveis acima.
Antes, leia [`docs/HOSPEDAGEM.md`](docs/HOSPEDAGEM.md): com cartão cadastrado, passar do limite **gera
cobrança**.

## Documentos

| Quero saber | Leia |
|---|---|
| Como as peças se encaixam | [`docs/ARQUITETURA.md`](docs/ARQUITETURA.md) |
| O que o DRAW e o servidor dizem um ao outro | [`docs/CONTRATO.md`](docs/CONTRATO.md) |
| Os limites de onde ele vai rodar | [`docs/HOSPEDAGEM.md`](docs/HOSPEDAGEM.md) |
| O que falta fazer | [`.agentes/ROADMAP.md`](.agentes/ROADMAP.md) |
| Como se trabalha neste código | [`AGENTS.md`](AGENTS.md) |
