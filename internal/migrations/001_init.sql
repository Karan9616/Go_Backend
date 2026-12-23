
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,

   
    email VARCHAR(255) NOT NULL,
    password_hash TEXT NOT NULL,

    role VARCHAR(20) NOT NULL DEFAULT 'customer',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT users_role_check
        CHECK (role IN ('customer', 'admin'))
);

-- Allow only one account per non-null email.
CREATE UNIQUE INDEX users_email_unique
ON users (LOWER(email))
WHERE email IS NOT NULL;


CREATE TABLE products (
    id TEXT PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    price BIGINT NOT NULL CHECK (price >= 0),
    stock INTEGER NOT NULL CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE orders (
    id TEXT PRIMARY KEY,

    customer_id TEXT NOT NULL
        REFERENCES users(id)
        ON DELETE RESTRICT,

    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    total_amount BIGINT NOT NULL DEFAULT 0
        CHECK (total_amount >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT orders_status_check
        CHECK (
            status IN ('pending', 'confirmed',
                       'cancelled', 'completed')
        )
);


CREATE TABLE order_items (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    order_id TEXT NOT NULL
        REFERENCES orders(id)
        ON DELETE CASCADE,

    product_id TEXT NOT NULL
        REFERENCES products(id)
        ON DELETE RESTRICT,

    quantity INTEGER NOT NULL CHECK (quantity > 0),

    unit_price BIGINT NOT NULL CHECK (unit_price >= 0),

    UNIQUE (order_id, product_id)
);


CREATE TABLE refresh_tokens (
    token_hash CHAR(64) PRIMARY KEY,

    user_id TEXT NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    family_id CHAR(32) NOT NULL,

    expires_at TIMESTAMPTZ NOT NULL,

    revoked BOOLEAN NOT NULL DEFAULT FALSE,

    replaced_by_hash CHAR(64),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT refresh_tokens_replacement_fk
        FOREIGN KEY (replaced_by_hash)
        REFERENCES refresh_tokens(token_hash)
        ON DELETE SET NULL
);


-- Useful for retrieving a customer's orders.
CREATE INDEX idx_orders_customer_id
ON orders(customer_id);

-- Useful for retrieving items belonging to an order.
CREATE INDEX idx_order_items_order_id
ON order_items(order_id);

-- Useful for finding refresh-token families.
CREATE INDEX idx_refresh_tokens_family_id
ON refresh_tokens(family_id);

CREATE INDEX idx_refresh_tokens_user_id
ON refresh_tokens(user_id);
