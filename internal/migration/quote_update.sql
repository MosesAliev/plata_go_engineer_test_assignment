CREATE TABLE quotations (
    id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    price numeric(20, 10),
    code  text NOT NULL,
    created_at timestamp,
    updated_at timestamp
);

INSERT INTO quotations (code)
VALUES ('USD/EUR'), ('USD/MXN'), ('EUR/MXN')
RETURNING id, code;
