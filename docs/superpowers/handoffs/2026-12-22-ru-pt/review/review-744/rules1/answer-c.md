# Decision on the variety filter and the filing rule

I have not run these patterns or seen the tag or label lists. The three checks in part 3 are therefore required.

## 1. Decisions

T1 = Lisbon, T2 = Porto. T2's unnumbered rows are counted from the top of each table.

### False positives

| Point | Decision | Reason |
|---|---|---|
| T1 A1, T2 A1, T2 A2 (*fato*) | ADOPT CHANGED | Both old phrases go. Only phrases that must mean "fact" are markers. T1's inversion would drop *O meu fato novo é caro*, so clothing context becomes a filing condition instead. |
| T1 A2 (-ndo) | ADOPT | Gerunds come from the index only. |
| T1 A3, T2 A5 (*vai andando*) | ADOPT CHANGED | Window 3 with stop words. "Se" is not a stop word, because *está se sentindo* is a very common Brazilian pattern. |
| T1 A4, T2 A3 (*estado*) | ADOPT | Counts only directly after a form of ter or haver. |
| T1 A5, T2 A7 (*estou comendo*) | ADOPT | Regional in Portugal; the app teaches *estou a comer*. |
| T1 A6, T2 A8 (*Dr. me*) | ADOPT | After . ! ? … a sentence start needs a capital letter. |
| T1 A7, T2 A11 (*sector*) | ADOPT CHANGED | T2 wins: Portugal accepts *sector*, so it is never a marker. T1's protected words are added. |
| T1 A8, T2 A9 (*trem de aterragem*) | ADOPT | Two protected phrases in neverMarkers. |
| T2 A4 (*Orlando, formando*) | ADOPT | Capitalised gerunds, and gerunds after an article, possessive or preposition, do not count. |
| T2 A6 (*bem-estar*) | ADOPT | A hyphenated compound is one word. |
| T2 A10 (*abacaxi*) | ADOPT CHANGED | Solved with neverMarkers, since the engine has only one BR label. |
| T2 A12 (save *óptima* sentences) | LATER | Text is never edited, but these sentences help identify European owners. |

### Missed Brazilian sentences

| Point | Decision | Reason |
|---|---|---|
| T1 B1, T2 E3 second part (merge rules 1 and 2) | ADOPT | Already one merged rule; it catches *recepção*. |
| T1 B2, T2 E2 (inflected forms) | ADOPT | Forms inherit the lemma's label. The ê/ô pattern is a phrase, with its exceptions in neverMarkers. |
| T1 B3 (word list) | ADOPT CHANGED | *Pedestre* (*percurso pedestre*) and *equipe* (form of equipar) become phrases. *Nova York* is a phrase too. |
| T1 B4, T2 B blocking 1 (*Eu te amo*) | ADOPT CHANGED | "Vos" is left out (*Eu vos declaro*). "Nos" is added under a strict condition. |
| T1 B5, T2 B note 3 (*Nos vemos*) | ADOPT CHANGED | T2's closed verb list. T1's quotation mark, dash and colon starts are adopted. |
| T2 B, proclisis list complete | ADOPT | The five pronouns stay. |
| T1 B6, T2 B (gerund after other verbs) | ADOPT CHANGED | Ficar, continuar and andar, gerund directly next. *Fica passando a ponte* is European, so it is exempt. |
| T1 B7, *por favor, me* | ADOPT | Sentence start only. |
| T1 B7, T2 B blocking 2 (*pode me ajudar*) | ADOPT | With "nos": the contraction is never followed by a word in -r. |
| T1 B7, T2 B note 2 (*tinha me dito*) | ADOPT CHANGED | T2's closed list of irregular participles. |
| T1 B7, T2 B blocking 4 (*Por que você*, *por quê*) | ADOPT CHANGED | Articles added (*Por que o Tom…*). *Por que esperas* stays legal. |
| T1 B7, T2 B blocking 3 (*O que você quer?*) | ADOPT CHANGED | After "o que", two more words at most, because *O que ele disse é verdade?* is European. "Quando" is out. |
| T1 B7, *com você* | ADOPT | The standard to teach is *consigo*. *Com vocês* is not touched. |
| T1 B7, *para você* at clause end | ADOPT | Rewritten without lookahead. |
| T1 B7, *você* mixed with *te/teu* | REJECT | *Não te trato por você* is European, and RE2 cannot exclude it. |
| T1 B7, T2 B blocking 5 (*todo mundo*) | ADOPT | No European use. |
| T1 B7, T2 B notes 6, 7, 9 and T2 E3 first part (*chegar em casa*, *café da manhã*, *celular*) | ADOPT | The adjective in *divisão celular* is safe. |
| T1 B7, *banheiro* | ADOPT CHANGED | Goes on the word list; "lifeguard" is negligible in Tatoeba. |
| T1 B7, *o cara* | ADOPT CHANGED | Lists what may follow, so *um cara de pau* and *um cara a cara* are safe. |
| T1 B7, *carteira de motorista*, *assistir TV* | ADOPT | No European use. |
| T1 B8, T2 E5 (accents in code) | ADOPT | Already met by Go and `\pL`. Never strip accents. |
| T1 B9, T2 B (*você* + informal context) | ADOPT CHANGED | Only word order and clause-end prepositions are used. |
| T2 B note 1 (*Tom, me ajude*) | ADOPT | Portugal uses enclisis here. |
| T2 B note 4 (*vi ele*) | ADOPT CHANGED | Clause end only: *Quando o vi ele estava a dormir* is European. |
| T2 B note 5 (*deixa eu*) | ADOPT | No European use. |
| T2 B note 8 (*final de semana*) | ADOPT CHANGED | Without the lookahead; the loss is nil. |
| T2 B note 10 (*bater papo*, *toda vez que*, *carteira de motorista*, *Meu nome é*) | ADOPT | All four are safe. |

I also added a few phrases neither teacher listed: *Tom me disse*, *Meu pai me disse*, *Ele se chama*, *quer se casar*, *dirigir o carro*, *suco de laranja*, *controle remoto*, *Que legal*.

### Filing rule

| Point | Decision | Reason |
|---|---|---|
| T1 C1, T2 C3 (*a/ao* + infinitive) | ADOPT | Never filed as the noun. |
| T1 C2, T2 C1 (agreement) | ADOPT | The most valuable condition of all. |
| T1 C3, T2 C3 (*o, a, os, as* as pronouns) | ADOPT CHANGED | Always blocked after não, que etc.; after a preposition only before an infinitive, so *para a compra* survives. |
| T1 C4, T2 C5 (function words) | ADOPT | Lists merged, with a few more added. |
| T2 C5 (fixed frames for *para, como, nada*) | LATER | *Não como o pai* breaks the frame; hand-pick these examples. |
| T1 C5 (pronoun after a preposition) | ADOPT | *Falei com ele sobre…* |
| T1 C6 (*nos*) | REJECT | Agreement and the pronoun condition make it safe. |
| T1 C6, T2 C2 (*outro, muito, pouco, todo*) | ADOPT CHANGED | Out: outro, outra, muito, pouco and all forms of todo. The plurals of muito and pouco stay: a plural noun cannot be confused with a 3rd-person verb. |
| T2 C2 (*este, esse, aquele*) | REJECT | *Esta casa* is too useful. *Era, são, vale* are never filed, which removes the problem cases. |
| T2 C3 (*cada um vale*; *a minha era*) | ADOPT | One condition, plus the never-filed list. |
| T1 C7 (*vosso, neste, algum, com…*) | ADOPT | Prepositions only before non-infinitives. |
| T2 C6 nounAfter | ADOPT CHANGED | *Boa* and *nova* are out: they often follow the noun (*A loja nova fecha*). |
| T1 C8, T2 C4, T2 C6 verbAfter | ADOPT CHANGED | *Também* is removed; *já* is restricted; quem, ninguém, alguém, onde, isto, isso, aquilo are added. |
| T2 C4 (pronoun after a hyphen) | ADOPT | *Diz-me como* is no signal. |
| T2 C7 (*Gosto de* at the start) | ADOPT | Only *gosto* is ambiguous. |

### Tags and other risks

| Point | Decision | Reason |
|---|---|---|
| T1 D1, T2 E1 (keep tag and old spelling) | ADOPT | A keep tag never saves *acção*. |
| T1 D2, T2 D1–D3 (tag names) | ADOPT | Lists merged, compared after normalising. |
| T1 D3, T2 D4 (bare *Portugal, Brasil*) | ADOPT | Not used; they may mark the topic. |
| T1 D4, T2 D5 (both kinds of tag) | ADOPT CHANGED | T1 wins: run the markers. A sentence valid in both varieties shows none. |
| T1 D5, T2 D6 (quality tags) | ADOPT | Drop them. |
| T1 E1, T2 E6 (rank by European evidence) | LATER | First follow-up issue. A sentence without markers is usually also correct in Portugal. |
| T1 E3, T2 D7 (owner as evidence) | LATER | Same issue; the strongest signal we have. |
| T1 E2, T2 E7 (limit *você*) | LATER | Part of ranking. |
| T1 E4, T2 E8 (missing article) | LATER | Rank lower, never drop. |
| T1 E5, T2 E4 (shared words with a Brazilian meaning) | ADOPT CHANGED | Add these lemmas to the teacher review whatever their frequency: fato, apelido, propina, camisola, rapariga, bicha, terno, legal, tela, grama, suco, dirigir, pegar, peão, sítio, concreto. Show no examples for them before that. |
| T1 E6, T2 E9, T2 E10 (reviewer checklist) | ADOPT | For the reviewers, not the filter. |
| T2 E11 (audio) | LATER | Belongs to the audio issue; the principle is right. |
| T2 E12 (random sample) | ADOPT | See part 3. |

## 2. Final values

```json
{
  "proclisis": ["me", "te", "lhe", "lhes", "vos"],
  "subjectProclisis": {
    "enabled": true,
    "subjects": ["eu", "tu", "ele", "ela", "nós", "eles", "elas", "você", "vocês", "a gente"],
    "objects": ["me", "te", "lhe", "lhes"],
    "conditionalObjects": {
      "nos": "only if every dictionary entry of the next word is a verb, and the word does not end in -s or ends in -mos (Ele nos ajudou, Nós nos vemos; not: Eu nos sábados)"
    },
    "position": "sentence start only; subject, object and verb form directly adjacent"
  },
  "progressive": {
    "window": 3,
    "verbs": [
      {"lemma": "estar", "gerundMustBeNext": false},
      {"lemma": "ficar", "gerundMustBeNext": true},
      {"lemma": "continuar", "gerundMustBeNext": true},
      {"lemma": "andar", "gerundMustBeNext": true}
    ],
    "triggerForms": "all forms including the infinitive, but never the gerund (estando, ficando, continuando, andando)",
    "extraFormsOfEstar": ["tô", "tou", "tá", "tás", "tamos", "tava", "tavas", "távamos", "tavam"],
    "notFormsOfEstar": ["estada", "estadas", "estados", "tão"],
    "conditionalForms": {"estado": "only directly after a form of ter or haver"},
    "exemptions": ["ficar sabendo", "ficar passando", "ficar virando"],
    "exemptionsNote": "each applies to every form of ficar",
    "stopWords": ["que", "quando", "e", "mas", "ou", "porque", "enquanto", "como"],
    "stopForms": ["any form of ir, including the infinitive", "any form of vir, except when it is itself the gerund being tested", "a + infinitive"],
    "ignoreGerundIf": ["it is capitalised", "it directly follows an article, a possessive or a preposition (alone or contracted)"],
    "gerundWithPronoun": "fazendo-o, sentindo-me count as gerunds",
    "hyphenatedCompounds": "one word: bem-estar is not a form of estar"
  },
  "phrases": [
    {"pattern": "^de fato,", "why": "'in fact'; Portugal: de facto"},
    {"pattern": "\\pL+, de fato,", "why": "'in fact' between commas; Portugal: de facto"},
    {"pattern": "fatos? de (?:não|eu|ele|ela|eles|elas|nós|você|vocês|ser|estar|ter|haver|existir|poder)", "why": "'the fact of'; Portugal: o facto de"},
    {"pattern": "o fato é que", "why": "Portugal: o facto é que"},
    {"pattern": "é fato que", "why": "Portugal: é facto que, é um facto que"},
    {"pattern": "fatos? (?:científicos?|consumados?)", "why": "Portugal: facto científico, facto consumado"},
    {"pattern": "basead[oa]s? em fatos", "why": "Portugal: baseado em factos"},
    {"pattern": "\\pL*[êô][mn][aeiouáéíóúâêôãõ]\\pL*", "why": "Brazilian accent before m/n (econômico, gênero, Antônio); Portugal: ó, é. Exceptions are in neverMarkers"},
    {"pattern": "^por favor,? (?:me|te|lhe|lhes) \\pL+", "why": "Portugal: Por favor, ajude-me"},
    {"pattern": "^\\pL+, (?:me|te|lhe|lhes) \\pL+", "why": "Tom, me ajude; Portugal: Tom, ajuda-me"},
    {"pattern": "^nos (?:vemos|encontramos|conhecemos|divertimos|casamos|mudamos|falamos)", "why": "Portugal: Vemo-nos"},
    {"pattern": "^(?:o |a )?(?:tom|mary|maria|john|joão) (?:me|te|lhe|lhes) \\pL+", "why": "Tom me disse; Portugal: O Tom disse-me"},
    {"pattern": "^(?:o |a )?(?:meu|minha|teu|tua|seu|sua|nosso|nossa) (?:pai|mãe|irmão|irmã|filho|filha|avô|avó|tio|tia|marido|mulher|amigo|amiga|chefe|professor|professora) (?:me|te|lhe|lhes) \\pL+", "why": "Meu pai me disse; Portugal: O meu pai disse-me"},
    {"pattern": "^(?:ele|ela|eles|elas|você|vocês) se (?:chama|chamam|chamava|chamavam|casou|casaram|sentou|sentaram|levantou|levantaram|esqueceu|esqueceram|lembra|lembram|lembrou|apaixonou|machucou|arrependeu)", "why": "Ele se chama; Portugal: Ele chama-se. Closed list, because 'se' can mean 'if'"},
    {"pattern": "(?:vou|vais|vai|vamos|vão|ia|iam|posso|podes|pode|podemos|podem|podia|podiam|poderia|poderiam|quero|queres|quer|queremos|querem|queria|queriam|devo|deves|deve|devemos|devem|devia|deviam) (?:me|te|lhe|lhes|nos) \\pL+r", "why": "pode me ajudar; Portugal: pode ajudar-me, pode-me ajudar"},
    {"pattern": "(?:vai|vão|pode|podem|quer|querem|deve|devem) se (?:casar|arrepender|divertir|tornar|machucar)", "why": "quer se casar; Portugal: quer casar-se. Closed list, because 'se' can mean 'if'"},
    {"pattern": "(?:tenho|tens|tem|temos|têm|tinha|tinhas|tínhamos|tinham|havia|haviam) (?:me|te|lhe|lhes) (?:\\pL+[ai]do|dito|visto|feito|posto|escrito|aberto|ganho|pago)", "why": "tinha me dito; Portugal: tinha-me dito"},
    {"pattern": "^por que (?:você|vocês|eu|tu|ele|ela|eles|elas|nós|não|o|a|os|as|tom|todo)", "why": "Portugal: Porque não...?, Porque é que ele...?"},
    {"pattern": "por quê", "why": "Portugal: porquê"},
    {"pattern": "^o que (?:você|vocês|eu|tu|ele|ela|eles|elas|nós) \\pL+(?: \\pL+)?\\?", "why": "Portugal: O que é que ele quer? At most two words, because 'O que ele disse é verdade?' is European"},
    {"pattern": "^(?:onde|aonde|de onde|como|quanto|quantos|quantas|quem) (?:você|vocês|eu|tu|ele|ela|eles|elas|nós) \\pL[^,;:?]*\\?", "why": "Onde você mora?; Portugal: Onde mora?, Onde é que você mora?"},
    {"pattern": "com você", "why": "Portugal: consigo"},
    {"pattern": "(?:a|de|em|para|sem) você(?:[.,;:!?…]|$)", "why": "Portugal: si after a preposition. Clause end only (para você ver is European)"},
    {"pattern": "(?:amo|vi|vejo|conheço|conheci|encontrei) (?:você|ele|ela|eles|elas)(?:[.,;:!?…]|$)", "why": "subject pronoun as object; Portugal: vi-o, amo-a"},
    {"pattern": "deix[ae] eu", "why": "Portugal: deixa-me"},
    {"pattern": "todo mundo", "why": "Portugal: toda a gente, todo o mundo"},
    {"pattern": "toda vez que", "why": "Portugal: sempre que, cada vez que"},
    {"pattern": "^meu nome é", "why": "Portugal: O meu nome é, Chamo-me"},
    {"pattern": "^que legal", "why": "'how cool'; Portugal: Que giro, Que fixe"},
    {"pattern": "café da manhã", "why": "Portugal: pequeno-almoço"},
    {"pattern": "(?:final|finais) de semana", "why": "Portugal: fim de semana"},
    {"pattern": "(?:telefone|o|um|meu|teu|seu|nosso|no|do|ao|pelo|num|este|esse|aquele|neste|nesse) celular", "why": "noun; Portugal: telemóvel. The adjective (divisão celular) is not matched"},
    {"pattern": "(?:telefones|os|uns|meus|teus|seus|nossos|nos|dos|aos|pelos|estes|esses|aqueles) celulares", "why": "noun; Portugal: telemóveis"},
    {"pattern": "(?:o|os|um|uns|do|ao|esse|esses|este|estes|aquele|aqueles|nenhum) caras?(?: (?:que|é|era|foi|está|estava|não|mais|do|da|com|muito|legal|tem|disse|se)|[.,;:!?…]|$)", "why": "'guy'; Portugal: tipo, gajo. 'um cara de pau' is not matched"},
    {"pattern": "(?:a|as|uma|umas|da|das|na|nas|à|às|pela|pelas|minha|tua|sua|nossa|esta|essa|aquela|cada|de|em|duas) equipes?", "why": "Portugal: equipa. A phrase, because equipe is also a form of equipar"},
    {"pattern": "(?:o|os|um|uns|do|dos|ao|aos|faixa de) pedestres?", "why": "noun; Portugal: peão, passadeira. 'percurso pedestre' is not matched"},
    {"pattern": "carteira de (?:motorista|habilitação|identidade)", "why": "Portugal: carta de condução, cartão de cidadão"},
    {"pattern": "assist\\pL+ (?:tv|tevê|televisão|(?:o|um|este|esse) (?:filme|jogo|programa))", "why": "Portugal: ver televisão, assistir a um filme"},
    {"pattern": "cheg\\pL+ em casa", "why": "Portugal: chegar a casa"},
    {"pattern": "bat\\pL+ (?:um )?papo", "why": "Portugal: conversar"},
    {"pattern": "bate-papos?", "why": "Portugal: conversa"},
    {"pattern": "dirig\\pL+ (?:o |um |meu |teu |seu |este |esse )?carros?", "why": "Portugal: conduzir, guiar"},
    {"pattern": "sucos? de (?:laranja|maçã|uva|limão|tomate|frutas?|abacaxi)", "why": "Portugal: sumo"},
    {"pattern": "controles? remotos?", "why": "Portugal: comando, telecomando"},
    {"pattern": "nova york", "why": "Portugal: Nova Iorque"}
  ],
  "brazilianWords": [
    "ônibus", "trem", "trens", "metrô", "bonde", "caminhão", "caminhões", "caminhoneiro", "caminhonete", "carona", "pedágio",
    "aeromoça", "aterrissar", "aterrissagem", "decolar", "decolagem",
    "banheiro", "geladeira", "xícara", "mamadeira", "xampu", "garçom", "garçons", "garçonete", "açougueiro", "encanador", "faxineira",
    "bebê", "mamãe", "papai", "cadê", "marrom", "câncer", "aids", "fumante", "terremoto",
    "esporte", "esportivo", "esportista", "gol", "gols", "goleiro", "zagueiro", "escanteio", "torcedor",
    "usuário", "mídia", "registro", "registrar", "contato", "contatar", "aluguel", "aluguéis", "loteria", "bilheteria", "aposentadoria",
    "planejar", "planejamento", "gerenciar", "gerenciamento", "parabenizar", "estresse", "estressar", "estressado", "estressante", "xingar",
    "maquiagem", "maquiar", "porcentagem", "seção", "seções",
    "úmido", "umidade", "sutil", "sutis", "anistia", "indenizar", "indenização", "conosco",
    "purê", "judô", "caratê", "crochê", "guichê",
    "quatorze", "dezesseis", "dezessete", "dezenove", "bilhão", "bilhões", "trilhão", "trilhões",
    "Moscou", "Amsterdã", "Irã", "Teerã", "Vietnã", "Cingapura", "Copenhague", "Madri", "Bagdá", "Islã", "Groenlândia", "Iugoslávia", "iugoslavo",
    "polonês", "canadense", "israelense", "tcheco", "Tchecoslováquia"
  ],
  "neverMarkers": [
    "facto", "factos", "contacto", "contactos", "contactar", "pacto", "pactos", "impacto", "impactos", "secção", "secções",
    "ficção", "convicção", "convicções", "opção", "opções", "corrupção", "dicção", "intersecção",
    "sector", "sectores", "sectorial", "espectador", "espectadores", "espectadora", "telespectador", "telespectadores",
    "expectativa", "expectativas", "característica", "características", "característico", "característicos", "caracterizar",
    "infeccioso", "infecciosa", "infecciosos", "infecciosas",
    "subtil", "subtis", "húmido", "húmida", "humidade", "amnistia", "indemnizar", "indemnização", "connosco",
    "estômago", "estômagos", "fêmea", "fêmeas", "sêmola", "sêmolas", "sêmea", "sêmeas", "êmulo", "êmulos", "cômoro", "cômoros", "dêmos", "Jérôme",
    "trem de aterragem", "trens de aterragem", "trem de cozinha", "trens de cozinha",
    "abacaxi", "abacaxis", "caipirinha", "caipirinhas", "cachaça", "samba", "sambas", "favela", "favelas", "capoeira", "feijoada", "forró",
    "açaí", "guaraná", "maracujá", "caju", "mandioca", "tapioca", "piranha", "capivara", "carioca", "paulista", "gaúcho", "candomblé"
  ],
  "keepTags": [
    "European Portuguese", "Portuguese from Portugal", "Portuguese (Portugal)", "Portuguese (European)", "Portugal Portuguese",
    "Continental Portuguese", "Iberian Portuguese", "pt-PT", "português europeu", "português de Portugal", "português (Portugal)", "português lusitano"
  ],
  "brazilTags": [
    "Brazilian Portuguese", "Portuguese from Brazil", "Portuguese (Brazil)", "Portuguese (Brazilian)", "Brazil Portuguese",
    "pt-BR", "ptbr", "português brasileiro", "português do Brasil", "português (Brasil)"
  ],
  "tagRules": {
    "compare": "ignore case and accents; treat hyphen, underscore and space as equal; ignore brackets",
    "keepTagOverrides": ["Brazilian words", "brazilianWords", "progressive", "proclisis", "subjectProclisis", "phrases"],
    "keepTagDoesNotOverride": "a word whose every entry is BR or pre1990, with at least one pre1990 entry (acção, óptimo, recepção): drop",
    "brazilTagOnly": "drop",
    "bothKinds": "ignore both tags and apply all markers",
    "neverUsedAsVarietyTags": ["Portugal", "Brazil", "Brasil"],
    "dropWhateverElse": ["@change", "@check", "@delete", "@needs native check"]
  },
  "nounAfter": [
    "o", "a", "os", "as", "um", "uma", "uns", "umas",
    "do", "da", "dos", "das", "no", "na", "nos", "nas", "ao", "à", "aos", "às", "pelo", "pela", "pelos", "pelas", "num", "numa", "dum", "duma",
    "este", "esta", "estes", "estas", "esse", "essa", "esses", "essas", "aquele", "aquela", "aqueles", "aquelas",
    "neste", "nesta", "nestes", "nestas", "nesse", "nessa", "nesses", "nessas", "naquele", "naquela", "naqueles", "naquelas",
    "deste", "desta", "destes", "destas", "desse", "dessa", "desses", "dessas", "daquele", "daquela", "daqueles", "daquelas",
    "meu", "minha", "meus", "minhas", "teu", "tua", "teus", "tuas", "seu", "sua", "seus", "suas",
    "nosso", "nossa", "nossos", "nossas", "vosso", "vossa", "vossos", "vossas",
    "algum", "alguma", "alguns", "algumas", "nenhum", "nenhuma", "qualquer", "cada",
    "muita", "muitos", "muitas", "pouca", "poucos", "poucas", "vários", "várias",
    "outros", "outras", "noutro", "noutra", "noutros", "noutras", "bom", "dois", "duas", "três",
    "em", "de", "com", "sem", "por", "para"
  ],
  "verbAfter": [
    "eu", "tu", "ele", "ela", "nós", "vós", "eles", "elas", "você", "vocês",
    "não", "nunca", "já", "me", "te", "se", "lhe", "lhes", "vos",
    "quem", "ninguém", "alguém", "onde", "isto", "isso", "aquilo"
  ],
  "neverFiledByContext": [
    "como", "para", "sobre", "entre", "nada", "fora", "cedo", "caso", "conforme", "segundo", "salvo", "visto", "logo", "cerca",
    "pelo", "pela", "pelos", "pelas", "deste", "destes", "desse", "desses", "disto",
    "era", "eras", "são", "vão", "vale"
  ],
  "filingConditions": [
    "The signal word stands directly before the word, with no punctuation between. A pronoun joined by a hyphen (diz-me, viu-o) is never a signal.",
    "Noun, agreement: at least one non-verb entry must match the signal word in gender and number. cada, qualquer: singular only. três: plural only. em, de, com, sem, por, para: no agreement needed.",
    "Noun, infinitives: never file an infinitive as the noun after a, ao, em, de, com, sem, por, para.",
    "Noun after o, a, os, as, nos: do not file if the word before the signal is não, nunca, já, também, só, ainda, sempre, talvez, que, quem, se, quando, onde, como, porque, enquanto, ninguém, alguém, tudo, or a subject pronoun (eu, tu, ele, ela, nós, vós, eles, elas, você, vocês).",
    "Noun after o, a, os, as: do not file an infinitive if the word before the signal is a preposition (sem o saber, para o jantar).",
    "Noun after um, uma: do not file if the word before the signal is cada.",
    "Verb, agreement: eu = 1st singular; tu = 2nd singular; ele, ela, você, quem, ninguém, alguém, isto, isso, aquilo = 3rd singular; nós = 1st plural; vós = 2nd plural; eles, elas, vocês = 3rd plural. não, nunca, já, onde, me, te, se, lhe, lhes, vos: any person.",
    "Verb: ele, ela, nós, vós, eles, elas, você, vocês, quem, ninguém, alguém, isto, isso, aquilo do not count directly after a, de, para, com, por, sem, em, sobre, entre, contra, até, desde, perante.",
    "Verb after já: only if já starts the sentence or directly follows a subject pronoun.",
    "Extra verb signal: a form directly followed by a hyphen and me, te, se, o, a, os, as, lhe, lhes, nos or vos is the verb (falta-me, conta-lhe).",
    "Extra verb signal: gosto at the start of a sentence, followed by de or muito de, is the verb.",
    "fato, fatos: file as 'suit' only if the sentence also has a clothing signal: de banho, de treino, de mergulho, de macaco, de gala, de cerimónia, por medida, às riscas, gravata, camisa, casaco, calças, sapatos, alfaiate, lavandaria, a colour, or a form of vestir, despir, usar, comprar, engomar.",
    "Words in neverFiledByContext are never filed by any of these rules; they get hand-picked examples.",
    "In every other case, do not file."
  ]
}
```

**What the builder must guarantee for these values to work:**

- **Sentence start (`^`):** the start of the text, or after . ! ? … or a colon or an opening quotation mark when the next letter is a capital. An opening quotation mark or dash may stand before the word.
- **Sentence parts:** each part keeps its final punctuation, because the question patterns need the `?`.
- **neverMarkers:** they cancel the dictionary rule and the ê/ô phrase for that word. The two-word entries protect the *trem* inside them. Forms ending in *-ámos* are never markers either.
- **brazilianWords:** an inflected form counts when every lemma it leads to is on this list or is labelled BR or pre1990. *Polonesa*, also a dance, therefore stays safe if the dictionary has that entry.
- **Unicode:** normalise the text to NFC and never strip accents.

## 3. BLOCKING for a later round

1. **Real tag names.** The build lists every tag that mentions a variety or a check, and I confirm the tag lists against it. Until then they are guesses.
2. **Words that fire the dictionary rule.** The build lists the 300 words that drop the most sentences, each with its label and one example. A teacher marks the wrong ones, which go into neverMarkers.
3. **Random sample before release.** A teacher reads 200 kept and 200 dropped sentences, drawn from words beyond the first 1,500. They also read 10 hits per phrase, and any phrase that drops a correct, ordinary European sentence is narrowed or removed.

Ranking by European evidence and by owner does not block the filter. It should be the first follow-up issue, because nobody reviews the words beyond the first 1,500.
