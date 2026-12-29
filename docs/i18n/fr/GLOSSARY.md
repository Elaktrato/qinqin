# French glossary (qinqin, fr)

Standard metropolitan French (`fr`, the French of France) as French software writes it: Google, Apple, Mozilla and
Duolingo in French. Friendly, plain and short; no anglicisms where a usual French word exists, but no Québec forms
either (no « courriel », « téléverser », « clavarder »). The typical reader is a French speaker who learns Japanese,
Chinese, Korean or another language, often on a phone.

## Address, verb forms, case

- The learner is **vous** everywhere, mails included. Never « tu ».
- **Buttons, menu items, tabs, actions:** the **infinitive**: Enregistrer, Annuler, Supprimer, Ajouter une carte,
  Commencer, Continuer, Fermer, Se connecter.
- **Instructions in prose:** the vous imperative: Saisissez votre mot de passe. Choisissez un paquet. Réessayez.
  No « Veuillez » outside mails.
- **Status messages:** a noun for ongoing work (Chargement…, Enregistrement…, Envoi…, Vérification…), a past
  participle or a short sentence for results (Enregistré. Paquet supprimé. Mot de passe modifié.).
- **Sentence case** in titles, buttons and tabs: Paramètres du compte, not Paramètres Du Compte.
- **Gender:** never the point médian (utilisateur·rice) and never « (e) ». Prefer epicene nouns (la personne, les
  membres, l’administration, les admins) and avoid participles that agree with « vous » or a person: « Vous êtes
  connecté » → « Connexion réussie » ; « Êtes-vous sûr ? » → « Voulez-vous vraiment … ? ».

## Plurals (important)

The app's check demands **exactly three branches: `one`, `many`, `other`**.

- `one`: 0, 1 and fractions below 2 (0,5 ; 1,5). **0 takes the singular**: « 0 carte ».
- `many`: one million and its multiples (1 000 000, 2 000 000 …): the noun takes **de**: « 1 million de cartes ».
- `other`: everything else (2, 3, 1 000 …): plural.

`{count, plural, one {# carte} many {# de cartes} other {# cartes}}`
`{count, plural, one {# jour} many {# de jours} other {# jours}}`
`{count, plural, one {# carte ajoutée} many {# de cartes ajoutées} other {# cartes ajoutées}}`
`{count, plural, one {# nouveau mot} many {# de nouveaux mots} other {# nouveaux mots}}`

When `#` is directly followed by the noun, `many` is `# de <plural>`; when it is not (« Total : # »), copy `other`.
Agreement (adjectives, participles, verbs) happens inside each branch. **If the English `one` branch has no `#`**
(« a card », « One card left »), keep `#` in French anyway, because `one` also covers 0: `one {# carte restante}`,
not `one {Une carte restante}` (that would show for 0). A `=0` branch the English has stays, translated, in addition
to the three; then `one` may drop `#` only if the English has both `=0` and `=1`.

## Arguments

- `{name}`, `{deck}`, `{title}`, `{group}`, `{book}` … arrive as fixed strings. Never put an article or « de » with
  elision in front of them (« de {deck} » breaks on « Anglais », « l’{deck} » is impossible). Use **apposition with a
  noun** and quotes: « le paquet « {deck} » », « dans le groupe {group} », or a **colon**: « Paquet : {deck} ».
- `{language}` arrives as a French language name, **lowercase, without article** (« japonais »). Safe frames:
  « en {language} » (« Mots en japonais »), « Langue : {language} », « langue d’étude : {language} ». Never
  « le {language} », « du {language} », « de l’{language} », and never start a sentence with `{language}` (it is
  lowercase). « {language} words » → « mots en {language} ».
- **People:** `{name}` may be anyone. Use the passé composé with *avoir* or a noun: « {name} a rejoint le groupe »,
  « Demande envoyée à {name} », never « {name} est inscrit(e) ». Not « votre ami {name} »: just « {name} ».
- `{count}` outside a plural (« {count} / {total} ») stays as it is. Dates, numbers and durations arrive formatted.

## Typography (exact rules)

- **Narrow no-break space U+202F** before `;` `!` `?` and before `%` (« 50 % »): `Réessayer ?` = `Réessayer\u202F?`.
- **No-break space U+00A0** before `:` and **inside « »**: `«\u00A0Enregistrer\u00A0»`, `Langue\u00A0: {language}`.
  Also between a number and its unit in text (« 3 jours ») when written literally. The same spaces apply when the
  mark follows a placeholder: `{name}\u202F?`, `{label}\u00A0: {value}`.
- **Quotes:** « … » for a button, screen, setting or feature named in running text: cliquez sur « Enregistrer ».
  Nested quotes: “…” inside « … ». The English “…” become « … ».
- **Settings paths:** one pair of guillemets with arrows: « Paramètres → Compte », « Paramètres → Administration du
  serveur → E-mail ».
- **Apostrophe:** always the typographic ’ (U+2019), never `'`: l’application, aujourd’hui.
- **Ellipsis:** one `…` character, no space before it (Chargement…).
- **Dashes:** a spaced en dash ` – ` for a spaced dash in prose; ranges unspaced (1–5).
- **Capitals keep their accents:** État, À propos, Échap.
- The ` · ` separator of stats rows stays ` · `.
- **Keyboard keys** (French AZERTY labels): Maj, Entrée, Retour arrière, Espace, Échap, Tab, Ctrl, Alt, Suppr.
- Numbers arrive pre-formatted (« 1 234,5 »); never add separators to an argument.

## Keep exactly

Every placeholder, every ICU construct (translate only branch text; never the keywords `one`/`many`/`other`/`=0`
or `select` values), `#`, `<tag>…</tag>`, Markdown, `\n`, URLs, and brand, product, pack, dictionary, font and licence
names: qinqin, FSRS, Anki, PWA, XP, HSK, JLPT, TOCFL, TOPIK, OCR, CSV, JSON, URL, API, SMTP, OIDC, S3, WebAuthn,
CC BY-SA, CC-CEDICT, JMdict, Kokoro, Piper … A `select` keeps all its branches, `other` included.

## Short labels

Phone tab bar and buttons have little room: take the shortest natural form (Stats, Plus, Lire, Accueil, OK).
Drop articles and possessives in labels where the context says it (« Supprimer » on a deck’s menu). No abbreviations
with a period (no « Vocab. »).

## General phrases

| English | French |
|---|---|
| Loading… / Saving… / Sending… / Checking… / Deleting… | Chargement… / Enregistrement… / Envoi… / Vérification… / Suppression… |
| Saved. / Deleted. / Copied. | Enregistré. / Supprimé. / Copié. |
| Could not save. (Could not X.) | Impossible d’enregistrer. (Impossible de X.) |
| Try again. / Retry (button) | Réessayez. / Réessayer |
| Something went wrong. / That did not work. | Une erreur s’est produite. / Cela n’a pas fonctionné. |
| Are you sure? | Voulez-vous vraiment continuer ? (or « … vraiment supprimer ce paquet ? ») |
| Optional / Required | Facultatif / Obligatoire |
| On / Off (state) · Turn on / Turn off | Activé / Désactivé · Activer / Désactiver |
| Yes / No · OK · Done | Oui / Non · OK · OK (button) ; Terminé (state) |
| Learn more / See all / Not now | En savoir plus / Tout afficher / Plus tard |
| Back / Next / Previous / Close / Cancel | Retour / Suivant / Précédent / Fermer / Annuler |
| Undo (toast) | Annuler |
| tap/click (in prose) / type | appuyez sur, cliquez sur (« appuyez » works for both) / saisissez |

## E-mail

**e-mail**, as Google France: un e-mail, des e-mails, l’adresse e-mail, envoyer un e-mail, « Paramètres → E-mail ».
Never « courriel », « mail » or « mél ».

## Terms (use these every time)

**Flashcards and scheduling.** card la carte · flashcards les cartes · deck le paquet (as Anki FR) · note (Anki note)
la note · review (noun/verb) la révision / réviser · due à réviser (« 3 à réviser ») ; due date column « Prochaine
révision » · overdue en retard · new / learning / young / mature / mastered nouvelle / en apprentissage / jeune / mûre
/ maîtrisée (stats labels: Nouvelles, En apprentissage, Jeunes, Mûres, Maîtrisées) · stage l’étape · lapse l’oubli ·
leech la carte problématique (the literal tag value “leech” stays « leech ») · interval l’intervalle · stability /
difficulty la stabilité / la difficulté · recall (retention figure) la rétention · forecast les prévisions · schedule /
scheduling la planification · Again / Hard / Good / Easy À revoir / Difficile / Bien / Facile · grade (verb/noun)
évaluer / la réponse · suspend / unsuspend suspendre / réactiver · bury / buried reporter à demain / reportée · cram la
révision intensive · review ahead réviser en avance · reset (schedule, setting) réinitialiser · optimise (FSRS)
optimiser · weight le poids · tag l’étiquette · card browser « Parcourir les cartes » · filter / saved filter le filtre
/ le filtre enregistré · memory score le score de mémorisation · hint l’indice · I know this (button) Je connais.

**Card types** (study.cardType.*): Vocab Vocabulaire · Reverse Inverse · Cloze Texte à trous · Listening Écoute ·
Dictation Dictée · Speaking Oral · Read the sentence Lire la phrase · Word Salad Salade de mots · Tone Tons ·
Writing Écriture. `{kind} card` = carte « {kind} ». **Session tasks** (infinitive): Recognise Reconnaître · Recall
Retrouver · Fill the gap Compléter · Listen Écouter · Listen and type Écouter et écrire · Build the sentence Construire
la phrase · Say it Prononcer · Tones Tons · Write Écrire. tile (Word Salad) l’étiquette de mot → short « le mot ».

**Starter.** Starter mode le mode Premiers pas · Starter words les mots de départ · starter deck le paquet de départ ·
level deck le paquet de niveau · ready-made decks les paquets prêts à l’emploi · shared deck le paquet partagé.

**Motivation.** streak la série (« 5 jours d’affilée ») · goal / daily goal l’objectif / l’objectif quotidien · XP XP ·
level (XP) le niveau · milestone le palier · challenge le défi · stats les statistiques (label « Stats ») · heatmap la
carte d’activité · activity l’activité · achievement le succès · vacation / time off les vacances / « Pauses ».

**Languages and dictionary.** workspace l’espace de travail · study language la langue d’étude · interface language la
langue de l’interface · meaning language la langue des traductions · explanation language la langue des explications
· dictionary le dictionnaire · entry l’entrée · headword le mot-vedette · word le mot · character (CJK, and text length) le caractère ·
reading (of a word) la lecture (on/kun: lecture on / lecture kun) · romanisation la romanisation · gloss / meaning /
sense la traduction / le sens / l’acception · lookup / look up la recherche / rechercher (history: l’historique des
recherches) · popup la fenêtre contextuelle · stroke order / stroke l’ordre des traits / le trait · radical le radical ·
component le composant · writing pad la zone d’écriture · pitch accent l’accent de hauteur · tone / tone sandhi / tone
pair le ton / le sandhi tonal / la paire de tons · measure word (Chinese) and counter (Japanese) le classificateur ·
conjugation la conjugaison · part of speech la catégorie grammaticale · word family la famille de mots · sayings
(title) Expressions ; « Toutes les expressions et proverbes » · phrasebook le guide de conversation · collocations les
collocations · example sentence la phrase d’exemple · own sentence votre phrase · frequency list la liste de fréquence ·
look-alike characters les caractères ressemblants · mastery map / character map la carte de maîtrise / la carte des
caractères · memory hook / mnemonic le moyen mnémotechnique · note (learner’s own) la note · Simplified / Traditional
Simplifié / Traditionnel · Scripts (trainer) Écritures · ruby / furigana le ruby / les furigana · shadowing le shadowing.

**Learning areas.** sentence la phrase · grammar point / pattern le point de grammaire / la structure · lesson / course
/ unit la leçon / le cours / l’unité · section exam / unit test l’examen de section / le test d’unité · placement test /
level check le test de niveau / le point sur le niveau · levels Débutant / Élémentaire / Intermédiaire / Avancé ·
Reader (feature) le Lecteur · read (nav) Lire · feed le flux · graded readers les lectures graduées · book / chapter le
livre / le chapitre · library la bibliothèque · highlight / bookmark le surlignage, surligner / le signet · journal le
journal · journal AI review la relecture (button « Faire relire »; never « révision ») · correction la correction ·
follow-up question la question de suivi · AI l’IA · conversation partner le partenaire de conversation · study buddy
(mascot) la mascotte · practice (area / button) Entraînement / S’entraîner · drill l’exercice · dictation la dictée ·
translation la traduction · exam / practice exam l’examen / l’examen blanc · mistake notebook le carnet d’erreurs ·
study plan / target / pace le plan d’étude / l’objectif / le rythme · session (study) la séance · focus session la
séance ciblée · weak spots les points faibles.

**Community.** group le groupe · member le membre · friend l’ami (feature « Amis »; never with `{name}`) · friend
request la demande d’ami · invite / invite link inviter, l’invitation / le lien d’invitation · nudge le clin d’œil
(« Envoyer un clin d’œil ») · cheer encourager / les encouragements · assignment le devoir · comment le commentaire ·
upvote voter / le vote · report (moderation) signaler / le signalement · Report a problem Signaler un problème · block
/ unblock bloquer / débloquer · moderator la modération (« Masqué par la modération ») · announcement l’annonce ·
dismiss (banner) masquer ; (a correction, suggestion) ignorer.

**Account and security.** settings les Paramètres (Google/Android FR; never « Réglages ») · account le compte ·
profile le profil · password le mot de passe · passkey la clé d’accès · two-step sign-in / two-factor la validation en
deux étapes · recovery code le code de récupération · authenticator app l’application d’authentification · sign in /
sign out / sign up se connecter, la connexion / se déconnecter / s’inscrire, l’inscription · Continue with {provider}
Continuer avec {provider} · linked account le compte associé · session (signed-in device) la session · access token le
jeton d’accès · AI tokens les jetons · revoke révoquer · expire expirer · user (admin list) l’utilisateur, in prose
la personne · disable / enable an account bloquer / débloquer · privacy la confidentialité · passphrase la phrase
secrète.

**Server and admin.** admin (label) Admin ; prose les admins, l’administration du serveur (never « l’administrateur »
alone for a person) · server le serveur · instance l’instance · Setup (first run) la configuration initiale ·
maintenance (mode) le mode maintenance · dashboard le tableau de bord · health l’état · report (admin) le rapport ·
audit log le journal d’audit · update log l’historique des mises à jour · release / release notes la version / les
notes de version · provider (AI, sign-in) le fournisseur · endpoint le point de terminaison · API key la clé d’API ·
budget / call le budget / l’appel · storage le stockage · cache le cache · quota le quota · branding l’identité du
serveur · legal pages / imprint / terms les pages légales / Mentions légales / les conditions d’utilisation · speech
engine / natural voice le moteur vocal / la voix naturelle · text recognition la reconnaissance de texte · reverse
proxy le proxy inverse.

**Data and files.** data pack le pack (de données) · speech pack le pack vocal · theme pack le pack de thèmes ·
package (server-built download) l’archive de téléchargement · sources (page) Sources · licence / attribution / public
domain la licence / l’attribution / domaine public · import / export importer / exporter · backup / off-site backup /
restore la sauvegarde / la sauvegarde externe / restaurer, la restauration · upload (verb/noun) envoyer / l’envoi
(never « téléverser »; « importer » only for import) · download télécharger · delete supprimer · remove (from a list,
group) retirer · clear effacer · edit modifier · rename renommer · save enregistrer · copy copier · share partager ·
link le lien · search rechercher, la recherche · sort trier · default par défaut / la valeur par défaut · fonts les
polices.

**Device and app.** app l’application · add-on (browser) l’extension · widget le widget · Home Accueil · home page la
page d’accueil · notification la notification · reminder le rappel · quiet hours les heures calmes · theme le thème ·
appearance l’apparence · offline hors connexion · sync synchroniser / la synchronisation · web push les notifications
push · shortcut le raccourci · bottom bar / side menu la barre inférieure / le menu latéral · trigger key la touche
d’activation · microphone le micro · audio / voice le son / la voix · font la police · browser le navigateur.

## Screen and nav names (quote exactly)

nav: Accueil · Étudier · Lire · Dictionnaire · Progression · Plus · Communauté · Paramètres · Sources · Menu.
settings.screens: Compte · Fonctionnalités · Étude · Plus d’options d’étude · Planification et cartes problématiques ·
Pauses · Aides à la lecture · Aides visuelles · Lecture facilitée · Son et oral · Clavier et recherche · Apparence et
disposition · Dictionnaires et packs · Ce que vous savez déjà · Notifications · IA · Espaces de travail · Vos données ·
Vos fichiers · Confidentialité et personnes bloquées · Méthodes de connexion · Mot de passe · Validation en deux étapes
· Jetons d’accès · Administration du serveur · À propos et licences · Signaler un problème.

## Language names

Lowercase, no article in labels and lists: chinois, japonais, coréen, allemand, espagnol, portugais, russe,
lituanien, malais, anglais, italien, français, croate. In a label standing alone (a language picker), capitalise the
first letter: Chinois, Japonais. In prose use « en japonais », « le japonais » (article when the name is written in the
message, not when it comes from `{language}`). Variants: chinois simplifié / chinois traditionnel, cantonais.

## Settled during drafting

Terms settled by the translators and reviewers go here.

| English | French | Reason |
|---|---|---|
| Activity log / audit log (admin section) | « Journal d’activité » everywhere, prose included | one name for the section `admin.section.audit`; « journal d’audit » dropped |
| Health check (admin section) / Health (page title) | « Vérification de l’état » / « État » | prose about the page quotes the section label |
| setting (a value you choose), feature switch | le paramètre | matches « Paramètres »; never « réglage » |
| signed in (status) | « session ouverte », « connexion réussie » | no participle agreeing with a person |
| Offline reading (OCR) | la lecture hors connexion ; button « Lire hors connexion » | not « reconnaissance hors connexion » |
| Backup (admin section) | « Sauvegardes » (plural) | the real section label |
| tenant (Microsoft) | le locataire | Microsoft’s own French term |
| seed (pack seed) | le remplissage initial (the command `qinqin seed` stays) | no anglicism in prose |
| « {a} of {b} <noun> » | label first: « Mots : {a} sur {b} », or noun after the last number inside a plural on it | « 1 révisions sur 80 » breaks agreement |
| Scripts (trainer) in prose | « Écritures » / l’entraînement aux écritures | « entraîneur » reads as a coach |
| Goal streak | la série d’objectifs atteints | « série d’objectifs » reads as a series of goals |
| Admin → X / Server admin → X | « Paramètres → Administration du serveur → X » | the real path from Settings |
| « of {name} » before a free argument | colon (« Rôle : {name} »), « pour {name} », or a noun (« la table {table} », « le fournisseur {name} ») | « de » cannot elide before an argument |
| regenerate | régénérer | spelling, not « regénérer » |
| accent (theme colour) in prose | la couleur d’accent ; short labels may keep « Accent » | « accent » alone reads as a diacritic |
| stage (in prose) | l’étape | as stats.map.legend « Étapes »; not « stade » |
