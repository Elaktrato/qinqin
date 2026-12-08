# UniDic accent types

Japanese pitch accents for the entry page and cards, extracted from UniDic
2.1.2 (https://clrd.ninjal.ac.jp/unidic/), copyright The UniDic Consortium,
as packaged in unidic-lite 1.0.8 (https://pypi.org/project/unidic-lite/,
sdist SHA-256 db9d4572d9fdd4d00a97949d4b0741ec480ee05a7e7e2e32f547500dae27b245), downloaded 2026-12-04.

Licence as stated in the sdist (checked 2026-12-04):
unidic_lite/dicdir/COPYING "unidic-mecab is copyrighted free software by the
UniDic Consortium, and is released under any of the GPL (see the file GPL),
the LGPL (see the file LGPL), or the BSD License (see the file BSD)." This
pack uses the BSD 3-clause licence; dicdir/BSD is this directory's LICENSE.

What was extracted: from the compiled dictionary (sys.dic), for every base
form (not inflected, orth = orthBase) that is not a symbol, blank or proper
noun, the written form (orthBase), its kana (kanaBase, in hiragana) and its
accent type (aType, field 24 of the dictionary's feature list); one word seen
with several accent types keeps them in first-seen order. Rows whose reading
is not kana or whose accent is past the last mora are left out.
scripts/prepare-unidic-pitch.mjs reproduces the extraction. No other UniDic
data is redistributed.
