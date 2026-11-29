-- Hapus pilihan jawaban yang kembar (teks sama, abaikan spasi & huruf besar).
-- Jawaban disimpan sebagai teks pilihan, jadi pilihan kembar tidak bisa
-- dibedakan: di halaman tryout keduanya tercentang bersamaan. Yang
-- dipertahankan adalah kemunculan PERTAMA beserta bobotnya; penilaian memang
-- memakai kemunculan pertama, jadi skor jawaban yang sudah ada tidak berubah.

UPDATE questions q
SET options = d.options, option_scores = d.option_scores, updated_at = NOW()
FROM (
    SELECT question_id,
           array_agg(option ORDER BY position) AS options,
           CASE WHEN bool_and(score IS NOT NULL) THEN array_agg(score ORDER BY position) END AS option_scores
    FROM (
        SELECT q.question_id, o.option, o.position,
               CASE WHEN cardinality(q.option_scores) = cardinality(q.options) THEN q.option_scores[o.position] END AS score,
               ROW_NUMBER() OVER (PARTITION BY q.question_id, lower(trim(o.option)) ORDER BY o.position) AS occurrence
        FROM questions q
        CROSS JOIN LATERAL unnest(q.options) WITH ORDINALITY AS o(option, position)
        WHERE cardinality(q.options) <> (SELECT count(DISTINCT lower(trim(x))) FROM unnest(q.options) x)
    ) ranked
    WHERE occurrence = 1
    GROUP BY question_id
) d
WHERE q.question_id = d.question_id;

UPDATE bank_soals b
SET options = d.options, option_scores = d.option_scores, updated_at = NOW()
FROM (
    SELECT bank_soal_id,
           array_agg(option ORDER BY position) AS options,
           CASE WHEN bool_and(score IS NOT NULL) THEN array_agg(score ORDER BY position) END AS option_scores
    FROM (
        SELECT b.bank_soal_id, o.option, o.position,
               CASE WHEN cardinality(b.option_scores) = cardinality(b.options) THEN b.option_scores[o.position] END AS score,
               ROW_NUMBER() OVER (PARTITION BY b.bank_soal_id, lower(trim(o.option)) ORDER BY o.position) AS occurrence
        FROM bank_soals b
        CROSS JOIN LATERAL unnest(b.options) WITH ORDINALITY AS o(option, position)
        WHERE cardinality(b.options) <> (SELECT count(DISTINCT lower(trim(x))) FROM unnest(b.options) x)
    ) ranked
    WHERE occurrence = 1
    GROUP BY bank_soal_id
) d
WHERE b.bank_soal_id = d.bank_soal_id;
