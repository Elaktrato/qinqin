FIXES: 3 BLOCKING: 1

## it/a1-part-a/a1-negation/body/1 (BLOCKING, was `already`, now `fix`)
- before: 이탈리아어에서 부정어가 동사 뒤에 올 때는 non... mai, non... niente만 맞고
- after: 이탈리아어 평서문에서 부정어가 동사 뒤에 올 때는 non... mai, non... niente만 맞고
- why: the Korean had the "after the verb" condition but not the "statement" one. In a question mai and niente stand after the verb without non (Hai mai visto Roma?, C'è niente da mangiare?). It also matches the fix made in a1-frequency-adverbs/body/1.

## it/a1-part-b/a1-stare-gerund/body/1 (minor)
- before: 지금 이 순간이나 요즘 진행 중인 동작에만 쓰는 형태라는 것을 기억하세요(...)
- after: 지금 이 순간이나 요즘 진행 중인 동작에 쓰는 형태라는 것을 기억하세요(...)
- why: the Korean text had no "only"; the fix added a new absolute that the correction does not need.

## it/b1-part-a/b1-subjunctive-conjunctions/pattern/0 (minor)
- before: anche se + indicativo(직설법, 보통)
- after: anche se + 보통 indicativo(직설법)
- why: "보통" inside the gloss read as part of the term.

## Not settled
Nothing that blocks. Two facts of the corrected English are only missing in Korean, not contradicted, so they stay `already`:
- fr/a1-part-b/a1-prepositions-place/body/1: du is limited to masculine countries starting with a consonant, but d'Iran is not given.
- es/a2-part-b/a2-imperative-negative/body/1: the missing accent is limited to tú and vosotros, but no dé (usted) is not given.
