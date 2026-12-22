CREATE TABLE IF NOT EXISTS events (
    id              serial                   not null
        constraint events_pk
            primary key,
    title           text                      not null,
    description     text,
    date            TIMESTAMPTZ               not null,
    total_seats     integer                   not null,
    available_seats integer                   not null,
    price           integer,
    created_at      TIMESTAMPTZ default now() not null
);