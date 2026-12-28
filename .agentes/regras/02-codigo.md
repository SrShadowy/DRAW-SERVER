# Código

O objetivo é um código que alguém abra daqui a um ano e entenda sem ajuda. Deve parecer escrito por
uma pessoa que conhecia o problema, porque é assim que ele fica fácil de manter.

## Escrever para gente ler

- **Nome conta a história.** `room.expired(now)` dispensa comentário; `checkStatus2` não se salva com
  um.
- **Nada de nome gaveta**: `utils`, `helpers`, `common`, `manager`, `handler2`. Se não há nome bom,
  falta um assunto.
- **Comentário explica o porquê.** Não narre a linha de baixo, não faça cabeçalho decorativo e não
  comente toda função por obrigação.
- **Mostre o caminho principal.** Erro sai cedo com `return`; o que dá certo fica encostado à
  esquerda.
- **Não se defenda do impossível.** Confira o que vem da rede; confie no que o próprio pacote garante.
- **Repetir duas vezes é aceitável.** Abstraia na terceira, quando já dá para ver a forma.
- **Refatore, não esprema.** Arquivo grande se divide por assunto, nunca juntando linhas.

```go
// Ruim: narra o que já está escrito.
// Incrementa o contador de salas
roomCount++

// Bom: diz o que o código não consegue dizer.
// O Render dorme sem mensagem chegando, mesmo com a conexão aberta.
const aliveInterval = time.Minute
```

## Go

- `gofmt` decide a formatação. Sem discussão e sem exceção.
- Identificadores em inglês; comentários, documentos e mensagens de log em português.
- Erro é valor: trate ou devolva com contexto, `fmt.Errorf("abrir canal da sala: %w", err)`. Nunca
  ignore com `_` sem dizer por quê.
- `context` sempre no primeiro parâmetro. Em struct, só o que marca a vida da própria struct, como o
  `closed` de uma sala.
- **Toda goroutine tem dono e fim.** Quem a inicia sabe dizer quando ela termina.
- **Quem compartilha, protege.** O mutex fica ao lado do que protege. Nunca faça rede com ele travado.
- Interface nasce em quem usa, quando houver dois usos de verdade.
- Sem variável global mutável, sem `init()` e sem `panic` para erro esperado.
- Tempo e sorteio entram por parâmetro onde o teste precisar controlá-los.

## Tamanho

| Elemento | Ideal | Pare e divida |
|---|---|---|
| Arquivo | até 250 linhas | 400 |
| Função | até 40 linhas | 60 |
| Parâmetros | até 4 | 6 |
| Aninhamento | até 3 | 4 |

O número é um aviso. O motivo para dividir é haver dois assuntos.

## Números

Limite, prazo e tamanho têm nome e ficam no arquivo do assunto, com a razão ao lado quando ela não
for óbvia. `0` e `1` triviais dispensam.

## Mensagens

- **Erro para o DRAW**: código fixo, que o programa traduz, e uma frase curta para quem lê o fio.
- **Log**: uma linha por acontecimento, com `log/slog`. Entrou, saiu, caiu, foi recusado e por quê.
  O que nunca entra em log está em [`04-seguranca.md`](04-seguranca.md).

## Testes

- O nome diz o que é garantido: `TestHiddenRoomIsNotListed`.
- Teste de rede usa conexão de verdade no próprio computador (`httptest`), sem servidor externo.
- Espere pela condição, não por um tempo fixo.
- Sempre com `-race`: quase todo erro grave aqui será de concorrência.
- Todo bug corrigido deixa um teste que falhava antes.
