# Portuguese glossary (qinqin, pt = European Portuguese)

The `pt` catalogue is **European Portuguese (Portugal)**, never Brazilian. The app teaches European Portuguese and its
owner studies it, so every string must read as if written in Lisbon. Spelling follows the 1990 Acordo Ortográfico as
applied in Portugal: ação, ótimo, direção, atual, receção, exceção; but **facto**, **contacto**, **receção** (not
recepção), **carácter** (pl. caracteres), **mnemónica**, **económico**, **género**, **António** (Portuguese é/ó accents,
not Brazilian ê/ô: económico, not econômico; ténis, not tênis).

Model the tone on Google, Microsoft, Apple and Mozilla in Portugal and on Duolingo PT-PT where it does not slip into
Brazilian forms: friendly, plain, short, never stiff or bureaucratic. The typical reader is a Portuguese learner of
Japanese, Chinese, Korean, German …, or a learner of Portuguese who wants the interface in Portuguese, often on a phone.

## Address and verb forms

- **Formal third person, without writing "você"** (as Google and Microsoft Portugal do). Use the possessive and the
  verb form: "a sua conta", "os seus cartões", "Pretende eliminar este baralho?", "Já tem uma conta?". Never "tu"/"teu",
  never "você", never "o senhor". Where a pronoun seems unavoidable, rephrase ("Enviámos-lhe um código", "Para si").
  Mails use the same address.
- **Buttons, menu items, tabs, links that act**: the **infinitive**: Guardar, Cancelar, Eliminar, Adicionar cartão,
  Começar a estudar, Continuar, Fechar, Iniciar sessão, Transferir os seus dados.
- **Instructions in prose**: the **3rd-person imperative** (subjunctive form): Escolha…, Introduza…, Toque em…,
  Verifique a ligação e tente novamente. "Por favor" sparingly, never on a button.
- **Status messages**: participle or short noun phrase: Guardado. Eliminado. Palavra-passe alterada. Ongoing actions:
  **"A carregar…"** (a + infinitive), never the Brazilian gerund ("carregando…"). Same for every progressive: "A
  guardar…", "A enviar…", "Está a ouvir" (not "está ouvindo").
- **Sentence case** in titles, buttons and tabs: Definições da conta, not Definições Da Conta.
- European pronoun placement: enclisis by default ("Enviámos-lhe", "Inscreva-se", "Pode alterá-lo"), proclisis after
  negation, "que", "já", "também" etc. ("Não se esqueça", "que o servidor lhe envia"). Never Brazilian "Se inscreva".
- Past tense: European pretérito perfeito ("Enviámos um código", with the accent on -ámos to mark the past).
- Vocabulary is Portugal's, always: ecrã (not tela), ficheiro (not arquivo), utilizador (not usuário), guardar (not
  salvar), transferir (download), carregar (upload), definições (settings), palavra-passe (not senha), iniciar /
  terminar sessão, telemóvel (not celular), partilhar (not compartilhar), apagar/eliminar (not deletar), registo (not
  registro), equipa (not equipe), rato (not mouse), ecrã tátil, ligação (connection, link), aplicação (not aplicativo), contacto, receção, autocarro, comboio, pequeno-almoço.

## Plurals (important)

The app's check demands exactly **`one`, `many`, `other`** for Portuguese: every plural has these three branches.

- `one`: 1: singular: `# cartão`
- `many`: millions (1 000 000, 2 000 000 …): `# de` + plural: "1 milhão de cartões" → `many {# de cartões}`
- `other`: everything else: plural: `# cartões`

Examples: `{count, plural, one {# cartão} many {# de cartões} other {# cartões}}` ·
`{count, plural, one {# palavra nova} many {# de palavras novas} other {# palavras novas}}` ·
`{count, plural, one {# dia} many {# de dias} other {# dias}}` ·
`{count, plural, one {# cartão eliminado.} many {# de cartões eliminados.} other {# cartões eliminados.}}`.
When the noun does not follow `#` directly ("Importar # palavras" is fine; "Faltam #" has no noun), `many` copies
`other`. Adjectives and participles agree in each branch (masculine for cartão/baralho, feminine for palavra/frase).

If the English `one` branch has no `#` ("Card deleted."), write the Portuguese `one` branch **with** `#` all the same
("# cartão eliminado."): the runtime may resolve `pt` with the generic CLDR rule, under which `one` also covers 0 and
fractions (0,5). For the same reason phrase `one` so that it still reads acceptably for 0 where possible, and keep an
English `=0` branch (translated) when the English has one. Never drop a branch, never add `few`/`two`/`zero`.

## Arguments

- `{name}`, `{deck}`, `{title}`, `{group}`, `{language}`, `{provider}` … arrive as fixed strings and **cannot take
  articles, contractions or agreement**. Never write "do {deck}", "no {group}", "da {language}": build around a noun
  ("o baralho «{deck}»", "no grupo {group}", "na língua {language}") or use a colon ("Baralho: {deck}", "Língua:
  {language}").
- `{language}` arrives as a lowercase-in-prose language name in the interface language ("japonês"). Write "palavras em
  {language}" (no article needed with "em" + language name), "Teclado: {language}", "(língua: {language})".
- **Gender:** a `{name}` person may be any gender. Avoid agreeing adjectives and participles: not "{name} foi
  convidado", but "{name} recebeu um convite" / "Convite enviado a {name}"; not "{name} está bloqueado" but "Bloqueou
  {name}" / "Conta de {name} bloqueada". The learner too has no known gender: not "Está pronto?" but "Tudo pronto?";
  not "Bem-vindo" but "Boas-vindas" / "Olá"; "Obrigado/a" is avoided ("Agradecemos…").
- Generic roles in prose stay neutral where it costs nothing: "a administração do servidor", "quem administra o grupo",
  "as pessoas deste servidor".
- `{count}` outside a plural ("{count} / {total}") stays as is.

## Typography

- Quotes for a button, screen, setting or feature named in running text: **«…»**, no spaces inside: Toque em
  «Guardar». Nested quotes inside «…»: “…”. A literal string the user types or a tag value: «…» as well.
- Settings paths: one pair of quotes with arrows: «Definições → Conta», «Definições → Funcionalidades». Where the
  English writes "Settings, Account" with a comma, write «Definições», «Conta».
- Ellipsis: one `…` character (A carregar…, Adicionar etiqueta…).
- Dash: a spaced en dash ` – ` where the English uses a spaced dash in prose; ranges unspaced (1–5).
- No space before `:` `;` `!` `?` (unlike French). `{label}: {value}` and the ` · ` separator stay.
- Numbers and dates arrive pre-formatted (1 234,5); never add separators to an argument. `{percent}%` keeps the
  English spacing exactly.
- Keyboard keys: Shift, Enter, Ctrl, Alt, Esc, Tab stay; Backspace = Retrocesso; Space = Espaço (in prose "a barra de
  espaço"). Arrow keys: setas.
- Ordinal/abbreviation: n.º (número), 1.º. Time: 14h30 in prose if the English writes a time literally.

## Keep exactly

Every placeholder (`{name}`, `{count}` …); every ICU construct, translating only branch text (never the keywords
`plural`/`select`/`one`/`many`/`other`/`=0` or `select` values); `#`; tags (`<link>…</link>`, `<strong>`, `<download>`
…) around the matching words; Markdown; `\n`; URLs; e-mail addresses. Brand and technical names stay: qinqin, FSRS,
Anki, PWA, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, JSON, URL, API, SMTP, OIDC, S3, WebAuthn, JPEG, PNG, WebP, RMSE,
CC BY-SA, CC0, and every dictionary, pack, font, voice and licence name (CC-CEDICT, JMdict, Aozora Bunko, Kokoro …).

## General phrases

| English | Portuguese |
|---|---|
| Loading… / Saving… / Sending… / Checking… / Deleting… | A carregar… / A guardar… / A enviar… / A verificar… / A eliminar… |
| Saved. / Deleted. / Copied | Guardado. / Eliminado. / Copiado |
| Could not save. / Could not load X. | Não foi possível guardar. / Não foi possível carregar X. |
| Couldn’t load this | Não foi possível carregar |
| That did not work. | Não funcionou. |
| Something went wrong. | Ocorreu um erro. |
| Try again. (prose) / Try again, Retry (button) | Tente novamente. / Tentar novamente |
| Check your connection and try again. | Verifique a ligação e tente novamente. |
| Are you sure? | Tem a certeza? |
| Optional / Required | Opcional / Obrigatório |
| On / Off (state) · Turn on / off | Ativado / Desativado · Ativar / Desativar |
| Yes / No · OK | Sim / Não · OK |
| Learn more / See all / Show more / Show fewer | Saber mais / Ver tudo / Mostrar mais / Mostrar menos |
| Not now / Later | Agora não / Mais tarde |
| Done (button) / Done (state) | Concluir / Concluído |
| Back / Next / Previous / Continue / Close / Skip | Voltar / Seguinte / Anterior / Continuar / Fechar / Ignorar |
| Cancel / Save / Delete / Remove / Clear / Edit / Rename | Cancelar / Guardar / Eliminar / Remover / Limpar / Editar / Mudar o nome |
| Undo / Copy / Share / Reload / Search | Anular / Copiar / Partilhar / Recarregar / Pesquisar |
| None / All / Other | Nenhum(a) / Todos / Outro |
| Right / Not quite / Not quite. | Certo / Quase / Não exatamente. |
| tap / click (prose) · type | tocar em (covers touch and mouse) · escrever |

## Short labels

Phone tab bars, chips and buttons have little room: prefer the shortest natural form. Infinitive without article
(Estudar, Ler, Mais), nouns without article (Dicionário, Progresso), "Definições" not "Definições da aplicação".
Abbreviations only if Portuguese software uses them (máx., mín., n.º); never truncate words.

## Terms (use these every time)

| English | Portuguese | Note |
|---|---|---|
| card / flashcard | o cartão / o cartão de memorização | "cartão" alone almost always |
| deck | o baralho | as Anki PT |
| note (Anki note) / note (learner's note on an entry) | a nota | |
| review (SRS noun / verb) | a revisão / rever | "3 revisões", "Rever agora" |
| review (journal: AI feedback) | a análise / analisar | keeps it apart from flashcard revisão; button «Analisar» |
| due / overdue | para rever, pendente / em atraso | "3 para rever", "cartões pendentes"; due date column: Próxima revisão |
| new / learning / young / mature / mastered | novo / em aprendizagem / jovem / maduro / dominado | stage labels: Novos, Em aprendizagem, Jovens, Maduros, Dominados; stage = a fase |
| lapse / lapses | o esquecimento / esquecimentos | |
| leech | o cartão problemático | the literal tag value "leech" stays |
| interval / stability / difficulty | o intervalo / a estabilidade / a dificuldade | FSRS |
| Again / Hard / Good / Easy | De novo / Difícil / Bom / Fácil | grade = a avaliação, avaliar |
| suspend / unsuspend | suspender / reativar | |
| bury / buried | adiar até amanhã / adiado | "Hoje não" for the Not today button |
| cram / review ahead | Revisão intensiva / Adiantar revisões | |
| schedule / scheduling | o calendário de revisões / a programação | |
| streak / day streak | a sequência / dias seguidos | |
| goal / daily goal | a meta / a meta diária | |
| XP / level (XP) / level (HSK, course) | XP / o nível / o nível | "HSK 3", "nível N5" |
| placement test / level check | o teste de nível / a verificação de nível | |
| achievement / milestone / challenge | a conquista / o marco / o desafio | |
| workspace | o espaço de trabalho | |
| study language / interface language / meaning language | a língua de estudo / a língua da interface / a língua dos significados | always "língua", never "idioma" |
| explanation language | a língua das explicações | |
| dictionary / entry / headword | o dicionário / a entrada / o lema | |
| word / meaning / sense / gloss | a palavra / o significado / a aceção / a tradução | |
| character (CJK) / character (text length) | o carácter, os caracteres | both; "500 caracteres" |
| kanji / kana / hanzi / hangul | kanji / kana / hanzi / hangul | invariable |
| reading (of a word) | a leitura | on/kun: leitura on / leitura kun; Chinese: pronúncia where clearer |
| romanisation / pinyin | a romanização / pinyin | |
| stroke / stroke order / radical / component | o traço / a ordem dos traços / o radical / o componente | |
| writing pad | o painel de escrita | |
| sentence / example sentence / own sentence | a frase / a frase de exemplo / a frase própria | "frase", never "oração" |
| grammar / grammar point / pattern | a gramática / o ponto gramatical / a estrutura | |
| course / unit / lesson / section exam / unit test | o curso / a unidade / a lição / o exame de secção / o teste da unidade | secção (PT spelling) |
| Reader (feature) / book / chapter / library | o Leitor / o livro / o capítulo / a biblioteca | |
| feed | o feed | "Feeds"; RSS stays |
| graded readers | as leituras graduadas | |
| highlight / bookmark / tag | o destaque, destacar / o marcador / a etiqueta | |
| lookup / look up / popup | a consulta / consultar / a janela de contexto | lookup history = histórico de consultas |
| journal / entry (journal) | o diário / a entrada | |
| AI / AI tutor / conversation partner | IA / o tutor de IA / o parceiro de conversa | |
| provider / API key / AI tokens / budget | o fornecedor / a chave de API / os tokens / o orçamento | |
| practice (area) / practise (verb) / drill | Praticar / praticar / o exercício | area label «Praticar» |
| dictation / translation / quiz | o ditado / a tradução / o questionário | |
| exam / practice exam | o exame / o exame de treino | |
| mistake notebook | o caderno de erros | |
| study buddy (mascot) | o companheiro de estudo | |
| session (study) / session (signed-in device) | a sessão de estudo / a sessão | |
| group / member / friend / friend request | o grupo / o membro / os amigos / o pedido de amizade | "Adicionar aos amigos" |
| invite / invite link | o convite, convidar / a ligação de convite | |
| nudge / cheer | o toque / o incentivo | |
| block / unblock / report (moderation) | bloquear / desbloquear / denunciar, a denúncia | |
| Report a problem | Comunicar um problema | not «Denunciar» |
| dismiss | ignorar | |
| settings / appearance / theme | as Definições / o aspeto / o tema | |
| account / profile / profile picture | a conta / o perfil / a fotografia de perfil | |
| password / passkey / recovery code | a palavra-passe / a chave de acesso / o código de recuperação | |
| two-step sign-in / authenticator app | a verificação em dois passos / a aplicação de autenticação | as Google PT |
| sign in / sign out / sign up | iniciar sessão / terminar sessão / registar-se, criar conta | sign-up (noun) = o registo |
| access token / revoke | o token de acesso / revogar | |
| user / admin / server admin | o utilizador / Admin / Admin do servidor | prose: a administração (do servidor) |
| disable / enable (an account) | bloquear / desbloquear | |
| server / instance / Setup (first run) | o servidor / a instância / a configuração inicial | |
| maintenance / dashboard / health | a manutenção / o painel / o estado | |
| data pack / pack | o pacote de dados / o pacote | |
| import / export | importar / exportar, a importação / a exportação | |
| backup / restore / off-site backup | a cópia de segurança / restaurar / a cópia de segurança externa | |
| passphrase | a frase-passe | |
| upload / download | carregar, o carregamento / transferir, a transferência | |
| delete / remove / clear | eliminar (gone for good) / remover (from a list, deck, group) / limpar (a field, a history) | |
| file / screen / phone / device | o ficheiro / o ecrã / o telemóvel / o dispositivo | |
| link / connection | a ligação / a ligação | link button: «Copiar ligação» |
| notification / reminder / quiet hours / web push | a notificação / o lembrete / as horas de silêncio / as notificações push | |
| offline / sync | offline, sem ligação / sincronizar, a sincronização | |
| cache | a cache | feminine |
| add-on (browser) | o extra | as Mozilla PT |
| app | a aplicação | "app" only where a label truly lacks room |
| Home / stats / heatmap / activity | Início / as estatísticas / o mapa de calor / a atividade | |
| widget / shortcut | o widget / o atalho | |
| vacation / time off | as férias / Pausas | |
| hint / memory hook / mnemonic | a pista / a mnemónica / a mnemónica | |
| pitch accent / tone / tone sandhi | o acento tonal / o tom / o sandhi tonal | |
| measure word / counter | o classificador / o contador | "Counting words" drill = «Classificadores» |
| conjugation / particle / case / gender | a conjugação / a partícula / o caso / o género | |
| word family / sayings / phrasebook / collocations | a família de palavras / Provérbios e expressões / o guia de conversação / as combinações de palavras | |
| frequency list / sources / licence | a lista de frequência / as fontes / a licença | |
| shared deck / ready-made decks | o baralho partilhado / os baralhos prontos | |
| Starter mode / Starter words / starter deck | o modo Inicial / as palavras iniciais / o baralho inicial | |
| card types: Vocab / Reverse / Cloze / Listening / Dictation / Speaking / Read the sentence / Word Salad | Vocabulário / Inverso / Lacunas / Audição / Ditado / Fala / Ler a frase / Salada de palavras | "{kind} card" = cartão de {kind} (no article, so it is safe) |
| session tasks: Recognise / Recall / Fill the gap / Listen and type / Say it / Build the sentence | Reconhecer / Recordar / Preencher a lacuna / Ouvir e escrever / Dizer / Ordenar a frase | infinitive, like buttons |
| Scripts (trainer) | Escritas | |
| comment / upvote / rating | o comentário / votar, o voto / a classificação | |
| assignment / due (assignment) | a tarefa / o prazo | |
| announcement / imprint / terms of use | o aviso / Ficha técnica / os termos de utilização | |
| release / update | a versão / a atualização | |
| shadowing | Shadowing | |

## Language names

Lowercase in running text, capitalised only at the start of a label or sentence. As nouns: chinês, japonês, coreano,
alemão, espanhol, português, russo, lituano, malaio, inglês, italiano, francês, croata (also: indonésio, árabe,
cantonês). Use "em" without article: "palavras em japonês", "escrever em coreano". In a label list: Japonês, Chinês.
Variants: chinês simplificado / tradicional, português europeu, português do Brasil.

## Settled during drafting

Terms settled by the translators and reviewers go here.

| English | Portuguese | Reason |
|---|---|---|
| Settings paths in prose | the real screen titles of `settings.screens.*`: «Definições → Conta», «Definições → Dicionários e pacotes», «Definições → Teclado e consulta», «Definições → Privacidade e pessoas bloqueadas», «Definições → Aspeto e disposição → Leitura mais fácil», «Definições → Admin do servidor → E-mail» | a path must match the labels on screen, even where the English quotes an old name |
| Flashcards screen / Progress screen in paths | «Cartões de memorização → …» (`flashcards.title.flashcards`); «Progresso → A sua semana», «Progresso → Metas» | real labels; English "Stats, Week" is stale |
| quotes inside running text | «…» everywhere, also around quoted English notes (sources) and in `journalShare.correction.line` | glossary typography; no curly “…” at the top level |
| `many` with `{n}`/`{total}`/`{planned}` + noun | "{n} de revisões", "{total} de caracteres", "# de semanas" | same rule as `#` + noun; `many` without a following noun ("# selecionadas", "# novas") copies `other` |
| email | e-mail (also "endereço de e-mail") | Portuguese spelling; "email" only inside literal English UI or OAuth scope names |
| group admins (prose) | quem administra o grupo / a administração do grupo | gender-neutral; "Admin do grupo" stays only as a role label, chip or count |
| participle agreeing with an argument | put a noun first or the argument after a colon: "Palavra removida: {word}", "Removido do caderno: {item}.", "Tarefa «{title}» marcada como concluída.", trigger «por agendamento» | the argument's gender is unknown |
| report (wrong picture, wrong AI example) | comunicar, a comunicação: «Comunicar imagem errada», «Comunicar erro», "comunicações de imagens erradas" | a content-quality problem, like «Comunicar um problema»; «Denunciar»/denúncia stays for people and shared content (moderation) |
| recall (stats metric) | a retenção («Retenção, últimos 30 dias», «Retenção por tipo de cartão») | one term for the metric; "memorização" only in «Cartões de memorização» |
| end / start a study session | Terminar a sessão de estudo / começar a sessão de estudo | «Terminar sessão» / «Iniciar sessão» are sign-out / sign-in |
| badge (achievement) / level badge (chip) | o emblema / o indicador de nível | "etiqueta" is reserved for tags |
| accent colour | a cor de destaque («Cor de destaque {name}») | one term in Appearance, theme editor, packs and branding |
