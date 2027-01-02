# Arquitetura

Descreve o servidor que vamos construir. O que já existe de verdade está em "Como funciona hoje", no
[`ROADMAP.md`](../.agentes/ROADMAP.md).

## A ideia

```text
                 controle: "alguém bateu na porta"
Anfitrião ═══════════════════════════════► servidor
Anfitrião ─────────── canal da Ana ──────► servidor ◄────── Ana
Anfitrião ─────────── canal do Leo ──────► servidor ◄────── Leo
```

O anfitrião mantém uma conexão de **controle**. Quando alguém chega, o servidor avisa por ela, e o
anfitrião abre um **canal** só para aquela pessoa. O servidor cola as duas pontas e copia os bytes nos
dois sentidos.

**Por que um canal por convidado, e não um só para todos:**

- o DRAW já trabalha com uma conexão por convidado, então o coop dele não muda;
- internet lenta de um não atrasa os outros;
- cada par mantém a própria cifra, e o servidor continua sem ler nada.

O preço é o anfitrião enviar uma cópia para cada convidado, como já faz hoje.

## Caminho de quem entra

1. O DRAW lê `/hostings`, ou a pessoa cola um convite.
2. O convidado abre `/join` e manda o ID.
3. O servidor cria um ingresso de uso único e avisa o anfitrião.
4. O anfitrião abre `/channel` com esse ingresso.
5. O servidor responde "pronto" aos dois. Daí em diante é só repasse.
6. A senha, se houver, é provada entre os dois DRAW, por dentro do canal.

Se o anfitrião não abrir o canal no prazo, o convidado recebe um erro e o ingresso deixa de valer.

## Peças

```text
draw_server/
  Dockerfile         compila num estágio e publica só o programa
  .dockerignore      deixa entrar no build só o código de src/
  compose.yaml       server (o programa) e dev (ferramentas do Go), só para uso local
  src/               tudo o que vira programa; é a pasta montada no contêiner dev
    main.go          liga as peças e desliga com calma
    config.go        variáveis de ambiente
    internal/
      wire/          mensagens do contrato e a conferência delas
      room/          salas: ID, chave de dono, lista, vida e morte
      relay/         cola dois canais e copia bytes
      limit/         limites por IP e totais
      usage/         CPU e memória do próprio servidor
      web/           rotas HTTP e WebSocket; junta as peças acima
```

Dependências num sentido só: `web` conhece todos; `room`, `relay`, `limit` e `usage` não se conhecem nem
conhecem HTTP. Pasta só nasce quando tiver código dentro.

## Decisões

### Docker em todo lugar
A mesma imagem roda no PC, no Render ou numa VPS, e trocar de hospedagem não mexe no programa. São dois
serviços no `compose.yaml`:

- **server**: a imagem final, com os limites do Render (0,1 CPU e 512 MB), para o aperto aparecer aqui
  antes de aparecer lá;
- **dev**: a imagem oficial do Go com `src/` montada, para testes e formatação. Não tem o limite de
  CPU, senão compilar levaria minutos.

O limite de CPU imita a quantidade, não a máquina do Render. Medida que vale é a da S7.

### Só memória, sem banco
Sala é passageira. Se o servidor reiniciar, os anfitriões reconectam e as salas voltam (abaixo).
Banco traria custo, segredo e manutenção para guardar algo que vive horas.

### O convite sobrevive a um reinício
O Render pode reiniciar o serviço quando quiser. Se o ID mudasse, todo convite enviado morreria.

A chave de dono é calculada, não guardada: `HMAC-SHA256(segredo do servidor, finalidade e versão + ID)`. O
anfitrião volta com o ID e a chave; o servidor refaz a conta, vê que bate e recria a mesma sala, mesmo
sem se lembrar dela. Vale enquanto o segredo do servidor for o mesmo.

Dois efeitos disso: só o dono consegue reabrir uma sala fechada com o mesmo ID, e a lista de salas
removidas pelo administrador vive na memória, então um reinício a esquece.

### O anfitrião reconhece a pessoa sem ver o IP
Quem chega vem com um `visitor`: um código calculado do IP com o segredo do servidor, diferente em
cada sala. Serve para o DRAW contar erros de senha e banir por pessoa, e não por servidor. Quem divide
a mesma internet divide também o código.

### Repasse sem fila
Cada sentido lê um pedaço, escreve e só então lê o próximo. Se quem recebe está lento, a leitura para
e o próprio TCP segura quem envia. A memória por canal é fixa: 64 KiB em cada sentido, o tamanho da maior
mensagem. Ela é lida inteira antes de sair, para uma grande demais não chegar pela metade.

O cursor do DRAW passa na frente dos ladrilhos dentro do programa, mas não dentro dos buffers de rede
do caminho. O efeito disso na prática será medido na S5.

### Sem compressão no WebSocket
Dado cifrado não encolhe. Só gastaria CPU, que é o que menos temos.

### Uma instância só
Canal e anfitrião precisam cair na mesma máquina. Mais de uma instância exigiria coordenar as duas, e
isso só entra em pauta se uma não der conta.

### Go e `coder/websocket`
Muitas conexões paradas esperando bytes é o caso comum do Go, e o resultado é um arquivo único. A
biblioteca não traz outras dependências, usa `context` e tem a compressão desligada por padrão.

### O IP real vem de um cabeçalho configurado
Atrás do Render, a conexão chega com o endereço dele. `DRAW_SERVER_IP_HEADER` diz em que cabeçalho está
o verdadeiro. Se for uma lista, vale o **último** item, que foi o intermediário mais próximo quem
escreveu; os outros o cliente pode inventar. Sem a variável, nenhum cabeçalho é lido.

### Tirar uma sala do ar
`POST /admin/remove`, com `Authorization: Bearer <DRAW_SERVER_ADMIN_KEY>` e `{"id": "KXPT7M2Q"}`. A rota
só existe se a chave estiver configurada. O dono não traz a mesma sala de volta, mas **pode criar
outra**: bloquear a pessoa é assunto da S8.

### O log no lugar do terminal
A cada 5 minutos, se houve movimento, sai uma linha com salas, conexões, recusas e MB repassados. Recusa
não gera linha própria, senão um ataque encheria o log.

### O `/status` é aberto
Decisão do dono. Ele mostra só totais, mas isso inclui quantas salas escondidas existem e quanto do limite
de CPU está em uso, o que ajuda quem quiser atacar. Se incomodar, o caminho é pedir a chave do
administrador.

## Vida de uma sala

| Estado | Entra quando | O que acontece |
|---|---|---|
| **Aberta** | o anfitrião cria | aparece na lista, se for visível |
| **Sem anfitrião** | o controle cai | some da lista, não aceita gente nova; os canais vivos continuam |
| **Fechada** | o anfitrião encerra, passam 2 minutos sem ele, ou o administrador remove | canais encerrados, ID esquecido |

O convidado do DRAW espera até 60 segundos por uma retomada (`kResumeWindowMs`). Os 2 minutos daqui
são para o **convite** continuar valendo, não para segurar os participantes.

## Limites iniciais

São **palpites de partida**, para um serviço de 0,1 CPU e 512 MB. Serão revistos com medição.

| Limite | Valor |
|---|---|
| Salas abertas, total | 50 |
| Salas abertas por IP | 3 |
| Conexões, total | 500 |
| Conexões por IP | 30 (três salas cheias usam 24) |
| Canais por sala | 12 (7 convidados e folga para quem está voltando) |
| Convites e chaves errados por IP | 10 por minuto |
| Pedidos de entrada por IP | 30 por minuto |
| Consultas à lista por IP | 60 por minuto |
| Tamanho de uma mensagem do repasse | 64 KiB |
| Prazo da primeira mensagem | 10 s |
| Prazo para o anfitrião abrir o canal | 10 s |
| Prazo de escrita parada | 30 s |
| Silêncio de uma ponta no repasse | 2 min |

"Por IP" quer dizer por casa: em IPv6 conta a rede `/64`, e não cada endereço. A janela de um minuto é
a mesma para todos, então quem age bem na virada consegue até o dobro.

O dono que volta para uma sala ainda aberta não esbarra em limite de salas. Depois de um reinício do
servidor, a sala é recriada e conta como nova.

O que a hospedagem impõe está em [`HOSPEDAGEM.md`](HOSPEDAGEM.md).

**Tráfego:** o plano grátis tem 100 GB de saída por mês, somando todas as salas. O teto por sala será
escolhido depois de medir quanto uma sala de verdade consome (S5).

## O que o servidor consegue ver

| | Sala com senha | Sala sem senha |
|---|---|---|
| Nome da sala, apelido do anfitrião, quantas pessoas | sim | sim |
| IP de quem conecta e volume de dados | sim | sim |
| Senha | não | — |
| Desenho e apelido dos convidados | não | **poderia**, então o DRAW deve avisar |

O código não olha o desenho em nenhum dos casos. A tabela fala do que seria possível a quem
controlasse o servidor.
