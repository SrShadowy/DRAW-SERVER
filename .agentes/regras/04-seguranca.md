# Segurança

Este servidor fica aberto à internet e fala com desconhecidos. Parta do princípio de que alguém vai
tentar abusar dele.

## O que nunca entra em log, erro ou commit

- chave de dono, ingresso de canal, chave do administrador e segredo do servidor;
- ID de sala escondida (é o convite dela) e IP completo;
- qualquer byte repassado.

Para acompanhar uma sala no log, use o número interno dela, que não serve para entrar.

## Entrada

- Teto de tamanho **antes** de ler e prazo para a primeira mensagem.
- Nome de sala e apelido: UTF-8 válido, tamanho limitado, sem caracteres de controle nem os que
  invertem a direção do texto.
- Sala que não existe e sala escondida que a pessoa errou dão a **mesma** resposta.
- Limite por IP e limite total. Só o primeiro não basta: o total protege a memória.

## Segredos

- Só por variável de ambiente. `.env.example` leva valores obviamente falsos.
- Sorteio sempre com `crypto/rand`; comparação de chave sempre em tempo constante.

## IP atrás de um intermediário

O endereço real só pode ser lido do cabeçalho do Render quando a configuração disser que há um
intermediário. Sem isso, qualquer um inventa o próprio IP e escapa dos limites.

## Contêiner

- A imagem publicada leva só o programa: sem Go, sem shell, sem código-fonte.
- Roda como usuário comum, com o disco em somente leitura. O servidor não grava nada.
- Segredo entra ao rodar, por variável. Nunca no `Dockerfile` nem em `ARG`: ele ficaria na imagem.
- No PC do dono, a porta abre só em `127.0.0.1`. Só `src/`
  é montada; nunca pasta pessoal nem o socket do Docker.
- Imagem base com versão fixa, nunca `latest`.

## Git e máquina

- Nada destrutivo sem pedido: `reset --hard`, `clean -fdx`, `push --force`, reescrita de histórico.
- Commit, push e publicação só quando o dono pedir.
- Mudança não commitada é trabalho de alguém. Não desfaça.
- Não instale pacote no sistema por conta própria.
- Teste leve: nada de carga pesada na máquina do dono sem avisar.
