CREATE TABLE public.url (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    long_url TEXT NOT NULL,
    identifier TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

ALTER TABLE public.url
ADD CONSTRAINT url_identifier_unique UNIQUE (identifier);
