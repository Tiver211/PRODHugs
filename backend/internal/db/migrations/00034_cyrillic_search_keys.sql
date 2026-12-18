-- +goose Up
-- pg_trgm can ignore Cyrillic entirely when LC_CTYPE is C. Index one-edit
-- matches as text keys instead, independent of the database's word classes.
-- +goose StatementBegin
CREATE FUNCTION prodhugs_name_keys(input_name text, is_query boolean)
RETURNS text[] LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    WITH normalized AS (
        SELECT lower(input_name COLLATE pg_unicode_fast) AS name
    ), terms AS (
        SELECT name AS term FROM normalized
        UNION
        -- A single query may match a surname. Never split the query itself:
        -- two full names shouldn't match merely because they share a word.
        SELECT regexp_split_to_table(name, '[^[:alnum:]]+')
        FROM normalized WHERE NOT is_query
    ), variants AS (
        SELECT term, pos, left(term, pos - 1) AS prefix, substr(term, pos + 1) AS suffix
        FROM terms
        CROSS JOIN LATERAL generate_series(1, least(length(term), 65)) AS g(pos)
        WHERE length(term) BETWEEN 3 AND 65 AND term COLLATE "C" ~ '[а-яё]'
    )
    SELECT ARRAY(
        SELECT DISTINCT k
        FROM variants
        CROSS JOIN LATERAL unnest(ARRAY[
            -- Insertion/deletion: compare a whole word on one side with
            -- one deletion on the other. Two deletions must never match.
            CASE WHEN pos = 1 THEN (CASE WHEN is_query THEN 'd' ELSE 'w' END) || term END,
            (CASE WHEN is_query THEN 'w' ELSE 'd' END) || prefix || suffix,
            -- A substitution must remove a character at the same position.
            pos::text || ':' || prefix || suffix,
            -- Swap adjacent letters only on the query side.
            CASE WHEN is_query AND suffix <> '' THEN
                'w' || prefix || left(suffix, 1) || substr(term, pos, 1) || substr(suffix, 2)
            END
        ]) AS keys(k)
        WHERE k IS NOT NULL
    );
$$;
-- +goose StatementEnd

CREATE INDEX idx_users_cyrillic_name_keys
    ON users USING GIN (prodhugs_name_keys(display_name, false));

-- +goose Down
DROP INDEX idx_users_cyrillic_name_keys;
DROP FUNCTION prodhugs_name_keys(text, boolean);
