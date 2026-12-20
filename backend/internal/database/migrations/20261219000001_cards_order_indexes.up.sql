-- FindPageByCardgroup can use idx_cards_cardgroup_id_id for an index-ordered
-- LIMIT scan (WHERE cardgroup_id = ? ORDER BY id), avoiding a cards_pkey
-- scan that filters out rows from other decks.
--
-- We omit (cardgroup_id, created_at DESC, position DESC, id DESC) for the
-- new-card branch of findDueCardsOn. PostgreSQL estimates that very few rows
-- survive the LEFT JOIN's ucs.due IS NULL filter, so it keeps the Sort even
-- with that index. The unused index would only add write cost.
--
-- golang-migrate's pgx/v5 driver sends the file as one batch. Plain CREATE
-- INDEX keeps the build inside the transaction. CREATE INDEX CONCURRENTLY
-- cannot run inside a transaction and can leave an invalid index on failure.
-- Reads continue while writes to cards wait for the transaction to finish.

BEGIN;

CREATE INDEX IF NOT EXISTS idx_cards_cardgroup_id_id
    ON public.cards (cardgroup_id, id);

COMMIT;
