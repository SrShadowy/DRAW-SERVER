# Filosofia

## Ordem de prioridade

Quando duas regras brigarem, vence a de cima:

1. **Funcionar certo.** Sala que cai ou mistura dados de duas pessoas não tem desculpa.
2. **Proteger quem usa.** Senha, IP e desenho dos outros não são nossos.
3. **Ser simples.** A menor solução completa.
4. **Ser organizado.** Um assunto por arquivo.
5. **Ser rápido.** Só depois de medir.

## A menor solução completa

- Resolva 100% do problema que existe, e nada do que talvez exista um dia.
- Sem interface com uma implementação só, sem camada que apenas repassa, sem opção de configuração
  que ninguém pediu.
- Se o diff cresceu, o escopo cresceu. Volte e corte.
- Não arrume o vizinho de passagem. Anote e trate em separado.

## O servidor é burro de propósito

A inteligência do coop mora no DRAW. Toda vez que surgir "o servidor podia também...", a primeira
resposta é não. Cada coisa que ele passa a saber é mais uma que pode vazar, quebrar ou exigir
atualização dos dois lados.

## Atalhos

Atalho é permitido, escondido não:

```go
// shortcut: contador zera ao reiniciar; gravar fora quando houver mais de uma instância.
```

## Medir

- "Mais rápido" e "gasta menos" exigem número antes e depois, no mesmo cenário.
- Estimativa é bem-vinda, desde que esteja escrito que é estimativa.
- Ambiguidade que o código responde: leia o código. A que ele não responde: pergunte.
