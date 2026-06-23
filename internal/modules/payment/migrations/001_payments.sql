CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    status VARCHAR(32) NOT NULL,
    authorized_amount DECIMAL(19,4) NOT NULL,
    captured_amount DECIMAL(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    idempotency_key VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT payments_idempotency_key_unique UNIQUE (idempotency_key)
);
