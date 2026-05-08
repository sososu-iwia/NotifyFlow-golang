CREATE TABLE IF NOT EXISTS payments (
    id             VARCHAR(36)    PRIMARY KEY,
    order_id       VARCHAR(36)    NOT NULL,
    customer_email VARCHAR(255)   NOT NULL,
    amount         DECIMAL(10,2)  NOT NULL,
    status         VARCHAR(50)    NOT NULL,
    created_at     TIMESTAMP      NOT NULL DEFAULT NOW()
);
