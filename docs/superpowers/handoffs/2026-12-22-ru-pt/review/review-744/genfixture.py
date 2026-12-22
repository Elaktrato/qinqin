# Writes server/tools/tatoeba/testdata/portuguese (hand-made fixture for #744).
import json, os, sys
out = sys.argv[1]
os.makedirs(out + '/pt-words', exist_ok=True); os.makedirs(out + '/pt-forms', exist_ok=True)
# id, Portuguese, English, German (None: no German translation), owner, tags
S = [
 (9500001, 'Eu leio o livro.', "I'm reading the book.", 'Ich lese das Buch.', 'rita', []),
 (9500002, 'Ele está a ler.', "He's reading.", 'Er liest gerade.', 'rita', []),
 (9500003, 'Estou a comer pão.', "I'm eating bread.", 'Ich esse gerade Brot.', 'paulo', []),
 (9500004, 'Chamo-me João.', 'My name is João.', 'Ich heiße João.', 'rita', []),
 (9500005, 'Como te chamas?', "What's your name?", 'Wie heißt du?', 'paulo', []),
 (9500006, 'Vou de autocarro.', "I'm going by bus.", 'Ich fahre mit dem Bus.', 'rita', []),
 (9500007, 'O comboio é muito bom.', 'The train is very good.', 'Der Zug ist sehr gut.', 'paulo', []),
 (9500008, 'A equipa joga bem.', 'The team plays well.', 'Die Mannschaft spielt gut.', 'rita', []),
 (9500009, 'É um facto.', "It's a fact.", 'Das ist eine Tatsache.', 'paulo', []),
 (9500010, 'Tens um telemóvel?', 'Do you have a mobile phone?', 'Hast du ein Handy?', 'rita', []),
 (9500011, 'Dá-me o livro.', 'Give me the book.', 'Gib mir das Buch.', 'paulo', []),
 (9500012, 'Dar-lhe-ei o livro.', 'I will give him the book.', 'Ich werde ihm das Buch geben.', 'rita', []),
 (9500013, 'A gente vai a casa.', "We're going home.", 'Wir gehen nach Hause.', 'paulo', []),
 (9500014, 'Gosto muito de café.', 'I like coffee a lot.', 'Ich mag Kaffee sehr.', 'rita', []),
 (9500015, 'Ele lê o livro em casa.', 'He reads the book at home.', 'Er liest das Buch zu Hause.', 'paulo', []),
 (9500016, 'Não me diga!', "You don't say!", 'Sag bloß!', 'rita', []),
 (9500017, 'Você fala português?', 'Do you speak Portuguese?', 'Sprechen Sie Portugiesisch?', 'paulo', []),
 (9500018, 'Ele está sempre a falar.', "He's always talking.", 'Er redet ständig.', 'rita', []),
 (9500019, 'O fato é novo.', 'The suit is new.', 'Der Anzug ist neu.', 'paulo', []),
 (9500020, 'Ele está comendo pão.', "He's eating bread.", 'Er isst gerade Brot.', 'rita', ['European Portuguese']),
 (9500021, 'Lisboa é bonita.', 'Lisbon is beautiful.', 'Lissabon ist schön.', 'paulo', []),
 (9500022, 'Eu gosto de Lisboa.', 'I like Lisbon.', 'Ich mag Lissabon.', 'rita', []),
 (9500023, 'Se chover, fico em casa.', "If it rains, I'll stay at home.", 'Wenn es regnet, bleibe ich zu Hause.', 'paulo', []),
 (9500024, 'Ela está cansada.', 'She is tired.', 'Sie ist müde.', 'rita', []),
 (9500025, 'Estamos em casa, comendo pão.', "We're at home, eating bread.", 'Wir sind zu Hause und essen Brot.', 'paulo', []),
 (9500026, 'Diga-me a verdade.', 'Tell me the truth.', 'Sag mir die Wahrheit.', 'rita', []),
 (9500027, 'Não te vejo.', "I can't see you.", 'Ich sehe dich nicht.', 'paulo', []),
 (9500028, 'A casa é bonita.', 'The house is beautiful.', 'Das Haus ist schön.', 'rita', []),
 (9500029, 'Eu falo com ela.', "I'm talking to her.", 'Ich spreche mit ihr.', 'paulo', []),
 (9500030, 'É uma ação boa.', "It's a good deed.", 'Das ist eine gute Tat.', 'rita', []),
 (9500031, 'Está ótimo!', "It's great!", 'Das ist toll!', 'paulo', []),
 (9500032, 'O livro do João é novo.', "João's book is new.", None, 'rita', []),
 (9500033, 'Vou de comboio para Lisboa.', "I'm going to Lisbon by train.", 'Ich fahre mit dem Zug nach Lissabon.', 'paulo', []),
 (9500034, 'Ele chegou a casa.', 'He got home.', 'Er ist nach Hause gekommen.', 'rita', []),
 (9500035, 'Ela tem razão.', 'She is right.', 'Sie hat recht.', 'paulo', []),
 (9500036, 'Eu como pão.', 'I eat bread.', 'Ich esse Brot.', 'rita', []),
 (9500037, 'O gosto é bom.', 'The taste is good.', 'Der Geschmack ist gut.', 'paulo', []),
 (9500038, 'Gosto de pão.', 'I like bread.', 'Ich mag Brot.', 'rita', []),
 # Brazilian markers: dropped
 (9500041, 'Vou de ônibus.', "I'm going by bus.", 'Ich fahre mit dem Bus.', 'bia', []),
 (9500042, 'O trem chegou.', 'The train has arrived.', 'Der Zug ist angekommen.', 'bia', []),
 (9500043, 'O time ganhou.', 'The team won.', 'Die Mannschaft hat gewonnen.', 'bia', []),
 (9500044, 'De fato, ele tem razão.', "In fact, he's right.", 'Tatsächlich hat er recht.', 'bia', []),
 (9500045, 'Estou falando com ela.', "I'm talking to her.", 'Ich spreche gerade mit ihr.', 'bia', []),
 (9500046, 'Ele estava comendo pão.', 'He was eating bread.', 'Er aß gerade Brot.', 'bia', []),
 (9500047, 'Me diga a verdade.', 'Tell me the truth.', 'Sag mir die Wahrheit.', 'bia', []),
 (9500048, 'Te amo.', 'I love you.', 'Ich liebe dich.', 'bia', []),
 (9500049, 'Lhe disse que sim.', 'I told him yes.', 'Ich habe ihm Ja gesagt.', 'bia', []),
 (9500050, 'Eu vou para casa.', "I'm going home.", 'Ich gehe nach Hause.', 'bia', ['Brazilian Portuguese']),
 (9500051, 'Ela está sempre falando.', "She's always talking.", 'Sie redet ständig.', 'bia', []),
 (9500052, 'Ela tem um celular.', 'She has a cell phone.', 'Sie hat ein Handy.', 'bia', []),
 (9500053, 'O ônibus é bom.', 'The bus is good.', None, 'bia', []),
 # Spellings before 1990: dropped
 (9500061, 'É uma acção boa.', "It's a good deed.", 'Das ist eine gute Tat.', 'rita', []),
 (9500062, 'Está óptimo!', "It's great!", 'Das ist toll!', 'paulo', []),
 # Neither: tagged European Portuguese, a topic tag, an unknown word
 (9500071, 'Vou ao Brasil.', "I'm going to Brazil.", 'Ich fahre nach Brasilien.', 'rita', ['Brazil']),
 (9500072, 'Ele come uma maçã.', "He's eating an apple.", 'Er isst einen Apfel.', 'paulo', []),
 # Rules round 1 (REVIEW-pt.md): the teachers' markers and their exceptions
 (9500081, 'Continua chovendo.', "It's still raining.", 'Es regnet immer noch.', 'bia', []),
 (9500082, 'Amanhã fico sabendo.', "I'll find out tomorrow.", 'Morgen erfahre ich es.', 'rita', []),
 (9500083, 'Ela está cansada e vai andando.', 'She is tired and keeps walking.', 'Sie ist müde und geht weiter.', 'paulo', []),
 (9500084, 'Eu te amo.', 'I love you.', 'Ich liebe dich.', 'bia', []),
 (9500085, 'Ele nos ajudou.', 'He helped us.', 'Er hat uns geholfen.', 'bia', []),
 (9500086, 'Todo mundo gosta de café.', 'Everybody likes coffee.', 'Alle mögen Kaffee.', 'bia', []),
 (9500087, 'Tenho dor de estômago.', 'I have a stomach ache.', 'Ich habe Bauchschmerzen.', 'rita', []),
 (9500088, 'O trem de aterragem falhou.', 'The landing gear failed.', 'Das Fahrwerk ist ausgefallen.', 'paulo', []),
 (9500089, 'Vou a Moscou.', "I'm going to Moscow.", 'Ich fahre nach Moskau.', 'bia', []),
 (9500090, 'Isto está óptimo!', 'This is great!', 'Das ist toll!', 'paulo', ['European Portuguese']),
 (9500091, 'Estou comendo.', "I'm eating.", 'Ich esse gerade.', 'bia', ['pt-PT', 'pt-BR']),
 (9500092, 'Ela fala bem.', 'She speaks well.', 'Sie spricht gut.', 'bia', ['Portuguese (Brazil)']),
 (9500093, 'Ela está com o formando.', 'She is with the trainee.', 'Sie ist bei dem Auszubildenden.', 'rita', []),
 (9500094, 'Ele chegou. Meu nome é Rita.', 'He has arrived. My name is Rita.', 'Er ist angekommen. Ich heiße Rita.', 'bia', []),
 (9500095, 'Isto é para você.', 'This is for you.', 'Das ist für dich.', 'bia', []),
 (9500096, 'Esta casa é bonita.', 'This house is beautiful.', 'Dieses Haus ist schön.', 'rita', []),
 (9500097, 'Ele casa amanhã.', 'He is getting married tomorrow.', 'Er heiratet morgen.', 'paulo', []),
 (9500098, 'Não o como.', "I don't eat it.", 'Ich esse es nicht.', 'rita', []),
 (9500099, 'Gosto de café.', 'I like coffee.', 'Ich mag Kaffee.', 'paulo', []),
]
L = {'eng': 9600000, 'deu': 9700000}
words = []  # written, key, pos, variety, spelling
def W(written, pos, variety='', spelling='', n=''):
    key = written + '|' + pos + (('|' + n) if n else '')
    words.append((written, key, pos, variety, spelling))
for w, p in [('eu','pronoun'),('tu','pronoun'),('ele','pronoun'),('ela','pronoun'),('nós','pronoun'),('você','pronoun'),
             ('o','article'),('o','pronoun'),('a','article'),('a','preposition'),('a','pronoun'),('um','article'),('uma','article'),
             ('de','preposition'),('em','preposition'),('com','preposition'),('para','preposition'),('do','contraction'),('ao','contraction'),
             ('me','pronoun'),('nos','pronoun'),('te','pronoun'),('lhe','pronoun'),('se','pronoun'),('se','conjunction'),('que','conjunction'),('que','pronoun'),
             ('não','adverb'),('muito','adverb'),('sempre','adverb'),('bem','adverb'),('sim','adverb'),('como','adverb'),
             ('ser','verb'),('estar','verb'),('ter','verb'),('ir','verb'),('chamar','verb'),('falar','verb'),('ler','verb'),('comer','verb'),
             ('dar','verb'),('dizer','verb'),('gostar','verb'),('jogar','verb'),('chover','verb'),('ficar','verb'),('ver','verb'),
             ('chegar','verb'),('ganhar','verb'),('amar','verb'),
             ('continuar','verb'),('saber','verb'),('andar','verb'),('ajudar','verb'),('falhar','verb'),('formar','verb'),('casar','verb'),
             ('amanhã','adverb'),('e','conjunction'),('isto','pronoun'),('esta','determiner'),('meu','determiner'),('todo','determiner'),
             ('Rita','noun'),
             ('casa','noun'),('gosto','noun'),('livro','noun'),('pão','noun'),('café','noun'),('gente','noun'),('verdade','noun'),('razão','noun'),
             ('português','noun'),('português','adjective'),('bom','adjective'),('novo','adjective'),('bonito','adjective'),('cansado','adjective'),
             ('Lisboa','noun'),('Brasil','noun'),('facto','noun'),('ação','noun'),('ótimo','adjective')]:
    W(w, p)
for w in ['mundo','nome','estômago','formando']: W(w, 'noun')
for w in ['dor','aterragem']: W(w, 'noun')
W('autocarro','noun','PT'); W('comboio','noun','PT'); W('equipa','noun','PT'); W('telemóvel','noun','PT')
W('fato','noun','PT')
W('ônibus','noun','BR'); W('trem','noun','BR'); W('time','noun','BR'); W('celular','noun','BR')
W('acção','noun','pre1990','ação'); W('óptimo','adjective','pre1990','ótimo')
forms = '''sou ser verb VERB,pres,1per,sing
é ser verb VERB,pres,3per,sing
somos ser verb VERB,pres,1per,plur
estou estar verb VERB,pres,1per,sing
está estar verb VERB,pres,3per,sing
estamos estar verb VERB,pres,1per,plur
estava estar verb VERB,imperf,3per,sing
tens ter verb VERB,pres,2per,sing
tem ter verb VERB,pres,3per,sing
vou ir verb VERB,pres,1per,sing
vai ir verb VERB,pres,3per,sing
chamo chamar verb VERB,pres,1per,sing
chamas chamar verb VERB,pres,2per,sing
chama chamar verb VERB,pres,3per,sing
falo falar verb VERB,pres,1per,sing
fala falar verb VERB,pres,3per,sing
falando falar verb GER
leio ler verb VERB,pres,1per,sing
lê ler verb VERB,pres,3per,sing
como comer verb VERB,pres,1per,sing
come comer verb VERB,pres,3per,sing
comendo comer verb GER
dá dar verb VERB,pres,3per,sing
darei dar verb VERB,futr,1per,sing
diga dizer verb VERB,subj,3per,sing
disse dizer verb VERB,pret,1per,sing
gosto gostar verb VERB,pres,1per,sing
joga jogar verb VERB,pres,3per,sing
fico ficar verb VERB,pres,1per,sing
vejo ver verb VERB,pres,1per,sing
chegou chegar verb VERB,pret,3per,sing
continua continuar verb VERB,pres,3per,sing
chovendo chover verb GER
sabendo saber verb GER
andando andar verb GER
ajudou ajudar verb VERB,pret,3per,sing
gosta gostar verb VERB,pres,3per,sing
tenho ter verb VERB,pres,1per,sing
falhou falhar verb VERB,pret,3per,sing
formando formar verb GER
casa casar verb VERB,pres,3per,sing
ganhou ganhar verb VERB,pret,3per,sing
amo amar verb VERB,pres,1per,sing
boa bom adjective ADJ,femn,sing
bonita bonito adjective ADJ,femn,sing
cansada cansado adjective ADJ,femn,sing
do de preposition CNTR
do o article CNTR
ao a preposition CNTR
ao o article CNTR'''
G = {w: 'f' for w in ['casa','gente','verdade','razão','ação','acção','equipa','dor','aterragem','Lisboa']}
G.update({w: 'm' for w in ['gosto','livro','pão','café','português','facto','autocarro','comboio','telemóvel','fato','ônibus','trem','time',
                          'celular','mundo','nome','estômago','formando','Brasil','bom','novo','bonito','cansado','ótimo','óptimo']})
with open(out + '/pt-forms/forms.tsv', 'w') as f:
    for l in forms.split('\n'):
        f.write('\t'.join(l.split(' ')) + '\n')
with open(out + '/pt-words/dictionary.json', 'w') as f:
    f.write('{"entries":[\n')
    rows = []
    for written, key, pos, variety, spelling in words:
        e = {'written': written, 'key': key, 'kind': 'word', 'pos': [pos]}
        attrs = {}
        if spelling: attrs['spelling'] = spelling
        if variety: attrs['variety'] = variety
        if pos in ('noun', 'adjective') and written in G:
            g = {'pos': pos}
            if pos == 'noun': g['gender'] = G[written]
            attrs['grammar'] = json.dumps(g, ensure_ascii=False, separators=(',', ':'))
        if attrs: e['attrs'] = attrs
        rows.append(json.dumps(e, ensure_ascii=False, separators=(',', ':')))
    f.write(',\n'.join(rows) + '\n]}\n')
for d, typ, fmt in [('pt-words', 'dictionary', 'json'), ('pt-forms', 'lemma-forms', 'forms-tsv')]:
    name = {'pt-words': 'Portuguese words (test fixture)', 'pt-forms': 'Portuguese word forms (test fixture)'}[d]
    with open(out + '/' + d + '/manifest.json', 'w') as f:
        json.dump({'id': d, 'name': name, 'version': 'fixture', 'type': typ, 'language': 'pt', 'license': 'CC0 1.0',
                   'attribution': 'qinqin test fixtures', 'format': fmt}, f, indent=2, ensure_ascii=False); f.write('\n')
ts = '2020-01-01 10:00:00'
with open(out + '/por_sentences_detailed.tsv', 'w') as p, open(out + '/eng_sentences_detailed.tsv', 'w') as e, \
     open(out + '/deu_sentences_detailed.tsv', 'w') as d, open(out + '/links.tsv', 'w') as k, open(out + '/tags.tsv', 'w') as t:
    for sid, pt, en, de, owner, tags in S:
        p.write(f'{sid}\tpor\t{pt}\t{owner}\t{ts}\t{ts}\n')
        eid = sid - 9500000 + L['eng']; e.write(f'{eid}\teng\t{en}\tkate\t{ts}\t{ts}\n'); k.write(f'{sid}\t{eid}\n')
        if de:
            did = sid - 9500000 + L['deu']; d.write(f'{did}\tdeu\t{de}\telke\t{ts}\t{ts}\n'); k.write(f'{sid}\t{did}\n')
        for tag in tags:
            t.write(f'{sid}\t{tag}\n')
with open(out + '/user_languages.tsv', 'w') as f:
    f.write('por\t5\trita\t\npor\t5\tpaulo\t\npor\t5\tbia\t\neng\t5\tkate\t\ndeu\t5\telke\t\n')
with open(out + '/users_sentences.tsv', 'w') as f:
    f.write(f'kate\t9500001\t1\t{ts}\t{ts}\n')
with open(out + '/sentences_CC0.tsv', 'w') as f:
    f.write(f'9500028\tpor\tA casa é bonita.\t{ts}\n9600028\teng\tThe house is beautiful.\t{ts}\n')
