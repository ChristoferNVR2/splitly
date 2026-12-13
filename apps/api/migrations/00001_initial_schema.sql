-- +goose Up
CREATE TABLE users
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          VARCHAR(255)        NOT NULL,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash BYTEA               NOT NULL
);

CREATE TABLE groups
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    currency   VARCHAR(3)   NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by BIGINT       NOT NULL REFERENCES users (id) ON DELETE NO ACTION,
    CONSTRAINT currency_format CHECK (currency ~ '^[A-Z]{3}$')
);

CREATE TABLE group_members
(
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    group_id  BIGINT      NOT NULL REFERENCES groups (id) ON DELETE NO ACTION,
    user_id   BIGINT      NOT NULL REFERENCES users (id),
    role      VARCHAR(50) NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status    VARCHAR(20) NOT NULL DEFAULT 'active',
    CONSTRAINT unique_group_user UNIQUE (group_id, user_id),
    CONSTRAINT unique_group_members_id_group_id UNIQUE (id, group_id),
    CONSTRAINT valid_membership_status CHECK (status IN ('active', 'inactive')),
    CONSTRAINT valid_membership_role CHECK (role IN ('member', 'admin'))
);

CREATE INDEX idx_group_members_user_status
    ON group_members (user_id, status);

CREATE TABLE expenses
(
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    group_id          BIGINT      NOT NULL REFERENCES groups (id) ON DELETE NO ACTION,
    paid_by_member_id BIGINT      NOT NULL,
    description       TEXT        NOT NULL,
    amount            BIGINT      NOT NULL CHECK (amount > 0),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    category          VARCHAR(50) NOT NULL DEFAULT 'other',
    CONSTRAINT unique_expense_id_group_id UNIQUE (id, group_id),
    CONSTRAINT expense_payer_same_group
        FOREIGN KEY (paid_by_member_id, group_id)
            REFERENCES group_members (id, group_id)
            ON DELETE NO ACTION
);

CREATE INDEX idx_expenses_group_created_at
    ON expenses (group_id, created_at DESC);

CREATE INDEX idx_expenses_group_payer
    ON expenses (group_id, paid_by_member_id)
    INCLUDE (amount);

CREATE TABLE splits
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    expense_id      BIGINT NOT NULL,
    group_member_id BIGINT NOT NULL,
    group_id        BIGINT NOT NULL,
    amount          BIGINT NOT NULL CHECK (amount > 0),
    CONSTRAINT unique_expense_member UNIQUE (expense_id, group_member_id),
    CONSTRAINT split_expense_same_group
        FOREIGN KEY (expense_id, group_id)
            REFERENCES expenses (id, group_id),
    CONSTRAINT split_member_same_group
        FOREIGN KEY (group_member_id, group_id)
            REFERENCES group_members (id, group_id)
);

CREATE INDEX idx_splits_group_member_id
    ON splits (group_member_id);

CREATE INDEX idx_splits_group_member
    ON splits (group_id, group_member_id)
    INCLUDE (amount);

CREATE TABLE settlements
(
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    group_id       BIGINT      NOT NULL REFERENCES groups (id) ON DELETE NO ACTION,
    from_member_id BIGINT      NOT NULL,
    to_member_id   BIGINT      NOT NULL,
    amount         BIGINT      NOT NULL CHECK (amount > 0),
    status         VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    confirmed_at   TIMESTAMPTZ,
    CONSTRAINT not_self_settlement CHECK (from_member_id <> to_member_id),
    CONSTRAINT valid_settlement_status CHECK (status IN ('pending', 'confirmed', 'canceled')),
    CONSTRAINT valid_settlement_confirmation CHECK (
        (status = 'confirmed' AND confirmed_at IS NOT NULL)
            OR
        (status IN ('pending', 'canceled') AND confirmed_at IS NULL)
        ),
    CONSTRAINT settlement_sender_same_group
        FOREIGN KEY (from_member_id, group_id)
            REFERENCES group_members (id, group_id)
            ON DELETE NO ACTION,
    CONSTRAINT settlement_receiver_same_group
        FOREIGN KEY (to_member_id, group_id)
            REFERENCES group_members (id, group_id)
            ON DELETE NO ACTION
);

CREATE INDEX idx_settlements_group_created_at
    ON settlements (group_id, created_at DESC);

CREATE INDEX idx_settlements_from_member
    ON settlements (from_member_id);

CREATE INDEX idx_settlements_to_member
    ON settlements (to_member_id);

CREATE INDEX idx_settlements_confirmed_group_sender
    ON settlements (group_id, from_member_id)
    INCLUDE (amount)
    WHERE status = 'confirmed';

CREATE INDEX idx_settlements_confirmed_group_receiver
    ON settlements (group_id, to_member_id)
    INCLUDE (amount)
    WHERE status = 'confirmed';

-- +goose Down
DROP TABLE settlements;
DROP TABLE splits;
DROP TABLE expenses;
DROP TABLE group_members;
DROP TABLE groups;
DROP TABLE users;
