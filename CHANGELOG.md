# Histórico de versões

## 2.13.0 - 2026-12-26

Chamadas.

- **Apagar o histórico de chamadas**: `DELETE /call/history/{callId}` apaga uma chamada,
  `DELETE /call/history {"callIds": [...]}` apaga várias e `{"all": true}` apaga todas da instância. As gravações
  das chamadas apagadas também saem do disco. Chamadas tocando ou atendidas não são apagadas. No painel,
  **Chamadas** › **Histórico** ganhou a lixeira em cada chamada, a seleção e **Apagar todo o histórico**.

## 2.12.0 - 2026-12-26

Chamadas.

- **Menu de voz (URA)**: `POST /call/play {"callId", "audio", "hangup"}` atende a chamada recebida e toca um áudio
  para o contato (saudação, espera ou indisponível) enquanto nenhum atendente atende. A chamada segue livre: o
  primeiro atendente que atender entra e o áudio para. `"hangup": true` desliga no fim do áudio. Sem atendente
  em 10 minutos a BOB desliga. WAV, MP3, Ogg/Opus e, com ffmpeg, qualquer formato.

## 2.11.0 - 2026-12-26

Chamadas.

- **Gravação das chamadas** (opcional, por instância): `POST /call/settings {"record": true}` ou, no painel,
  **Chamadas** › **Gravar o áudio das chamadas atendidas**. Liga sem reconectar a instância. Cada chamada atendida
  vira um WAV de 16 kHz em estéreo (contato no canal esquerdo, atendente no direito), para transcrever cada lado.
- **`GET /call/recording/{callId}`** baixa e **`DELETE /call/recording/{callId}`** apaga a gravação. A chamada traz
  `recorded` e `recordingUrl` no evento `CallEnded`, em `/call/list` e em `/call/info`. No painel, o histórico
  ganha o botão **Ouvir gravação**.

## 2.10.2 - 2026-12-21

Atualizações.

- **whatsmeow** atualizado para a versão de 21/12/2026 (protocolo do WhatsApp em dia), `golang.org/x/image` 0.49.0 e
  `mimetype` 1.4.17. A biblioteca de chamadas fica na versão atual: a nova troca o whatsmeow por outra base e não é
  compatível.

## 2.10.1 - 2026-12-20

Chamadas.

- **Corrige "oferta SDP inválida: failed to unmarshal SDP: EOF"** ao ligar ou atender pelo OmniFlow: a oferta
  do navegador chegava sem a quebra de linha final (o OmniFlow apara os textos dos pedidos) e o celular tocava
  e caía. A BOB devolve a quebra de linha que falta e confere a oferta antes de tocar o celular: oferta quebrada
  recebe 400 sem ligar para ninguém.

## 2.10.0 - 2026-12-20

Chamadas.

- **Motivo real quando a ligação cai**: se o navegador do atendente não consegue se conectar ao áudio
  (rede ou firewall bloqueando a porta UDP das chamadas), a BOB desliga em 30 s como antes, mas agora a
  chamada fica com `status: failed` e `reason: browser_unreachable`, em vez de "perdida" ou "encerrada".
  O registro mostra o que conferir (`WEBRTC_PUBLIC_IP` e o firewall).
- **`POST /call/test`**: testa a conexão de áudio do navegador com a BOB sem ligar para ninguém.

## 2.9.2 - 2026-12-20

Correção.

- **Chamadas mostram o telefone de quem ligou**: a oferta da chamada traz o telefone junto do LID
  (caller_pn). A BOB agora guarda esse par antes de registrar a chamada, e o histórico e os eventos
  `Call*` saem com o número (ex.: 5591...) em vez do código LID (ex.: 15346253738084).

## 2.9.1 - 2026-12-19

Manutenção.

- **whatsmeow atualizado** (versão de 16/12/2026), a biblioteca que conversa com o WhatsApp.
- **Bibliotecas de chamada e rede atualizadas**: pion/webrtc 4.2.30, golang.org/x/net 0.65.0,
  golang.org/x/crypto 0.62.0.
- **Descrição do grupo** usa a função atual do whatsmeow (`SetGroupTopic`); a antiga foi marcada
  como obsoleta.
- Limpezas apontadas pela análise estática (checagem repetida do URL do Chatwoot, variável sem uso
  nos botões).

## 2.9.0 - 2026-12-13

Revisão de segurança.

- **Trava de chaves erradas**: 20 chaves inválidas em 10 minutos bloqueiam o endereço (resposta 429)
  até a janela passar. Adivinhar a chave global ou o token de uma instância fica inviável. A rede
  interna (o Omniflow na mesma máquina) nunca é bloqueada; `AUTH_GUARD=false` desliga.
- **IP real só de proxy confiável**: o `X-Forwarded-For` só vale vindo da própria máquina ou da rede
  interna (Docker, Caddy, Nginx). Quem acessa direto não troca de IP para escapar da trava.
- **Sem ponte para a rede interna**: mídia por URL, webhooks e integrações (Chatwoot, Typebot, N8N)
  nunca acessam os metadados da nuvem (169.254.169.254, que guardam credenciais do servidor), nem
  por redirecionamento ou troca de DNS. `BLOCK_PRIVATE_URLS=true` também bloqueia a própria
  máquina e a rede interna.
- **Áudio seguro**: o ffmpeg só lê o arquivo recebido; não abre outros arquivos nem endereços
  (playlist escondida dentro de um "áudio" tentando ler arquivos do servidor).
- Cabeçalhos de segurança em todas as respostas (`nosniff`, sem abrir dentro de outro site, sem
  vazar endereço) e limite de 160 MB por requisição; conexões paradas são encerradas.
- Sem a chave global, `/instance/:id/...` responde 401 também para instância que não existe (não
  revela os nomes).
- A BOB **não inicia com a chave de exemplo** `troque-esta-chave` e avisa quando a chave é curta.
- Go 1.26.12 (correções de segurança da biblioteca padrão).

## 2.8.1 - 2026-12-12

- Revisão de funções repetidas: a função que tira os dígitos de um número existia duas vezes
  (no motor e nas chamadas); agora a API usa a do motor (`engine.Digits`). Nada muda para quem usa.
- As rotas com dois endereços (padrão BOB e padrão v2, `/group/list` e `/group/myall`, `POST` e
  `PUT` em `/instance/restart`) são apelidos de compatibilidade e apontam para a mesma função;
  continuam como estão.

## 2.8.0 - 2026-12-10

- **WhatsApp Web atualizado**: whatsmeow de 07/11 para 09/12/2026 (protocolo 2.3000.1054751086).
  Em novembro o WhatsApp passou a recusar a conexão de aparelhos com a versão antiga ("Não foi
  possível conectar o aparelho"); a BOB continua lendo a versão atual do WhatsApp Web ao iniciar.
- O que vem junto com a biblioteca nova: figurinhas de áudio, menções de grupo e mensagens com
  spoiler chegam desembrulhadas no webhook; mensagens encaminhadas por robôs também; o nome
  verificado de contas comerciais volta em `/user/info` (`VerifiedName`); download de mídia não
  tenta outros servidores depois de erro de integridade; correções de reconexão e de chaves de
  sincronização (app state).
- **Regras do grupo na criação**: `memberAddMode`, `shareHistoryMode` (novo no WhatsApp: quem
  compartilha o histórico recente com quem entra), `approval`, `announce` e `locked` em
  `/group/create`, no padrão v2 e em `/bulk/group/create`. Veja `docs/grupos.md`.
- `meowcaller` (chamadas) continua na versão de agosto: a versão nova troca o whatsmeow por um fork
  incompatível; as chamadas seguem funcionando com o whatsmeow atualizado.
- Dependências Go atualizadas (`golang.org/x/crypto`, `x/net`, `x/sys`, `libsignal`).

## 2.7.0 - 2026-11-21

- **Cobranças pelo WhatsApp** (`/charge/...`): a BOB monta a cobrança, entrega ao cliente (QR Code
  do Pix com o texto e o copia e cola numa mensagem à parte), reenvia lembretes, dá baixa com
  recibo e cancela. Veja `docs/cobrancas.md`.
- O Pix pode ser gerado pela própria BOB, com a chave da instância (`PUT /charge/settings`), ou vir
  pronto de um gateway de pagamento (`pixCode`, `paymentUrl`, `boletoLine`). O dinheiro vai direto
  para a conta de quem cobra: a BOB não intermedia pagamento nem guarda credencial de gateway.
- Mesma `reference` não cria cobrança em dobro, a baixa vale uma vez só e cada instância só vê as
  suas cobranças. Com a instância desconectada, criar e enviar responde 409 sem gravar nada.
- Novos eventos `ChargeCreated`, `ChargeSent`, `ChargePaid` e `ChargeCancelled` (categoria
  `CHARGE`), aba **Cobranças** no painel e o BR Code do Pix num pacote próprio (`internal/pix`).

## 2.6.0 - 2026-11-21

- **Extração de membros de grupos**: `POST /tools/group/members` devolve os participantes de vários
  grupos de uma vez, sem repetir quem está em mais de um, com nome, se é administrador e em que grupos
  está. Participantes com número oculto (`@lid`) são contados em `hidden`, porque o WhatsApp não
  entrega o telefone deles.
- `POST /tools/group/active`: quem escreveu no grupo nos últimos N dias, com a quantidade de mensagens
  (usa o histórico, pede `STORE_MESSAGES=true`).
- `GET /tools/chat/contacts`: pessoas com quem a instância já tem conversa.
- `POST /tools/number/filter` (até 5.000 números) e `POST /tools/invite/check` (até 50 links de
  convite, sem entrar nos grupos).
- `POST /tools/group/add`: adiciona uma pessoa e diz o que aconteceu com ela (`added`, `member`,
  `refused`, `invited`, `failed`). Com `inviteFallback`, quem recusa a entrada direta recebe o link do
  convite no privado.
- **Tarefas em massa** `/bulk/*`: adicionar uma lista ao grupo, mandar a mesma mensagem para vários
  números (`{{numero}}` na mensagem) e criar vários grupos. Um item por vez, com intervalo mínimo por
  tipo (10 s, 3 s e 30 s), variação de 70% a 130% no intervalo e uma tarefa de cada tipo por instância.
- Tarefa pausa, retoma, cancela e traz relatório item a item. Quando o WhatsApp limita o número
  (`rate-overlimit`) ou a instância cai, a tarefa **pausa sozinha sem gastar o item**.
- Complementa as rotas `/group/members*` da 2.5.0 (um grupo, copiar e enviar aos membros): as `/tools/*` e
  `/bulk/*` trabalham com listas quaisquer de números, e não só com os membros de um grupo.
- Nova página [docs/ferramentas.md](docs/ferramentas.md).

## 2.5.0 - 2026-11-15

- **Licença**: a partir desta versão a BOB sai sob a PolyForm Noncommercial 1.0.0. O uso não comercial continua
  gratuito; **empresas que usam a BOB comercialmente precisam adquirir a licença comercial com o autor**
  ([LICENCA-COMERCIAL.md](LICENCA-COMERCIAL.md)). Não há ativação nem bloqueio no programa. As versões até a 2.4.2
  continuam sob a Apache 2.0.
- **Membros de grupos** ([docs/grupos.md](docs/grupos.md)): `POST /group/members` extrai os membros (JSON ou CSV),
  `POST /group/members/copy` adiciona os membros de um grupo em outro e `POST /group/members/send` envia uma
  mensagem no privado de cada membro. Copiar e enviar rodam em segundo plano, com pausas, progresso
  (`GET /group/job/{id}`), cancelamento e o evento `GroupJob` ao terminar.
- **Mensagem recebida por identificador oculto (LID)**: o evento `Message` traz `Info.ChatPN` com o número da
  conversa quando a BOB o conhece, para o sistema ligado ao webhook achar o contato pelo telefone.

## 2.4.2 - 2026-11-08

- **Chamadas sem áudio**: com `WEBRTC_PUBLIC_IP` preenchido, a BOB anunciava ao navegador só o IP público.
  O navegador na mesma rede (ou no mesmo computador) não alcançava esse IP e a chamada ficava muda nos dois
  sentidos. Agora os IPs informados são somados aos endereços locais, e `WEBRTC_PUBLIC_IP` aceita uma lista
  (ex.: `203.0.113.10,127.0.0.1`).
- Diagnóstico de chamada muda no registro da instância: o caminho escolhido até o navegador e, no fim, quanto
  áudio passou em cada sentido.

## 2.4.1 - 2026-11-08

- **QR Code e código de pareamento voltaram a conectar**: no instante em que o celular lia o QR, a BOB fechava o
  canal do QR Code e isso derrubava a conexão no meio do pareamento ("não foi possível conectar o dispositivo").
  O canal não é mais cancelado e a BOB espera o WhatsApp concluir o pareamento.
- Pedidos de conexão repetidos (o OmniFlow consulta o QR a cada poucos segundos) não abrem mais uma segunda conexão
  por cima da que está pareando. Reconectar nos 45 segundos depois do pareamento é ignorado.
- Código de pareamento: se o WhatsApp fechar a conexão antes de responder ("websocket disconnected before info
  query returned response"), a BOB reconecta e tenta de novo uma vez.

## 2.4.0 - 2026-11-08

- **Chamadas de voz e vídeo pelo navegador**: atender, recusar, fazer ligações, desligar, microfone, câmera e
  transferir para outro atendente sem derrubar o contato. Vários atendentes veem a chamada tocando e o primeiro
  que atender leva (os outros recebem 409). Veja `docs/chamadas.md`.
- Ponte WhatsApp <-> WebRTC com a meowcaller (MIT) e o Pion (MIT). Áudio em G.722 (codec próprio da BOB, 16 kHz,
  sem reamostrar) com PCMU de reserva; vídeo H.264 passa sem recodificar.
- **Histórico de chamadas** na tabela `bob_calls` (recebidas, feitas, atendidas, perdidas, recusadas, duração).
  Áudio e vídeo nunca são gravados.
- Rotas `/call/settings`, `/call/ice-servers`, `/call/list`, `/call/live`, `/call/info/{callId}`, `/call/start`,
  `/call/answer`, `/call/transfer`, `/call/hangup`, `/call/mute`, `/call/camera`, `/call/ice`; `POST /call/reject`
  recusa a chamada viva; `POST /call/offer/{instância}` (padrão v2) passa a fazer o número tocar.
- Eventos `CallRinging`, `CallConnected`, `CallMedia` e `CallEnded` (categoria `CALL`).
- Credencial TURN temporária (padrão TURN REST): o segredo nunca vai para o navegador.
- Painel: página **Chamadas** com softphone, chamadas tocando e histórico.
- Variáveis `WEBRTC_ICE_SERVERS`, `WEBRTC_UDP_MUX_PORT`, `WEBRTC_UDP_PORT_MIN/MAX`, `WEBRTC_PUBLIC_IP`,
  `WEBRTC_TURN_SECRET` e `WEBRTC_TURN_TTL`; Docker publica a porta UDP 40000.

## 2.3.0 - 2026-11-08

- **Webhook no padrão v2**: um endereço por evento (`URL/messages-upsert`, `URL/connection-update`...) e mídia em
  base64 ligada ou desligada por instância (`byEvents` e `base64` em `/webhook/set`, `/instance/create` e no painel).
- **Versão do WhatsApp Web renovada sozinha**: a cada 6 horas e quando o WhatsApp recusa o cliente (erro 405,
  "cliente desatualizado"), que fazia o QR Code não aparecer. A sessão reconecta sozinha depois.
- **Números "zumbis"**: quem aparece conectado mas fica sem nenhum evento há mais de `RECONNECT_IDLE_HOURS`
  (padrão 6) é reconectado, sem QR Code.
- Prints do painel e da documentação atualizados.

## 2.2.0 - 2026-11-07

- **Histórico de mensagens e conversas** no banco: recebidas, enviadas e sincronizadas do celular, com status de
  entrega e leitura (`SERVER_ACK`, `DELIVERY_ACK`, `READ`, `PLAYED`), edições e mensagens apagadas para todos.
  Rotas `/chat/list`, `/chat/messages`, `/message/get` e, no padrão v2, `findMessages`, `findChats` e
  `findStatusMessage`. Veja `docs/historico.md`.
- **Buscar mensagens antigas** no celular: `POST /chat/history`.
- **Votos de enquete decifrados**: evento `PollVote` com o nome das opções e `GET /message/poll` com o resultado.
- Responder citando e baixar mídia funcionam com mensagens antigas, mesmo depois de reiniciar.
- Arquivar e marcar como lida/não lida usam a última mensagem guardada quando ela não é informada.
- Novas variáveis `STORE_MESSAGES` (padrão `true`) e `STORE_MESSAGES_DAYS` (padrão `0`, guarda para sempre).

## 2.1.0 - 2026-11-07

- **Rotas no padrão v2** (`/message/sendText/{instância}`, `/group/fetchAllGroups/{instância}`...): mais de 60 rotas no formato
  usado pela Evolution API v2, para sistemas já feitos nesse padrão migrarem trocando só o endereço. Veja `docs/padrao-v2.md`.
- **Grupos**: quem envia e quem edita, aprovação de entrada, pedidos pendentes (aprovar/recusar), ver convite sem entrar,
  mensagens temporárias, apagar foto.
- **Comunidades**: criar, ligar e desligar grupos, listar grupos.
- **Canais**: criar, ver por id ou link, seguir, deixar de seguir, silenciar, ler mensagens.
- **Perfil**: perfil comercial, alterar privacidade, apagar foto, ficar online/offline.
- **Envio**: vídeo redondo (`type: ptv`) e áudio como arquivo comum (`type: audio-file`).
- **Chamadas**: `/call/reject`.
- Arquivar e marcar como não lida aceitam a última mensagem da conversa, como o WhatsApp exige para refletir no celular.
- Biblioteca whatsmeow atualizada para a versão de 2026-11-07.

## 2.0.0 - 2026-11-07

A BOB passa a ter motor, painel e documentação próprios.

- **Motor próprio** escrito do zero sobre a biblioteca [whatsmeow](https://github.com/tulir/whatsmeow) (MPL 2.0). Nenhum código de outra API de WhatsApp.
- **Sem licença para ativar**: as rotas `/license/*` continuam existindo só por compatibilidade e respondem `active`.
- **Painel web** em `/painel/`: instâncias, QR Code, código de pareamento, webhook e eventos, comportamento (recusar ligação, marcar como lida, sempre online, ignorar grupos/status), proxy, integrações (Chatwoot, Typebot, N8N), registro, envio de teste, eventos ao vivo, dados do servidor e Pix.
- **Documentação** própria em `/swagger/index.html` e especificação em `/openapi.yaml` e `/openapi.json`.
- Mesmas rotas e formatos das versões 1.x, então sistemas já integrados (como o OmniFlow) continuam funcionando sem mudança.
- Atualização sem perder nada: usa as mesmas tabelas (`instances` e as sessões do WhatsApp), então números conectados continuam conectados depois de atualizar.
- Webhook com fila por destino (mantém a ordem) e até 4 tentativas; WebSocket em `/ws`.
- Banco PostgreSQL ou SQLite (sem configurar nada).
- Novas rotas: `/server/info`, `/instance/{id}/webhook`, `/message/downloadmedia`, `/chat/read`, `/chat/unread`, `/label/message`, `/group/join`, `/user/privacy`, `/newsletter/list`.
- Dados pessoais do criador removidos (a cidade saiu também do Pix).

## 1.x

Versões baseadas em outro motor, substituídas pela 2.0.
