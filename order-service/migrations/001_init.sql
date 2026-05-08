CREATE TABLE IF NOT EXISTS orders (
    id             VARCHAR(36)    PRIMARY KEY,
    customer_id    VARCHAR(100)   NOT NULL,
    customer_email VARCHAR(255)   NOT NULL,
    item_name      VARCHAR(255)   NOT NULL,
    amount         DECIMAL(10,2)  NOT NULL,
    status         VARCHAR(50)    NOT NULL DEFAULT 'PENDING',
    created_at     TIMESTAMP      NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMP      NOT NULL DEFAULT NOW()
);
