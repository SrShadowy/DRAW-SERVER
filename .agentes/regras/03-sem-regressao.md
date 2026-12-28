# Mudar sem quebrar

Os comandos de Go daqui rodam no contêiner `dev`; a forma completa está na ficha do
[`AGENTS.md`](../../AGENTS.md).

## Antes

1. Rode `go test -race ./...` e guarde o resultado. Falha antiga se anota, não se herda em silêncio.
2. Veja quem usa o que vai mudar.
3. Classifique a mudança. Na dúvida, use a classe maior.

| Classe | Exemplo | Mínimo para entregar |
|---|---|---|
| **1. Interna** | extrair função, renomear variável | testes do pacote |
| **2. Aditiva** | campo opcional, rota nova | teste do que é novo + todos |
| **3. Comportamento** | mudar um limite, um prazo | teste do caso, antes e depois + todos |
| **4. Contrato** | mudar mensagem, código de erro, rota | **pedido do dono**, versão nova e DRAW junto |

## Durante

- Um passo, uma verificação. Três mudanças juntas escondem qual delas quebrou.
- Bug alheio no caminho: anote, não misture.
- Nunca afrouxe um teste para ele passar.
- Teste que falha às vezes é bug, até prova em contrário.

## Depois

Nesta ordem: o teste do caso, o pacote, o projeto inteiro (`gofmt`, `go vet`, `go test -race`). Se a
mudança passa pelo fio, também com um DRAW de verdade; se não deu para testar assim, escreva isso.

## O que o DRAW já instalado espera

As pessoas não atualizam no mesmo dia. Por isso:

- campo novo é opcional, e campo desconhecido é ignorado pelos dois lados;
- código de erro publicado não muda de significado;
- versão que o servidor não atende recebe `unsupported_version`, nunca um silêncio.
