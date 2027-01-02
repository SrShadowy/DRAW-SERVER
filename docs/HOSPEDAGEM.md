# Hospedagem: Render grátis

O que o plano grátis limita e o que isso muda no servidor. Fonte: <https://render.com/docs/free> e o
painel da conta, em 2026-12-28. Confira de novo antes de publicar (S7), porque plano grátis muda.

## Recursos

| Limite | Para nós |
|---|---|
| 0,1 CPU e 512 MB de RAM | o `compose.yaml` imita os dois |
| 750 horas por mês | dá para um serviço ligado o mês inteiro |
| 100 GB de saída por mês | soma todas as salas; é o limite mais apertado |
| 500 minutos de pipeline por mês | sobra: o build é pequeno |
| Passou do limite | sem cartão, suspende até o mês seguinte; **com cartão, cobra** |

## Comportamento

| Limitação | O que fazemos |
|---|---|
| **Pode reiniciar a qualquer momento** | as salas vivem na memória e somem; o anfitrião volta com a chave de dono e recupera o mesmo ID |
| **Dorme após 15 minutos sem nada chegando** e leva cerca de 1 minuto para acordar | o anfitrião manda `alive` a cada minuto; o DRAW mostra "Acordando o servidor..." |
| **O Close do WebSocket não chega ao cliente**; a conexão dele só cai uns 20 s depois (medido em 2027-01-02) | quem pede recebe a despedida também em texto, como está no [contrato](CONTRATO.md) |
| **Ponta que some sem se despedir** não é avisada à outra (esperamos 35 s, sem aviso) | o ping do coop, a cada 5 s, percebe antes |
| **Uma instância só** | combina com o projeto: anfitrião e convidado precisam cair na mesma máquina |
| **Sem disco permanente** | não gravamos nada |
| **Sem acesso por terminal (SSH ou painel)** | só dá para investigar pelo log, e só dá para agir pela rota do administrador; os dois precisam bastar |
| **Sem tarefas avulsas** | faxina de sala vencida roda dentro do próprio servidor |
| **Sem cache de borda** | todo `/hostings` chega aqui; o `ETag` evita reenviar a lista igual |
| **Não recebe tráfego da rede privada do Render** | não afeta: todos chegam pela internet |
| **Portas 18012, 18013 e 19099 reservadas** | usamos a que vem em `PORT` (10000 por padrão) |
| **Saída bloqueada nas portas 25, 465 e 587** | o servidor não manda e-mail; aviso de denúncia (S8) terá de usar outro meio, por HTTPS |

## Regiões

Oregon, Ohio, Virgínia, Frankfurt e Singapura. A região não muda depois de criado o serviço.

Medido do PC do dono em 2026-12-28, ida e volta até servidores da Amazon nas mesmas cidades, não até o
Render: **Virgínia 146 ms**, Ohio 161, Oregon 207, Frankfurt 232, Singapura 336. Por isso, Virgínia.
