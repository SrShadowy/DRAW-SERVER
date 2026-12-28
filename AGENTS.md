# AGENTS.md — draw_server

Porta de entrada para quem for mexer aqui, pessoa ou agente. Mesma filosofia do DRAW, no tamanho de
um servidor pequeno.

| Camada | Arquivo | Responde |
|---|---|---|
| **Regras** | [`.agentes/regras/`](.agentes/regras/) | como se trabalha neste código |
| **Arquitetura** | [`docs/ARQUITETURA.md`](docs/ARQUITETURA.md) | que peças existem e quem fala com quem |
| **Contrato** | [`docs/CONTRATO.md`](docs/CONTRATO.md) | o que passa pelo fio entre o DRAW e o servidor |
| **Hospedagem** | [`docs/HOSPEDAGEM.md`](docs/HOSPEDAGEM.md) | o que o Render limita e como lidamos |
| **Execução** | [`.agentes/ROADMAP.md`](.agentes/ROADMAP.md) | o que já funciona e o que falta |

Em conflito: o contrato define *o quê*, a arquitetura define *como*, o roadmap define *quando*.

## Ficha

- **O que é**: lista de salas e repasse de bytes para o coop do DRAW.
- **Stack**: Go, biblioteca padrão e uma dependência (`github.com/coder/websocket`), em Docker.
- **Na máquina**: só o Docker. O Go vive no contêiner e não precisa ser instalado.
- **Onde fica**: o código, em `src/`; documentos, `Dockerfile` e `compose.yaml`, na raiz.
- **Rodar**: `docker compose up --build server` (em `http://localhost:10000`)
- **Testar**: `docker compose run --rm dev go test -race ./...`
- **Conferir**: `docker compose run --rm dev sh -c 'gofmt -l . && go vet ./...'` (sem saída)
- **Hospedagem prevista**: Render grátis, na Virgínia (0,1 CPU, 512 MB, 100 GB de saída por mês).
  Pode reiniciar a qualquer momento e não tem disco nem terminal.
- **Projeto irmão**: DRAW, em `../draw_public`. O protocolo do coop está em
  `Program/src/net/coop_protocol.hpp`.

## Invioláveis

1. **O servidor não interpreta o que repassa.** Os bytes do coop entram e saem iguais.
2. **A senha nunca chega aqui.** O servidor só sabe se a sala tem uma.
3. **Nada de desenho em disco nem em log.** Sala existe só na memória.
4. **Sala escondida não aparece em lugar nenhum**: nem em `/hostings`, nem em erro, nem em log.
5. **O IP de um participante nunca é passado a outro.**
6. **Toda fila tem teto, e toda espera tem prazo.** Quem recebe devagar segura quem envia; a memória
   não cresce no lugar.
7. **Tudo o que vem da rede é suspeito** até ser conferido: tamanho, formato e quantidade.
8. **O contrato só muda de propósito.** Mudou `docs/CONTRATO.md`, muda a versão ou prova-se que o
   DRAW antigo continua funcionando.
9. **Dependência nova só com motivo escrito.** A resposta padrão é a biblioteca de Go.
10. **Número com significado tem nome**, no arquivo do próprio assunto.

## Regras

| Arquivo | Leia quando |
|---|---|
| [`01-filosofia.md`](.agentes/regras/01-filosofia.md) | no começo de qualquer tarefa |
| [`02-codigo.md`](.agentes/regras/02-codigo.md) | for escrever código |
| [`03-sem-regressao.md`](.agentes/regras/03-sem-regressao.md) | for mudar algo que já funciona |
| [`04-seguranca.md`](.agentes/regras/04-seguranca.md) | mexer com rede, segredo, limite ou git |

## Ao terminar uma tarefa

Diga em poucas linhas: o que mudou, o que foi rodado e o resultado, o que **não** foi verificado e
qual limite ficou. Atualize o roadmap no mesmo passo, inclusive a parte "Como funciona hoje".
