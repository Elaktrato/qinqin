I compared the JSON with my decision by reading it. I haven't run the build or seen the Go code.

## 1. Deviations

| | Decision | Exact change or reason |
|---|---|---|
| D1 | ACCEPT | It is stricter, so nothing wrong ships. *Fato* may leave `heldWords` only once the clothing-signal rule exists or its examples are hand-picked. Otherwise "fact" sentences would be filed under it. |
| D2 | ACCEPT | Nothing is lost: *nos* as a contraction is plural, and a word in *-ndo* is singular. For the same reason, also remove `os` and `as` from `gerundNotAfter` (*está os ajudando* is Brazilian). This corrects my own rule. |
| D3 | ACCEPT | A Brazilian *trem* in the same sentence as *trem de aterragem* is negligible. |
| D4 | ACCEPT | As decided, provided the pre-1990 marker includes words with mixed BR and pre1990 entries (*recepção*). |
| D5 | CHANGE | Use the masked text for the ê/ô phrase only, and run all other phrases on the original text. *Abacaxi* is a neverMarker, so masking it first stops the `sucos? de (…\|abacaxi)` phrase from matching *suco de abacaxi*. The *-ámos* exemption is correct. |
| D6 | ACCEPT | If two non-verb entries both agree (*o seguro*, noun and adjective), do not file. |
| D7 | CHANGE | Add `trem` to `heldWords` permanently. A landing-gear sentence under "train" teaches a wrong meaning. The sentence may still be filed under its other words. |
| D8 | CHANGE | Dropped sample: take sentences with **at least one** filed word outside the first 1,500, not **none** inside it. Almost every normal sentence contains a common word, so the current rule yields only odd fragments. The rest is accepted. |
| D9 | ACCEPT | No example is better than a wrong one. The report must list every `heldWords` lemma that gets no review sentences (*grama* and *peão* are likely), so that we can hand-pick examples. |
| D10 | CHANGE | Match on the normalised tag name (case, accents, hyphen, underscore and space). Add `ptpt`, `ptbr`, `check`, `native`, `angol`, `mocambi` and `mozambi`. At present the list misses `ptbr`, which is one of our own `brazilTags`, and any check tag without `@`. |

## 2. Other points

The phrases, `brazilianWords`, `neverMarkers`, both tag lists, `heldWords`, `nounAfter`, `verbAfter`, `neverFiled` and `notAfter` all match my decision.

1. **`variety`, quality tags:** `@change`, `@check`, `@delete` and `@needs native check` do not appear. If the shared rules do not already drop them, add `"dropTags": ["@change", "@check", "@delete", "@needs native check"]`. They apply even when a keep tag is present.
2. **`progressive.gerundNotAfter`:** the prepositions contracted with demonstratives are missing. Add *neste, nesta, nesse, nessa, naquele, naquela, deste, desta, desse, dessa, daquele, daquela*. Do not add *até* (*está até chovendo* is Brazilian).
3. **Conditions not visible in the JSON:** confirm that the code has each of these, with one test each.
   - **`onlyAfterSubject`:** *já* also counts at the start of a sentence (*Já gosto dele*: verb).
   - **`verbFrames`:** *gosto de* counts only at the start of a sentence.
   - **Hyphens:** *falta-me* is the verb, and in *diz-me como* the *me* is no signal.
   - **`progressive`, stops:** *a* + infinitive stops the search (*Está a trabalhar ouvindo música*: keep). Forms of *vir* also stop it, except when *vindo* is itself the gerund being tested.
   - **`progressive`, triggers:** *estando, ficando, continuando* and *andando* never trigger, capitalised gerunds do not count, and *bem-estar* is not a form of *estar*.
   - **`subjectProclisis.nos`:** *Ele nos ajudou* is dropped, *Eu nos sábados* is kept.
   - **`brazilianWords`:** an inflected form counts only if every lemma it leads to is on the list or labelled BR or pre1990.

## 3. VERDICT

**No blocking issue** for the implementation. Two conditions apply:

- **Quality tags:** point 2.1 becomes blocking if the shared rules do not drop those four tags.
- **Before the first release:** make the changes in D5, D7, D8 and D10, and complete the three checks from part 3 of my decision (real tag names, the 300 words, the samples). D8 and D10 must be done before those checks, because the teachers would otherwise read the wrong sample and an incomplete tag list.
