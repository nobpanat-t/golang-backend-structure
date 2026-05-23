CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE EXTENSION IF NOT EXISTS "postgis";

CREATE SCHEMA IF NOT EXISTS account;

CREATE SCHEMA IF NOT EXISTS log;

CREATE TABLE IF NOT EXISTS user_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(20) UNIQUE NOT NULL,
    alias VARCHAR(50),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

INSERT INTO
    user_types (name, alias)
VALUES ('admin', 'ผู้ดูแลระบบ'),
    ('user', 'ผู้ใช้งาน'),
    ('mechanic', 'ช่าง') ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS account.users (
    id uuid DEFAULT uuid_generate_v1 () PRIMARY KEY,
    user_type_id INT NOT NULL REFERENCES user_types (id),
    email VARCHAR(100) NOT NULL,
    password VARCHAR(72) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    suspend BOOLEAN NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS account.profiles (
    id uuid DEFAULT uuid_generate_v1 () PRIMARY KEY,
    display_name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL,
    user_id uuid NOT NULL REFERENCES account.users (id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS account.social (
    id uuid DEFAULT uuid_generate_v1 () PRIMARY KEY,
    provider_name VARCHAR(20) NOT NULL,
    provider_id_hash VARCHAR(72) NOT NULL,
    provider_id_mask VARCHAR(20) NOT NULL,
    user_id uuid NOT NULL REFERENCES account.users (id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);