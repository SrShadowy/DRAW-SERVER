# ROADMAP

> Este arquivo conta duas coisas: **como o servidor funciona hoje** e **o que falta**. As duas se
> atualizam juntas, no fim de cada etapa. Tamanho: **P** pequeno, **M** médio, **G** grande.

## Como funciona hoje

O servidor sobe em Docker, e já faz o caminho inteiro: criar sala, listar, entrar pelo convite e repassar os
bytes. Só programas de teste usam isso; o DRAW ainda não sabe conversar com o servidor.

Os limites contra abuso estão ligados. Para ir à internet falta conferir, no Render, em que cabeçalho vem
o IP real: até lá, todos pareceriam a mesma pessoa e dividiriam os mesmos limites.

| Quero... | Hoje |
|---|---|
| Subir o servidor | `docker compose up --build server` |
| Ver se está vivo, e o nome dele | `http://localhost:10000/health`; o nome vem de `DRAW_SERVER_NAME` |
| Ver a página inicial | `http://localhost:10000/` (apresenta o serviço e ensina a hospedar) |
| Ver a lista de salas | `http://localhost:10000/hostings` no navegador, ou JSON cru no terminal |
| Ver como o servidor está | `http://localhost:10000/status` no navegador, ou JSON cru no terminal |
| Criar uma sala | pelo contrato, em `WS /host`; se o servidor reiniciar, ela volta com o mesmo ID |
| Entrar por convite | pelo contrato, em `WS /join`; o anfitrião abre um `WS /channel` para cada um |
| Tirar uma sala do ar | `POST /admin/remove`, com a chave do administrador |
| Usar pelo DRAW | não existe; o DRAW só fala TCP direto |

*Ao fechar uma etapa, reescreva esta parte no presente, sem contar o passado.*

## Como vai funcionar

1. A pessoa abre "Salas online" no DRAW e vê nome da sala, anfitrião, lotação e cadeado.
2. Clica em Entrar, ou cola um convite. Se houver senha, o DRAW pede.
3. Quem cria escolhe nome, senha opcional e se aparece na lista. Depois usa "Copiar convite".
4. Ninguém abre porta, instala VPN ou vê o IP do outro.

| | Sem senha | Com senha |
|---|---|---|
| **Na lista** | qualquer um entra | todos veem, entra quem tem a senha |
| **Escondida** | entra quem tem o convite | precisa do convite e da senha |

## Etapas

Uma de cada vez. A etapa só fecha quando o "pronto quando" foi conferido.

### S0 — Preparar (P)
- [x] Regras, arquitetura, contrato e roadmap
- [x] Docker e Compose instalados na máquina do dono
- [ ] Criar o repositório git

### S1 — Servidor de pé (P) — fechada em 2026-12-28
- [x] `Dockerfile` em dois estágios, `.dockerignore` e `compose.yaml` com `server` e `dev`
- [x] `main.go` e `config.go`: porta, segredo, desligamento com calma
- [x] `GET /health`
- [x] Confirmar que a biblioteca de WebSocket aceita cliente sem cabeçalho `Origin`, como o DRAW

**Pronto quando:** `docker compose up --build server` responde `ok`, `docker compose stop` encerra limpo
e sem esperar o prazo, o programa roda como usuário comum, e `go vet` e os testes passam.

### S2 — Salas e lista (M) — fechada em 2026-12-28
- [x] ID sorteado, chave de dono e conferência de nomes
- [x] `WS /host`: criar, voltar com a chave, sinal de vida e encerrar
- [x] `GET /hostings` com `ETag`

**Pronto quando:** um cliente de teste cria sala e ela aparece; a escondida não aparece; o anfitrião cai
e volta com o mesmo ID, inclusive depois de reiniciar o servidor.

### S3 — Repasse (M) — fechada em 2026-12-28
- [x] `people` contando os canais, e não só o anfitrião
- [x] `WS /join`, aviso ao anfitrião, ingresso e `WS /channel`
- [x] Cópia nos dois sentidos, sem fila crescente
- [x] Fechar uma ponta fecha a outra; nenhuma goroutine sobra

**Pronto quando:** 20 MB aleatórios passam nos dois sentidos e chegam iguais; com um convidado parado, a
memória não cresce e os outros seguem normais.

### S4 — Limites (M) — fechada em 2026-12-28
- [x] Limites por IP e totais da tabela da arquitetura
- [x] IP real só atrás de intermediário declarado
- [x] Em IPv6, contar a rede da casa (`/64`), e não cada endereço
- [x] Resposta igual para sala inexistente e convite errado
- [x] Remover sala pela chave do administrador
- [x] Log suficiente para entender um problema sem terminal: salas, conexões e tráfego, de tempos em tempos

**Pronto quando:** cada limite tem um teste que o estoura, e estourar um não derruba quem já estava
dentro.

### S5 — DRAW conectado (G, no repositório do DRAW)
- [ ] Transporte separado em TCP e WebSocket, com o TCP igual a hoje
- [ ] Anfitrião e convidado usando este contrato
- [ ] Erro de senha contado por `visitor`, e não por IP
- [ ] Qt WebSockets nos pacotes de Linux e Windows
- [ ] Pedir a despedida em texto (`goodbye`) e fechar na hora ao receber ela ou um `error`
- [ ] Medir no próprio PC: atraso, tráfego por pessoa, e se o cursor fica preso atrás dos ladrilhos

**Pronto quando:** dois DRAW desenham juntos por um servidor local, com e sem senha, com queda e volta.
Os números medidos entram na arquitetura e definem o teto de tráfego por sala.

### S6 — Janela "Salas online" (M, no repositório do DRAW)
- [ ] Lista com nome, anfitrião, lotação, cadeado e versão diferente apagada
- [ ] Criar sala, "Copiar convite" e "Tenho um convite"
- [ ] Avisos: sem senha o servidor poderia ver o desenho; escondida sem senha depende só do convite
- [ ] "Acordando o servidor...", que pode levar 1 minuto

**Pronto quando:** alguém que nunca viu a ideia cria uma sala e outra pessoa entra, sem explicação.

### S7 — No ar, entre amigos (M)
- [ ] Reler os limites do Render em [`HOSPEDAGEM.md`](../docs/HOSPEDAGEM.md)
- [ ] Publicar a imagem no Render, na Virgínia, **sem cartão cadastrado**: passar do limite suspende, não cobra
- [ ] Configurar `DRAW_SERVER_SECRET`, `DRAW_SERVER_ADMIN_KEY` e `DRAW_SERVER_IP_HEADER`
- [ ] Conferir lá: cabeçalho do IP real, tentando também falsificá-lo, sono de 15 minutos, aviso de desligamento
- [ ] Repetir lá o teste de fechamento, com `goodbye`, depois de publicar
- [ ] Medir CPU, memória e atraso com 0,1 CPU
- [ ] Sessão de pelo menos 1 hora entre internets diferentes

**Pronto quando:** a sessão termina sem queda causada pelo servidor e os limites têm valor medido.

### S8 — Abrir ao público (M)
- [ ] No DRAW: expulsar e banir, além do "só assistindo", que já existe
- [ ] Denunciar sala e filtro de nomes
- [ ] Bloquear quem teve sala removida, para não criar outra em seguida
- [ ] Regras de uso e aviso de privacidade curtos

**Pronto quando:** o dono consegue tirar do ar uma sala ruim em menos de um minuto.

### Depois
- [ ] Sala oficial 24 horas: um DRAW sem janela, ligado aqui como qualquer anfitrião (G, no DRAW)
- [ ] Galeria das folhas da sala oficial
- [ ] Enviar uma vez e o servidor distribuir, se a internet do anfitrião for o gargalo

## Decisões em aberto

| Pergunta | Quando decidir | Sugestão |
|---|---|---|
| Qual licença? | antes de publicar o repositório | GPL-3.0, como o DRAW |
| Repositório público? | na S7 | sim; nenhum segredo fica no código |
| E se o Render não der conta? | depois da S7 | VPS pequena no Brasil, com a mesma imagem |
