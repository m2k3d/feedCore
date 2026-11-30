CREATE TABLE sources (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    url        text COLLATE "C" NOT NULL,
    enabled    boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT sources_name_not_blank CHECK (name ~ '[^[:space:]]'),
    CONSTRAINT sources_url_http CHECK (url ~* '^https?://[^/?#[:space:]]+([/?#][^[:space:]]*)?$'),
    CONSTRAINT sources_url_unique UNIQUE (url)
);
