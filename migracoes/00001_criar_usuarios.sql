-- +goose Up
CREATE TABLE usuarios (
    id               uuid    PRIMARY KEY,

    -- Uma pessoa pode ter vários papéis. Usamos text[] com CHECK em vez de
    -- um ENUM do Postgres porque o pgx lê text[] direto em []string.
    papeis           text[]  NOT NULL DEFAULT '{USER}'
        CHECK (
            cardinality(papeis) > 0
            AND papeis <@ ARRAY[
                'USER', 'ADMIN', 'OPERADOR', 'SISTEMA', 'PESQUISADOR',
                'GESTAO', 'INVESTIDOR', 'COMERCIAL', 'TI', 'FINANCEIRO',
                'DIRECAO', 'FORNECEDOR', 'MILITAR'
            ]
        ),

    nome             text    NOT NULL,
    nome_social      text,
    apelido          text,

    -- O CPF/CNPJ é criptografado (AES-GCM) para poder ser lido de volta.
    -- Como o valor cifrado muda a cada gravação, a busca e o UNIQUE usam
    -- o HMAC, que é sempre o mesmo para o mesmo documento.
    cpf_cnpj_cifrado bytea   NOT NULL,
    cpf_cnpj_hmac    bytea   NOT NULL UNIQUE,

    telefone         text    NOT NULL,
    email            text    NOT NULL UNIQUE,
    email_verificado boolean NOT NULL DEFAULT false,

    -- Guardamos a data, não a idade: a idade mudaria a cada aniversário.
    data_nascimento  date,
    genero           text,
    codigo_indicacao text,

    banido           boolean NOT NULL DEFAULT false,
    motivo_banimento text,
    bloqueado        boolean NOT NULL DEFAULT false,
    motivo_bloqueio  text
);

-- +goose Down
DROP TABLE usuarios;
